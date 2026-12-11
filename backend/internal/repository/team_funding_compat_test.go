//go:build unit

package repository

import (
	"context"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestTeamCredentialLookupDoesNotDoubleHashStoredDigest(t *testing.T) {
	stored := "tkh_" + strings.Repeat("a", 64)
	require.Equal(t, stored, apiKeyLookupValue(stored))
	for _, raw := range []string{"sk-personal-secret", "tkh_not-a-digest", "tkh_" + strings.Repeat("z", 64)} {
		require.Equal(t, service.APIKeyStoredValue(raw), apiKeyLookupValue(raw))
	}
}

func TestStagedPersonalFundingFenceReleasedInSettlementTransaction(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	mock.ExpectBegin()
	tx, err := db.BeginTx(context.Background(), nil)
	require.NoError(t, err)
	// A zero-cost accepted request must also release its transfer fence. Missing
	// this in the batch fast path locks future wallet transfers indefinitely.
	mock.ExpectExec("DELETE FROM personal_transfer_leases").WithArgs("personal-lease", int64(7)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	cmd := &service.UsageBillingCommand{UserID: 7, FundingLeaseID: "personal-lease"}
	err = (&usageBillingRepository{}).applyStagedBatchEffects(context.Background(), tx, 7,
		[]*service.UsageBillingCommand{cmd}, []bool{true},
		[]service.UsageBillingBatchOutcome{{Result: &service.UsageBillingApplyResult{Applied: true}}})
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	require.NoError(t, mock.ExpectationsWereMet())
}
