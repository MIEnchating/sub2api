//go:build unit

package repository

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestCustomerAutoCreditHistoryOwnSnapshotAndCursor(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND deleted_at IS NULL)`)).WithArgs(int64(8)).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT COALESCE(SUM(amount) FILTER (WHERE status='pending'),0)::text FROM auto_credit_ledger WHERE user_id=$1`)).WithArgs(int64(8)).WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow("100.00000001"))
	rows := sqlmock.NewRows([]string{"id", "amount", "status", "created_at", "settled_at"})
	now := time.Now()
	for id := int64(99); id >= 49; id-- {
		rows.AddRow(id, "0.00000001", "pending", now, nil)
	}
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id,amount::text,status,created_at,settled_at FROM auto_credit_ledger WHERE user_id=$1 AND ($2::bigint=0 OR id<$2) ORDER BY id DESC LIMIT 51`)).WithArgs(int64(8), int64(100)).WillReturnRows(rows)
	mock.ExpectCommit()
	state, err := NewCustomerAutoCreditHistoryRepository(db).GetPage(context.Background(), 8, "all", 100)
	require.NoError(t, err)
	require.Equal(t, "100.00000001", state.Outstanding)
	require.Len(t, state.Entries, 50)
	require.True(t, state.HasMore)
	require.EqualValues(t, 50, state.NextBeforeID)
	require.False(t, state.Config.Enabled, "retained configuration cannot revive retired automatic issuance")
	require.Empty(t, state.Entries[0].Trigger)
	require.Empty(t, state.Entries[0].Note)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestCustomerAutoCreditHistoryRejectsDeletedUser(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT EXISTS").WithArgs(int64(8)).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectRollback()
	_, err = NewCustomerAutoCreditHistoryRepository(db).GetPage(context.Background(), 8, "all", 0)
	require.ErrorIs(t, err, service.ErrUserNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}
