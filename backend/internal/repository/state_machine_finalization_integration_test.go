//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestRefreshCooldownCompareAndClearPreservesNewReason(t *testing.T) {
	ctx := context.Background()
	db, client := newBillingAuditDatabase(t)
	a, err := client.Account.Create().SetName("refresh-race").SetPlatform(service.PlatformGemini).SetType(service.AccountTypeOAuth).SetCredentials(map[string]any{}).Save(ctx)
	require.NoError(t, err)
	repo := NewAccountRepository(client, db, nil)
	conditional, ok := repo.(interface {
		ClearTempUnschedulableIfMatch(context.Context, int64, time.Time, string) (bool, error)
	})
	require.True(t, ok, "candidate repository must expose atomic cooldown cleanup")
	until := time.Now().Add(time.Hour).UTC().Truncate(time.Microsecond)
	require.NoError(t, repo.SetTempUnschedulable(ctx, a.ID, until, "oauth unauthorized"))
	// A concurrent writer may replace the reason without extending the same deadline.
	_, err = db.ExecContext(ctx, "UPDATE accounts SET temp_unschedulable_reason=$2 WHERE id=$1", a.ID, `{"status_code":429,"error_message":"oauth quota"}`)
	require.NoError(t, err)
	cleared, err := conditional.ClearTempUnschedulableIfMatch(ctx, a.ID, until, "oauth unauthorized")
	require.NoError(t, err)
	require.False(t, cleared)
	current, err := repo.GetByID(ctx, a.ID)
	require.NoError(t, err)
	require.NotNil(t, current.TempUnschedulableUntil)
	require.Contains(t, current.TempUnschedulableReason, "429")
	cleared, err = conditional.ClearTempUnschedulableIfMatch(ctx, a.ID, *current.TempUnschedulableUntil, current.TempUnschedulableReason)
	require.NoError(t, err)
	require.True(t, cleared)
	current, err = repo.GetByID(ctx, a.ID)
	require.NoError(t, err)
	require.Nil(t, current.TempUnschedulableUntil)
}
