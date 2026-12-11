//go:build integration

package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"strings"
	"sync"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	dbmigrations "github.com/Wei-Shaw/sub2api/migrations"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func teamBillingFixture(t *testing.T) (*sql.DB, int64, int64, int64) {
	t.Helper()
	ctx := context.Background()
	db, client := newBillingAuditDatabase(t)
	user := mustCreateUser(t, client, &service.User{Email: uuid.NewString() + "@example.com", PasswordHash: "hash", Balance: 100})
	var team int64
	require.NoError(t, db.QueryRowContext(ctx, "INSERT INTO teams(name,owner_user_id,balance,daily_limit_usd) VALUES('Synthetic company',$1,20,10) RETURNING id", user.ID).Scan(&team))
	_, err := db.ExecContext(ctx, "INSERT INTO team_members(team_id,user_id,role,quota_limit) VALUES($1,$2,'owner',10)", team, user.ID)
	require.NoError(t, err)
	digest := sha256.Sum256([]byte("sub2api:team:v1:tk_" + uuid.NewString()))
	key := &service.APIKey{UserID: user.ID, TeamID: &team, Key: "tkh_" + hex.EncodeToString(digest[:]), Name: "synthetic team", Status: service.StatusActive}
	err = NewAPIKeyRepository(client, db).Create(ctx, key)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "UPDATE settings SET value='true' WHERE key='teams_enabled'")
	require.NoError(t, err)
	return db, team, user.ID, key.ID
}

func TestCompanyTeamBillingFundsAndQuoteRemainIdempotent(t *testing.T) {
	db, team, user, key := teamBillingFixture(t)
	ctx := context.Background()
	repo := NewUsageBillingRepository(nil, db)
	runtime := &teamRepository{db: db}
	require.NoError(t, runtime.BeginRequest(ctx, team, user, key, "settlement-handoff"))
	require.NoError(t, runtime.ReserveRequest(ctx, "settlement-handoff", 2))
	amount := 2.0
	cmd := &service.UsageBillingCommand{RequestID: uuid.NewString(), APIKeyID: key, UserID: user, TeamID: &team, BalanceCost: amount, QuotedActualCost: &amount, FundingLeaseID: "settlement-handoff"}
	for n := 0; n < 2; n++ {
		got, err := repo.Apply(ctx, cmd)
		require.NoError(t, err)
		require.Equal(t, n == 0, got.Applied)
	}
	var personal, balance, used float64
	require.NoError(t, db.QueryRowContext(ctx, "SELECT u.balance,t.balance,m.quota_used FROM users u,teams t,team_members m WHERE u.id=$1 AND t.id=$2 AND m.team_id=t.id AND m.user_id=u.id", user, team).Scan(&personal, &balance, &used))
	require.Equal(t, 100.0, personal)
	require.Equal(t, 18.0, balance)
	require.Equal(t, 2.0, used)
	var payer sql.NullInt64
	var payerTeam int64
	require.NoError(t, db.QueryRowContext(ctx, "SELECT debited_user_id,debited_team_id FROM usage_billing_quotes WHERE request_id=$1 AND api_key_id=$2", cmd.RequestID, key).Scan(&payer, &payerTeam))
	require.False(t, payer.Valid)
	require.Equal(t, team, payerTeam)
	var remaining int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM team_request_leases WHERE id='settlement-handoff'").Scan(&remaining))
	require.Zero(t, remaining, "settlement and funding fence release must commit together")
}

func TestCompanyTeamConcurrentReservationsShareBudget(t *testing.T) {
	db, team, user, key := teamBillingFixture(t)
	ctx := context.Background()
	runtime := &teamRepository{db: db}
	for _, id := range []string{"a", "b"} {
		require.NoError(t, runtime.BeginRequest(ctx, team, user, key, id))
	}
	start := make(chan struct{})
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for _, id := range []string{"a", "b"} {
		wg.Add(1)
		go func(id string) { defer wg.Done(); <-start; errs <- runtime.ReserveRequest(ctx, id, 6) }(id)
	}
	close(start)
	wg.Wait()
	close(errs)
	succeeded, denied := 0, 0
	for err := range errs {
		if err == nil {
			succeeded++
		} else {
			require.ErrorIs(t, err, service.ErrAPIKeyQuotaExhausted)
			denied++
		}
	}
	require.Equal(t, 1, succeeded)
	require.Equal(t, 1, denied)
	require.NoError(t, runtime.EndRequest(ctx, "a"))
	require.NoError(t, runtime.EndRequest(ctx, "b"))
	acquired, err := runtime.BeginPersonalTransferLease(ctx, user, "personal")
	require.NoError(t, err)
	require.True(t, acquired)
	_, err = runtime.DepositToTeamAtomic(ctx, team, user, decimal.NewFromInt(1), uuid.NewString(), "synthetic")
	require.ErrorIs(t, err, service.ErrTeamUnsettledPersonalBilling)
	require.NoError(t, runtime.EndPersonalTransferLease(ctx, "personal"))
}

func TestCompanyTeamCredentialMigrationPreservesDigestOnlyAndRotation(t *testing.T) {
	db, team, user, key := teamBillingFixture(t)
	ctx := context.Background()
	var original string
	require.NoError(t, db.QueryRowContext(ctx, "SELECT key FROM api_keys WHERE id=$1", key).Scan(&original))
	require.Regexp(t, `^tkh_[0-9a-f]{64}$`, original)

	// Reapplying the compatibility DDL must preserve existing team/personal
	// credentials, balances, and the original digest-only rejection boundary.
	personal := service.APIKeyStoredValue("sk-synthetic-personal-credential")
	var personalID int64
	require.NoError(t, db.QueryRowContext(ctx, "INSERT INTO api_keys(user_id,key,name) VALUES($1,$2,'personal') RETURNING id", user, personal).Scan(&personalID))
	ddl, err := dbmigrations.FS.ReadFile("442_team_api_key_digest_compat.sql")
	require.NoError(t, err)
	for range 2 {
		tx, err := db.BeginTx(ctx, nil)
		require.NoError(t, err)
		_, err = tx.ExecContext(ctx, string(ddl))
		if err != nil {
			_ = tx.Rollback()
		}
		require.NoError(t, err)
		require.NoError(t, tx.Commit())
	}
	var stored string
	require.NoError(t, db.QueryRowContext(ctx, "SELECT key FROM api_keys WHERE id=$1", key).Scan(&stored))
	require.Equal(t, original, stored)
	require.NoError(t, db.QueryRowContext(ctx, "SELECT key FROM api_keys WHERE id=$1", personalID).Scan(&stored))
	require.Equal(t, personal, stored)
	var balance float64
	require.NoError(t, db.QueryRowContext(ctx, "SELECT balance FROM teams WHERE id=$1", team).Scan(&balance))
	require.Equal(t, 20.0, balance)

	for _, invalid := range []string{"tk_" + strings.Repeat("a", 64), "tkh_short", "tkh_" + strings.Repeat("z", 64), "plaintext-is-forbidden"} {
		_, err := db.ExecContext(ctx, "UPDATE api_keys SET key=$1 WHERE id=$2", invalid, key)
		require.ErrorContains(t, err, "api_keys_digest_only")
	}
	_, err = db.ExecContext(ctx, "UPDATE api_keys SET key=$1 WHERE id=$2", original, personalID)
	require.ErrorContains(t, err, "api_keys_digest_only", "personal keys cannot use team digests")
	_, err = db.ExecContext(ctx, "UPDATE api_keys SET team_id=NULL WHERE id=$1", key)
	// The BEFORE UPDATE trigger rejects funding-scope changes before the
	// digest-only CHECK constraint is evaluated. Preserve both protections.
	require.ErrorContains(t, err, "api key funding scope is immutable", "a team digest cannot lose its funding scope")
	var storedTeam int64
	require.NoError(t, db.QueryRowContext(ctx, "SELECT team_id,key FROM api_keys WHERE id=$1", key).Scan(&storedTeam, &stored))
	require.Equal(t, team, storedTeam)
	require.Equal(t, original, stored)

	repo := &apiKeyRepository{sql: db}
	digest := sha256.Sum256([]byte("sub2api:team:v1:tk_rotated-synthetic-credential"))
	rotated := "tkh_" + hex.EncodeToString(digest[:])
	require.NoError(t, repo.RotateTeamCredential(ctx, team, user, key, rotated))
	require.NoError(t, db.QueryRowContext(ctx, "SELECT key FROM api_keys WHERE id=$1", key).Scan(&stored))
	require.Equal(t, rotated, stored)
	_, err = db.ExecContext(ctx, "UPDATE api_keys SET key=$1 WHERE id=$2", "plaintext-is-forbidden", personalID)
	require.ErrorContains(t, err, "api_keys_digest_only")
}
