package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

type customerAutoCreditHistoryRepository struct{ db *sql.DB }

func NewCustomerAutoCreditHistoryRepository(db *sql.DB) service.AutoCreditRepository {
	return &customerAutoCreditHistoryRepository{db: db}
}

// GetPage uses one read-only snapshot for debt and cursor pagination. Only the
// caller's ledger is selected; retired configuration cannot enable issuance.
func (r *customerAutoCreditHistoryRepository) GetPage(ctx context.Context, userID int64, status string, before int64) (*service.AutoCreditState, error) {
	if userID <= 0 || before < 0 || status != "all" {
		return nil, errors.New("invalid customer credit history query")
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	var exists bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND deleted_at IS NULL)`, userID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, service.ErrUserNotFound
	}
	out := &service.AutoCreditState{Entries: make([]service.AutoCreditEntry, 0)}
	if err = tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(amount) FILTER (WHERE status='pending'),0)::text FROM auto_credit_ledger WHERE user_id=$1`, userID).Scan(&out.Outstanding); err != nil {
		return nil, err
	}
	const pageSize = 50
	rows, err := tx.QueryContext(ctx, `SELECT id,amount::text,status,created_at,settled_at FROM auto_credit_ledger WHERE user_id=$1 AND ($2::bigint=0 OR id<$2) ORDER BY id DESC LIMIT 51`, userID, before)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var entry service.AutoCreditEntry
		if err = rows.Scan(&entry.ID, &entry.Amount, &entry.Status, &entry.CreatedAt, &entry.SettledAt); err != nil {
			_ = rows.Close()
			return nil, err
		}
		out.Entries = append(out.Entries, entry)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return nil, err
	}
	if len(out.Entries) > pageSize {
		out.HasMore = true
		out.Entries = out.Entries[:pageSize]
	}
	if out.HasMore {
		out.NextBeforeID = out.Entries[len(out.Entries)-1].ID
	}
	return out, tx.Commit()
}

// OutstandingByUsers returns only pending totals for the requested admin page.
func (r *customerAutoCreditHistoryRepository) OutstandingByUsers(ctx context.Context, ids []int64) (map[int64]string, error) {
	out := make(map[int64]string, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT requested.user_id,
       COALESCE(SUM(ledger.amount) FILTER (WHERE ledger.status='pending'), 0)::text
FROM unnest($1::bigint[]) AS requested(user_id)
LEFT JOIN auto_credit_ledger AS ledger ON ledger.user_id=requested.user_id
GROUP BY requested.user_id`, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id int64
		var amount string
		if err := rows.Scan(&id, &amount); err != nil {
			return nil, err
		}
		out[id] = amount
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
