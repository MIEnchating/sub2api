package qqbot

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGrowthRuleWindowKeepsLiveLotteryEntitlement(t *testing.T) {
	cutoff := time.Now().UTC()
	task := newLotteryRechargeTask(50, 1)
	current := CheckinConfig{GrowthHistoryCutoff: &cutoff, Growth: GrowthConfig{
		Tasks:         []GrowthTask{{ID: "ordinary", Enabled: true, Kind: "usage_count", Target: 1, Chances: 1}},
		PeriodicTasks: []GrowthTask{task},
	}}
	applyGrowthHistoryCutoff(&current)
	require.Equal(t, &cutoff, current.Growth.Tasks[0].ProgressFrom)
	require.Nil(t, current.Growth.PeriodicTasks[0].ProgressFrom, "live draw quota uses lifetime valid recharge")
	next := current
	next.Growth.PeriodicTasks = []GrowthTask{newLotteryRechargeTask(100, 2)}
	// No transaction is needed: unchanged ordinary rules and a live quota must
	// never allocate a new activation timestamp or reset existing entitlement.
	require.NoError(t, setGrowthRuleStarts(context.Background(), nil, current, &next))
	require.Nil(t, next.Growth.PeriodicTasks[0].ProgressFrom)
	require.Equal(t, 100.0, next.Growth.lotteryRechargeTask().Target)
	require.Equal(t, 2, next.Growth.lotteryRechargeTask().reward().Quantity)
}
