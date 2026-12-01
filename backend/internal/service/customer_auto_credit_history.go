package service

import (
	"context"
	"time"
)

// AutoCreditRepository only reads the retained ledger. Automatic issuance and
// configuration remain retired; customer history cannot change balances.
type AutoCreditRepository interface {
	GetPage(context.Context, int64, string, int64) (*AutoCreditState, error)
}
type AutoCreditConfig struct {
	Enabled bool
	Version int64
}
type AutoCreditEntry struct {
	ID, UserID, Epoch             int64
	Trigger, Note, Amount, Status string
	CreatedAt                     time.Time
	SettledAt                     *time.Time
	SettledBy                     *int64
}
type AutoCreditState struct {
	Config       AutoCreditConfig
	Outstanding  string
	HasMore      bool
	NextBeforeID int64
	Entries      []AutoCreditEntry
}
