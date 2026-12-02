package handler

import (
	"testing"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/require"
)

func TestPublicOrderResultPreservesChainCNYAndStripeSubtype(t *testing.T) {
	chain := &dbent.PaymentOrder{PayAmount: 1.51, PaymentType: payment.TypeBinanceUSDT,
		ProviderSnapshot: map[string]any{"provider_key": payment.TypeBinanceUSDT, "currency": "USDT", "cny_pay_amount": "10.00"}}
	public := buildPublicOrderResult(chain)
	require.Equal(t, "10.00", public.CNYPayAmount)
	require.Equal(t, "USDT", public.Currency)
	require.Equal(t, 1.51, public.PayAmount)
	require.Equal(t, "10.00", sanitizePaymentOrderForResponse(chain).USDT.CNYPayAmount)
	stripe := &dbent.PaymentOrder{PaymentType: payment.TypeStripe,
		ProviderSnapshot: map[string]any{"provider_key": payment.TypeStripe, "currency": "CNY", "payment_subtype": "card"}}
	require.Equal(t, "card", buildPublicOrderResult(stripe).PaymentSubtype)
	require.Equal(t, "card", sanitizePaymentOrderForResponse(stripe).PaymentSubtype)
	require.Empty(t, buildPublicOrderResult(stripe).CNYPayAmount)
}
