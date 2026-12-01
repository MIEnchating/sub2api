package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/service"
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
