//go:build unit

package service

import (
	"context"
	"database/sql"
	"testing"

	"entgo.io/ent/dialect"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestCreateProviderInstanceRejectsIncompleteBinanceUID(t *testing.T) {
	for _, config := range []map[string]string{
		nil,
		{"receiverId": "1234", "apiKey": "synthetic", "secretKey": "synthetic"},
		{"currency": "USDT", "amountPrefix": "0.01"},
		{"currency": "INVALID"},
	} {
		svc := &PaymentConfigService{}
		_, err := svc.CreateProviderInstance(context.Background(), CreateProviderInstanceRequest{
			ProviderKey: payment.TypeBinancePay,
			Name:        "Legacy UID",
			Config:      config,
		})
		require.Error(t, err)
		require.Equal(t, "VALIDATION_ERROR", infraerrors.FromError(err).Reason)
	}
}

func TestPaymentConfigKeepsLegacyUIDManageableButNotAvailable(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	lockDriver := &legacyUIDTestDriver{Driver: client.Driver()}
	svc := &PaymentConfigService{entClient: dbent.NewClient(dbent.Driver(lockDriver))}
	legacy, err := client.PaymentProviderInstance.Create().
		SetProviderKey(payment.TypeBinancePay).
		SetName("Legacy UID").
		SetConfig(`{"receiverId":"1234"}`).
		SetSupportedTypes(payment.TypeBinancePay).
		SetEnabled(true).
		Save(ctx)
	require.NoError(t, err)
	_, err = client.PaymentProviderInstance.Create().
		SetProviderKey(payment.TypeBinanceUSDT).
		SetName("On-chain USDT").
		SetConfig(`{}`).
		SetSupportedTypes(payment.TypeBinanceUSDT).
		SetLimits(`{"binance_usdt":{"singleMin":10,"singleMax":100}}`).
		SetEnabled(true).
		Save(ctx)
	require.NoError(t, err)

	available, err := svc.GetAvailableMethodLimits(ctx)
	require.NoError(t, err)
	require.NotContains(t, available.Methods, payment.TypeBinancePay)
	require.Contains(t, available.Methods, payment.TypeBinanceUSDT)
	require.Equal(t, 10.0, available.GlobalMin)
	require.Equal(t, 100.0, available.GlobalMax)

	limits, err := svc.GetMethodLimits(ctx, []string{payment.TypeBinancePay, payment.TypeBinanceUSDT})
	require.NoError(t, err)
	require.Len(t, limits, 1)
	require.Equal(t, payment.TypeBinanceUSDT, limits[0].PaymentType)
	require.Equal(t, "CNY", limits[0].Currency, "checkout limits describe the CNY input, before conversion to on-chain USDT")
	require.Equal(t, 10.0, limits[0].SingleMin)
	require.Equal(t, 100.0, limits[0].SingleMax)

	name := "Archived UID receiver"
	updated, err := svc.UpdateProviderInstance(ctx, legacy.ID, UpdateProviderInstanceRequest{
		Name:    &name,
		Enabled: boolPtrValue(false),
	})
	require.NoError(t, err)
	require.Equal(t, []int64{legacy.ID}, lockDriver.lockedIDs)
	require.False(t, updated.Enabled)
	require.Equal(t, name, updated.Name)
	require.Equal(t, legacy.Config, updated.Config)

	instances, err := svc.ListProviderInstancesWithConfig(ctx)
	require.NoError(t, err)
	require.Len(t, instances, 2)
}

// This single-threaded SQLite test covers legacy configuration management.
// Adapt only the PostgreSQL instance lock; the real locking interleavings are
// covered by TestBinancePostgresInstanceMutationFences.
type legacyUIDTestDriver struct {
	dialect.Driver
	lockedIDs []int64
}

func (d *legacyUIDTestDriver) Tx(ctx context.Context) (dialect.Tx, error) {
	tx, err := d.Driver.Tx(ctx)
	if err != nil {
		return nil, err
	}
	return &legacyUIDTestTx{Tx: tx, driver: d}, nil
}

type legacyUIDTestTx struct {
	dialect.Tx
	driver *legacyUIDTestDriver
}

func (tx *legacyUIDTestTx) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	if query == `SELECT pg_advisory_xact_lock(hashtextextended('binance-instance:' || $1::text,0))` && len(args) == 1 {
		if id, ok := args[0].(int64); ok {
			tx.driver.lockedIDs = append(tx.driver.lockedIDs, id)
			return nil, nil
		}
	}
	var result sql.Result
	err := tx.Tx.Exec(ctx, query, args, &result)
	return result, err
}

func TestCreateProviderInstanceAllowsExplicitFiatBinanceUIDDraft(t *testing.T) {
	client := newPaymentConfigServiceTestClient(t)
	svc := &PaymentConfigService{entClient: client}
	instance, err := svc.CreateProviderInstance(t.Context(), CreateProviderInstanceRequest{
		ProviderKey: payment.TypeBinancePay, Name: "UID draft", Config: map[string]string{"currency": "CNY"},
	})
	require.NoError(t, err)
	require.False(t, instance.Enabled)
	require.False(t, instance.RefundEnabled)
	require.False(t, instance.AllowUserRefund)
}
