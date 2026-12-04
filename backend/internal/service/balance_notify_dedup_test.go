//go:build unit

package service

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBalanceNotifyDeductionKey(t *testing.T) {
	require.Equal(t, "42:req-1", balanceNotifyDeductionKey(42, "req-1"))
	require.Equal(t, "42:req-1", balanceNotifyDeductionKey(42, "  req-1  "))
	require.Empty(t, balanceNotifyDeductionKey(42, "   "))
}

func TestBalanceLowReminderKeyIsStablePerDeduction(t *testing.T) {
	first := balanceLowReminderKey("42:req-1")
	require.NotEmpty(t, first)
	require.True(t, strings.HasPrefix(first, "deduction:"))
	require.Equal(t, first, balanceLowReminderKey("42:req-1"))
	require.NotEqual(t, first, balanceLowReminderKey("42:req-2"), "another deduction must alert again")
	require.NotEqual(t, first, balanceLowReminderKey("43:req-1"), "the same request id under another key must not dedup")
}

func TestBalanceLowReminderKeyFallsBackToUTCDate(t *testing.T) {
	require.Regexp(t, `^\d{4}-\d{2}-\d{2}$`, balanceLowReminderKey(""))
}

func TestBalanceLowDeliveryKeyScopesDedupToTheDeduction(t *testing.T) {
	deliveryKey := func(deduction string) string {
		return notificationEmailDeliveryKey(
			NotificationEmailEventBalanceLow,
			"balance_low",
			"7",
			"user@example.com",
			balanceLowReminderKey(deduction),
		)
	}

	first := deliveryKey("42:req-1")
	require.NotEmpty(t, first)
	require.Equal(t, first, deliveryKey("42:req-1"), "replaying the same deduction must hit the same delivery record")
	require.NotEqual(t, first, deliveryKey("42:req-2"), "a new crossing on the same day must send again")
}

func TestBalanceCommittedDeductionRepeatsCrossingWithoutRepeatingDelivery(t *testing.T) {
	svc, _, mail, user := balanceRejectionFixture(t)
	t.Cleanup(svc.Stop)
	ctx := context.Background()
	svc.CheckBalanceAfterDeductionWithKey(ctx, user, 11, 2, "42:first")
	svc.CheckBalanceAfterDeductionWithKey(ctx, user, 11, 2, "42:first")
	require.Equal(t, int32(1), mail.calls.Load(), "replayed deduction must stay deduplicated")
	svc.CheckBalanceAfterDeductionWithKey(ctx, user, 11, 2, "42:second")
	require.Equal(t, int32(2), mail.calls.Load(), "a distinct committed crossing must not be suppressed by a daily marker or rejection cooldown")
}
