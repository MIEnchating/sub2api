package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestExcelBPSWarmTargetsUseConfiguredConcurrency(t *testing.T) {
	makeAccount := func(n int, source string) Account {
		a := *excelAccount()
		a.Concurrency = n
		a.Status = StatusActive
		a.Schedulable = true
		a.Extra["openai_excel_bps_mihomo"] = true
		a.Extra[ExcelBPSProxySourceKey] = source
		return a
	}
	a := makeAccount(4, "mihomo")
	b := makeAccount(3, "mihomo")
	c := makeAccount(2, ExcelBPSProxySourceIPPool)
	off := makeAccount(90, "mihomo")
	off.Extra["openai_excel_bps_mihomo"] = false
	inactive := makeAccount(90, "mihomo")
	inactive.Status = "disabled"
	paused := makeAccount(90, "mihomo")
	paused.Schedulable = false
	m, s, _ := excelBPSWarmTargets([]Account{a, b, c, off, inactive, paused}, true)
	require.Equal(t, 7, m)
	require.Equal(t, 2, s)
	a.Concurrency = 9
	m, s, _ = excelBPSWarmTargets([]Account{a, c}, true)
	require.Equal(t, 9, m)
	require.Equal(t, 2, s)
	large := makeAccount(100000, "mihomo")
	m, _, _ = excelBPSWarmTargets([]Account{large, large}, true)
	require.Equal(t, excelBPSWarmMaxTarget, m)
}

func TestExcelBPSWarmRequestRecoveryDoesNotMutateAccount(t *testing.T) {
	account := recoveryTestAccount(time.Now())
	account.Concurrency = 6
	account.Extra[ExcelBPSProxyModeKey] = ExcelBPSProxyModeRequest
	account.Extra[ExcelBPSProxyIDsKey] = []int64{11, 22}
	projection, recovery := effectiveExcelBPSWarmAccount(account)
	require.True(t, recovery)
	require.True(t, projection.ExcelBPSRequestProxyEnabled())
	require.Equal(t, []int64{11, 22}, projection.ExcelBPSRequestProxyIDs())
	require.Equal(t, 6, projection.Concurrency, "group projection must retain account settings")
	managed, static, _ := excelBPSWarmTargets([]Account{*account}, true)
	require.Zero(t, managed)
	require.Equal(t, 1, static, "recovery target only needs one healthy exit")
	require.False(t, account.IsExcelBPSEnabled(), "warming cannot re-enable the stored account")
	require.Equal(t, 6, account.Concurrency)
}

func TestExcelBPSWarmTargetsKeepExplicitRequestProxiesWhenBPSDisabled(t *testing.T) {
	bps := *excelAccount()
	bps.ID, bps.Concurrency = 1, 5
	bps.Status, bps.Schedulable = StatusActive, true
	bps.Extra[ExcelBPSProxyModeKey] = ExcelBPSProxyModeRequest
	bps.Extra[ExcelBPSProxyIDsKey] = []int64{11}
	native := *excelAccount()
	native.ID, native.Concurrency = 2, 3
	native.Status, native.Schedulable = StatusActive, true
	native.Extra = map[string]any{OpenAIProxyModeKey: OpenAIProxyModeRequest, OpenAIProxyIDsKey: []int64{22}}

	managed, static, groups := excelBPSWarmTargets([]Account{bps, native}, false)
	require.Zero(t, managed)
	require.Equal(t, 3, static)
	require.Equal(t, map[int64][]int64{2: {22}}, groups)
}

type warmProjectionRepo struct {
	AccountRepository
	projectionCalls int
	legacyCalls     int
}

func (r *warmProjectionRepo) ListBPSWarmAccounts(context.Context) ([]Account, error) {
	r.projectionCalls++
	return nil, errors.New("projection unavailable")
}

func (r *warmProjectionRepo) ListByPlatform(context.Context, string) ([]Account, error) {
	r.legacyCalls++
	return nil, errors.New("full hydration must not be retried")
}

func TestBPSWarmUsesProjectionWithoutFullHydrationFallback(t *testing.T) {
	repo := &warmProjectionRepo{}
	svc := &OpenAIGatewayService{accountRepo: repo}
	svc.syncBPSWarmPool(context.Background())
	require.Equal(t, 1, repo.projectionCalls)
	require.Zero(t, repo.legacyCalls)
}

type warmLifecycleRepo struct {
	AccountRepository
	started chan struct{}
}

func (r *warmLifecycleRepo) ListByPlatform(ctx context.Context, _ string) ([]Account, error) {
	close(r.started)
	<-ctx.Done()
	return nil, ctx.Err()
}
func TestExcelBPSWarmWorkerStartsBeforeTrafficAndStops(t *testing.T) {
	repo := &warmLifecycleRepo{started: make(chan struct{})}
	svc := &OpenAIGatewayService{accountRepo: repo}
	svc.StartBPSWarmPool()
	svc.StartBPSWarmPool()
	select {
	case <-repo.started:
	case <-time.After(time.Second):
		t.Fatal("worker did not start without a request")
	}
	done := make(chan struct{})
	go func() { svc.StopBPSWarmPool(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker did not stop")
	}
	svc.StartBPSWarmPool()
	svc.StopBPSWarmPool()
}

func TestExcelBPSWarmPausedRequestProxyPreservesGlobalGates(t *testing.T) {
	paused := *excelAccount()
	paused.ID, paused.Concurrency = 1, 3
	paused.Status, paused.Schedulable = StatusActive, false
	paused.Extra = map[string]any{OpenAIProxyModeKey: OpenAIProxyModeRequest, OpenAIProxyIDsKey: []int64{22}}
	legacy := *excelAccount()
	legacy.ID, legacy.Concurrency = 2, 5
	legacy.Status, legacy.Schedulable = StatusActive, true
	legacy.Extra[ExcelBPSProxyModeKey] = ExcelBPSProxyModeRequest
	legacy.Extra[ExcelBPSProxyIDsKey] = []int64{11}
	disabled := paused
	disabled.ID, disabled.Status = 3, StatusDisabled
	managed, static, groups := excelBPSWarmTargets([]Account{paused, legacy, disabled}, false)
	require.Zero(t, managed)
	require.Equal(t, 3, static)
	require.Equal(t, map[int64][]int64{1: {22}}, groups)
	require.False(t, paused.Schedulable, "catalog warmup must not admit generation")
}
