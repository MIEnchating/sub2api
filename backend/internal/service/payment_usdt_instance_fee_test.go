//go:build unit

package service

import (
	"context"
	"errors"
	"strconv"
	"testing"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/require"
)

func TestUSDTExplicitInstanceRetainsItsFeeQuote(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	inst := client.PaymentProviderInstance.Create().SetName("chain").
		SetProviderKey(payment.TypeBinanceUSDT).SetSupportedTypes(payment.TypeBinanceUSDT).
		SetConfig("{}").SetFeeRate(2).SetEnabled(true).SaveX(ctx)
	svc := &PaymentService{entClient: client, configService: &PaymentConfigService{entClient: client}}
	req := CreateOrderRequest{PaymentType: payment.TypeBinanceUSDT, USDTProviderID: inst.ID, USDTNetwork: "BSC"}
	var selectedID int64
	quoteCtx := payment.WithInstanceQuote(ctx, "", func(selected *dbent.PaymentProviderInstance) (*payment.InstanceQuote, error) {
		selectedID = selected.ID
		rate, source := payment.ResolveInstanceFee(selected, req.PaymentType, 9)
		text, amount, err := calculateCreateOrderPayAmount(100, rate, "CNY")
		return &payment.InstanceQuote{FeeRate: rate, FeeSource: source, PayAmount: amount, PayAmountText: text}, err
	})
	sel, err := svc.selectUSDTInstance(quoteCtx, req)
	require.NoError(t, err)
	require.Equal(t, inst.ID, selectedID)
	require.Equal(t, strconv.FormatInt(inst.ID, 10), sel.InstanceID)
	require.NotEmpty(t, sel.ConfigRevision)
	require.Equal(t, 2.0, sel.Quote.FeeRate)
	require.Equal(t, "102.00", sel.Quote.PayAmountText)
	require.Equal(t, 102.0, sel.Quote.PayAmount)
	expected := errors.New("quote unavailable")
	_, err = svc.selectUSDTInstance(payment.WithInstanceQuote(ctx, "", func(*dbent.PaymentProviderInstance) (*payment.InstanceQuote, error) { return nil, expected }), req)
	require.ErrorIs(t, err, expected)
}
