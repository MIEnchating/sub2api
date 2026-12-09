package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/bepusdt"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/payment/provider"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

type BinancePaymentQuote struct {
	BaseAmount string
	Rate       string
	QuotedAt   string
}
type BinancePaymentDetails struct {
	CNYAmount    string `json:"cny_amount,omitempty"`
	CNYPayAmount string `json:"cny_pay_amount,omitempty"`
	Reference    string `json:"reference"`
	ReceiverID   string `json:"receiver_id"`
	ExactAmount  string `json:"exact_amount"`
	FiatAmount   string `json:"fiat_amount"`
	Currency     string `json:"currency"`
	Rate         string `json:"rate"`
	QuotedAt     string `json:"quoted_at"`
}

func quoteBinancePayment(ctx context.Context, currency, fiatAmount string) (*BinancePaymentQuote, error) {
	rate, err := bepusdt.QuoteRate(ctx, "USDT", currency)
	if err != nil {
		return nil, infraerrors.ServiceUnavailable("BINANCE_RATE_UNAVAILABLE", "USDT exchange rate is unavailable; configure and synchronize the selected rate source")
	}
	amount, err := decimal.NewFromString(fiatAmount)
	if err != nil || !amount.IsPositive() {
		return nil, fmt.Errorf("invalid Binance UID fiat amount")
	}
	return &BinancePaymentQuote{BaseAmount: amount.Div(rate).RoundCeil(2).StringFixed(2), Rate: rate.String(), QuotedAt: time.Now().UTC().Format(time.RFC3339Nano)}, nil
}

// Protocol identity comes from the frozen currency/amount snapshot, never from
// the presence of a receipt reference: a damaged modern order must fail closed.
func isLegacyBinancePaymentOrder(order *dbent.PaymentOrder) bool {
	snapshot := psOrderProviderSnapshot(order)
	return snapshot != nil && snapshot.ProviderKey == payment.TypeBinancePay && snapshot.Currency == "USDT" &&
		psSnapshotStringValue(order.ProviderSnapshot["crypto_amount"]) == "" &&
		psSnapshotStringValue(order.ProviderSnapshot["crypto_base_amount"]) == "" &&
		psSnapshotStringValue(order.ProviderSnapshot["payment_reference"]) == ""
}

func PaymentOrderBinanceDetails(order *dbent.PaymentOrder) *BinancePaymentDetails {
	if isLegacyBinancePaymentOrder(order) {
		return legacyPaymentOrderBinanceDetails(order)
	}
	snapshot := psOrderProviderSnapshot(order)
	if snapshot == nil || snapshot.ProviderKey != payment.TypeBinancePay {
		return nil
	}
	return &BinancePaymentDetails{Reference: psSnapshotStringValue(order.ProviderSnapshot["payment_reference"]), ReceiverID: snapshot.MerchantID, ExactAmount: psSnapshotStringValue(order.ProviderSnapshot["crypto_amount"]),
		FiatAmount: payment.FormatAmountForCurrency(order.PayAmount, snapshot.Currency), Currency: snapshot.Currency,
		Rate: psSnapshotStringValue(order.ProviderSnapshot["crypto_rate"]), QuotedAt: psSnapshotStringValue(order.ProviderSnapshot["rate_quoted_at"])}
}

// The payable amount uses cents. A random reference in the transfer note
// identifies the local order even when amounts coincide.
func reserveBinancePaymentAmount(ctx context.Context, tx *dbent.Tx, order *dbent.PaymentOrder, cfg map[string]string) (*dbent.PaymentOrder, error) {
	if psSnapshotStringValue(order.ProviderSnapshot["crypto_base_amount"]) == "" {
		return reserveLegacyBinancePaymentAmount(ctx, tx, order, cfg)
	}
	receiverID := strings.TrimSpace(cfg["receiverId"])
	amount, err := decimal.NewFromString(psSnapshotStringValue(order.ProviderSnapshot["crypto_base_amount"]))
	if receiverID == "" || err != nil || !amount.IsPositive() || !amount.Equal(amount.Truncate(2)) || amount.GreaterThan(decimal.NewFromInt(1000000)) {
		return nil, fmt.Errorf("invalid binance UID amount or receiving account")
	}
	var random [16]byte
	if _, err = rand.Read(random[:]); err != nil {
		return nil, err
	}
	reference := "S2" + hex.EncodeToString(random[:])
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('binance-match:' || $1,0))`, receiverID); err != nil {
		return nil, err
	}
	baseCents := amount.Mul(decimal.NewFromInt(100)).IntPart()
	rows, err := tx.QueryContext(ctx, `SELECT candidate FROM generate_series($2::bigint,$2::bigint+99) candidate WHERE NOT EXISTS (SELECT 1 FROM binance_uid_payment_allocations a WHERE a.receiver_id=$1 AND a.amount_cents=candidate AND a.expires_at>$3) ORDER BY candidate LIMIT 1`, receiverID, baseCents, time.Now().Add(-24*time.Hour))
	if err != nil {
		return nil, err
	}
	var cents int64
	if !rows.Next() {
		_ = rows.Close()
		return nil, infraerrors.TooManyRequests("BINANCE_AMOUNT_BUSY", "no payment amount available; choose another payment method or try later")
	}
	scanErr := rows.Scan(&cents)
	closeErr := rows.Close()
	if scanErr != nil {
		return nil, scanErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO binance_uid_payment_allocations(receiver_id,reference,order_id,amount_cents,starts_at,expires_at,user_id,client_ip) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, receiverID, reference, order.ID, cents, order.CreatedAt.Truncate(time.Millisecond), order.ExpiresAt.Truncate(time.Millisecond), order.UserID, order.ClientIP); err != nil {
		return nil, fmt.Errorf("reserve binance UID reference: %w", err)
	}
	snapshot := make(map[string]any, len(order.ProviderSnapshot)+2)
	for k, v := range order.ProviderSnapshot {
		snapshot[k] = v
	}
	snapshot["crypto_amount"], snapshot["payment_reference"] = decimal.NewFromInt(cents).Div(decimal.NewFromInt(100)).StringFixed(2), reference
	return tx.PaymentOrder.UpdateOneID(order.ID).SetProviderSnapshot(snapshot).Save(ctx)
}
func validateBinanceReceipt(order *dbent.PaymentOrder, metadata map[string]string) error {
	d := PaymentOrderBinanceDetails(order)
	if isLegacyBinancePaymentOrder(order) {
		return nil
	}
	if d == nil || d.ExactAmount == "" || metadata["crypto_amount"] != d.ExactAmount || d.Reference == "" || (metadata["payment_reference"] != "" && metadata["payment_reference"] != d.Reference) {
		return fmt.Errorf("binance UID crypto receipt amount does not match frozen order quote")
	}
	if metadata["payment_reference"] == "" {
		at, err := strconv.ParseInt(metadata["transaction_time_ms"], 10, 64)
		if err != nil || at < order.CreatedAt.UnixMilli() || at > order.ExpiresAt.UnixMilli() || at > time.Now().Add(time.Minute).UnixMilli() {
			return fmt.Errorf("binance unreferenced receipt time is invalid")
		}
	}
	return nil
}
func normalizeBinanceSettlement(order *dbent.PaymentOrder, result *payment.QueryOrderResponse) error {
	if isLegacyBinancePaymentOrder(order) {
		return nil
	}
	if err := validateProviderSnapshotMetadata(order, payment.TypeBinancePay, result.Metadata); err != nil {
		return err
	}
	if err := validateBinanceReceipt(order, result.Metadata); err != nil {
		return err
	}
	amount, err := payment.AmountToMinorUnit(strconv.FormatFloat(result.Amount, 'f', -1, 64), "USDT")
	expected, expectedErr := payment.AmountToMinorUnit(result.Metadata["crypto_amount"], "USDT")
	if err != nil || expectedErr != nil || amount != expected {
		return fmt.Errorf("binance UID query amount mismatch")
	}
	result.Amount = order.PayAmount // The existing ledger settles the original fiat order amount.
	return nil
}

func (s *PaymentService) claimBinanceReceiptWithMetadata(ctx context.Context, order *dbent.PaymentOrder, tradeNo string, metadata map[string]string) error {
	d := PaymentOrderBinanceDetails(order)
	if d == nil || d.ReceiverID == "" || tradeNo == "" {
		return fmt.Errorf("binance receipt identity is missing")
	}
	if isLegacyBinancePaymentOrder(order) {
		return s.claimBinanceReceipt(ctx, order, tradeNo)
	}
	if err := validateBinanceReceipt(order, metadata); err != nil {
		return err
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('binance-match:' || $1,0))`, d.ReceiverID); err != nil {
		return err
	}
	if metadata["payment_reference"] == "" && metadata["verified_binance_order_id"] == "" {
		cents, err := payment.AmountToMinorUnit(d.ExactAmount, "USDT")
		if err != nil {
			return err
		}
		ms, err := strconv.ParseInt(metadata["transaction_time_ms"], 10, 64)
		if err != nil {
			return err
		}
		at := time.UnixMilli(ms)
		// Keep historical reservations even after cancellation or deletion: a late
		// receipt must not become uniquely attributable merely because a row vanished.
		rows, err := tx.QueryContext(ctx, `SELECT count(*),COALESCE(min(order_id),0) FROM binance_uid_payment_allocations WHERE receiver_id=$1 AND amount_cents=$2 AND starts_at<=$3 AND expires_at>=$3`, d.ReceiverID, cents, at)
		if err != nil {
			return err
		}
		var count, owner int64
		if !rows.Next() {
			_ = rows.Close()
			return fmt.Errorf("binance candidate query returned no result")
		}
		scanErr := rows.Scan(&count, &owner)
		closeErr := rows.Close()
		if scanErr != nil {
			return scanErr
		}
		if closeErr != nil {
			return closeErr
		}
		if count != 1 || owner != order.ID {
			return infraerrors.Conflict("BINANCE_PAYMENT_AMBIGUOUS", "multiple same-amount orders overlap this transfer; reconciliation is required")
		}
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO binance_payment_receipts(receiver_id,transaction_id,order_id) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, d.ReceiverID, tradeNo, order.ID); err != nil {
		return fmt.Errorf("claim binance receipt: %w", err)
	}
	rows, err := tx.QueryContext(ctx, `SELECT order_id FROM binance_payment_receipts WHERE receiver_id=$1 AND transaction_id=$2`, d.ReceiverID, tradeNo)
	if err != nil {
		return err
	}
	if !rows.Next() {
		_ = rows.Close()
		return fmt.Errorf("binance order already has a different receipt")
	}
	var owner int64
	scanErr := rows.Scan(&owner)
	closeErr := rows.Close()
	if scanErr != nil {
		return scanErr
	}
	if closeErr != nil {
		return closeErr
	}
	if owner != order.ID {
		return fmt.Errorf("binance receipt already belongs to another order")
	}
	return tx.Commit()
}

// Rotate polls fairly; a large group of unpaid orders cannot starve later ones.
func (s *PaymentService) ReconcileBinancePaymentOrders(ctx context.Context) (int, error) {
	rows, err := s.entClient.QueryContext(ctx, `SELECT o.id FROM payment_orders o JOIN (SELECT order_id,last_checked_at FROM binance_payment_allocations UNION ALL SELECT order_id,last_checked_at FROM binance_uid_payment_allocations) a ON a.order_id=o.id WHERE o.provider_key='binance_pay' AND o.status IN ('PENDING','EXPIRED','CANCELLED') AND (o.created_at > NOW()-INTERVAL '23 hours' OR o.expires_at > NOW()) ORDER BY a.last_checked_at NULLS FIRST,o.id LIMIT 100`)
	if err != nil {
		return 0, err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			_ = rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	if closeErr := rows.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return 0, err
	}
	recovered := 0
	for _, id := range ids {
		if ctx.Err() != nil {
			return recovered, ctx.Err()
		}
		order, err := s.entClient.PaymentOrder.Get(ctx, id)
		if err != nil {
			continue
		}
		table := "binance_uid_payment_allocations"
		if isLegacyBinancePaymentOrder(order) {
			table = "binance_payment_allocations"
		}
		if _, err = s.entClient.ExecContext(ctx, `UPDATE `+table+` SET last_checked_at=NOW() WHERE order_id=$1`, id); err != nil {
			return recovered, err
		}
		if s.reconcilePaid(ctx, order) == checkPaidResultAlreadyPaid {
			recovered++
		}
	}
	return recovered, nil
}

type BinanceCustomerPaymentDetails struct {
	Reference   string `json:"reference"`
	ReceiverID  string `json:"receiver_id"`
	ExactAmount string `json:"exact_amount"`
	ReceiveLink string `json:"receive_link,omitempty"`
}

func PaymentOrderBinanceCustomerDetails(order *dbent.PaymentOrder) *BinanceCustomerPaymentDetails {
	// Binance returns PayURL only after account/permission validation, and the
	// create path persists it after that call succeeds. The snapshot alone is
	// written before validation. Keep verified history visible for recovery,
	// regardless of the order's current status.
	if order == nil || strings.TrimSpace(psStringValue(order.PayURL)) == "" {
		return nil
	}
	d := PaymentOrderBinanceDetails(order)
	if d == nil {
		return nil
	}
	result := &BinanceCustomerPaymentDetails{Reference: d.Reference, ReceiverID: d.ReceiverID, ExactAmount: d.ExactAmount}
	if order.QrCode != nil && provider.ValidBinanceReceiveLink(*order.QrCode) {
		result.ReceiveLink = *order.QrCode
	}
	return result
}

// ClaimBinanceOrder accepts only a locally owned order, then verifies the pasted
// Binance order ID against the authenticated upstream receipt. It never trusts
// a browser's assertion that payment completed.
func (s *PaymentService) ClaimBinanceOrder(ctx context.Context, orderID, userID int64, receiptID string) (*dbent.PaymentOrder, error) {
	if len(receiptID) < 6 || len(receiptID) > 32 {
		return nil, infraerrors.BadRequest("BINANCE_RECEIPT_INVALID", "invalid Binance order ID")
	}
	for _, r := range receiptID {
		if r < '0' || r > '9' {
			return nil, infraerrors.BadRequest("BINANCE_RECEIPT_INVALID", "invalid Binance order ID")
		}
	}
	order, err := s.GetOrder(ctx, orderID, userID)
	if err != nil {
		return nil, err
	}
	details := PaymentOrderBinanceDetails(order)
	if details == nil {
		return nil, infraerrors.BadRequest("BINANCE_ORDER_REQUIRED", "this is not a Binance UID order")
	}
	if order.Status == OrderStatusCompleted {
		return order, nil
	}
	if order.Status != OrderStatusPending && order.Status != OrderStatusExpired && order.Status != OrderStatusCancelled {
		return nil, infraerrors.Conflict("INVALID_STATUS", "order cannot be verified in this state")
	}
	prov, err := s.getOrderProvider(ctx, order)
	if err != nil {
		return nil, err
	}
	query, ok := prov.(payment.OrderQueryProvider)
	if !ok {
		return nil, fmt.Errorf("binance query provider unavailable")
	}
	result, err := query.QueryPaymentOrder(ctx, payment.OrderQueryRequest{OrderID: order.OutTradeNo, Reference: details.Reference, Amount: details.ExactAmount, CreatedAt: order.CreatedAt, ExpiresAt: order.ExpiresAt, BinanceOrderID: receiptID})
	if err != nil {
		return nil, infraerrors.ServiceUnavailable("BINANCE_CHECK_UNAVAILABLE", "payment verification is temporarily unavailable")
	}
	if result == nil || result.Status != payment.ProviderStatusPaid || result.Metadata["verified_binance_order_id"] != receiptID {
		return nil, infraerrors.BadRequest("BINANCE_RECEIPT_NOT_MATCHED", "no matching payment found for this order")
	}
	if err = normalizeBinanceSettlement(order, result); err != nil {
		return nil, err
	}
	if err = s.HandlePaymentNotification(ctx, &payment.PaymentNotification{TradeNo: result.TradeNo, OrderID: order.OutTradeNo, Amount: result.Amount, Status: payment.NotificationStatusSuccess, Metadata: result.Metadata}, payment.TypeBinancePay); err != nil {
		return nil, err
	}
	return s.GetOrder(ctx, orderID, userID)
}

func reserveLegacyBinancePaymentAmount(ctx context.Context, tx *dbent.Tx, order *dbent.PaymentOrder, cfg map[string]string) (*dbent.PaymentOrder, error) {
	receiverID := strings.TrimSpace(cfg["receiverId"])
	prefix, err := strconv.Atoi(cfg["amountPrefix"])
	if err != nil || prefix < 1 || prefix > 99 || receiverID == "" {
		return nil, fmt.Errorf("binance pay requires a receiver UID and unique environment prefix (1-99)")
	}
	baseAmount := decimal.NewFromFloat(order.PayAmount)
	if !baseAmount.Equal(baseAmount.Round(2)) {
		return nil, fmt.Errorf("binance pay base amount must have at most two decimal places")
	}
	base := baseAmount.Mul(decimal.NewFromInt(100000000))
	if !base.IsPositive() || base.GreaterThan(decimal.NewFromInt(100000000000000)) {
		return nil, fmt.Errorf("binance pay amount must be positive and at most 1000000 USDT")
	}
	// Reserve a per-environment sub-cent suffix. Prefixes must differ when the
	// same Binance account is connected to separate databases/sites.
	for attempt := 0; attempt < 32; attempt++ {
		random, err := rand.Int(rand.Reader, big.NewInt(9999))
		if err != nil {
			return nil, err
		}
		units := base.IntPart() + int64(prefix)*10000 + random.Int64() + 1
		result, err := tx.ExecContext(ctx, `INSERT INTO binance_payment_allocations(receiver_id,amount_units,order_id) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, receiverID, units, order.ID)
		if err != nil {
			return nil, fmt.Errorf("reserve Binance Pay amount: %w", err)
		}
		n, err := result.RowsAffected()
		if err != nil {
			return nil, err
		}
		if n == 0 {
			continue
		}
		amount := decimal.NewFromInt(units).Div(decimal.NewFromInt(100000000)).InexactFloat64()
		return tx.PaymentOrder.UpdateOneID(order.ID).SetPayAmount(amount).Save(ctx)
	}
	return nil, fmt.Errorf("no unique Binance Pay amount available; choose a different recharge amount")
}
func (s *PaymentService) claimBinanceReceipt(ctx context.Context, order *dbent.PaymentOrder, tradeNo string) error {
	details := PaymentOrderBinanceDetails(order)
	if details == nil || details.ReceiverID == "" || tradeNo == "" {
		return fmt.Errorf("binance pay receipt identity is missing")
	}
	_, err := s.entClient.ExecContext(ctx, `INSERT INTO binance_payment_receipts(receiver_id,transaction_id,order_id) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, details.ReceiverID, tradeNo, order.ID)
	if err != nil {
		return fmt.Errorf("claim Binance Pay receipt: %w", err)
	}
	rows, err := s.entClient.QueryContext(ctx, `SELECT order_id FROM binance_payment_receipts WHERE receiver_id=$1 AND transaction_id=$2`, details.ReceiverID, tradeNo)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return fmt.Errorf("binance pay order already has a different receipt")
	}
	var owner int64
	if err = rows.Scan(&owner); err != nil {
		return err
	}
	if owner != order.ID {
		return fmt.Errorf("binance pay receipt is already assigned to another order")
	}
	return rows.Err()
}
func legacyPaymentOrderBinanceDetails(order *dbent.PaymentOrder) *BinancePaymentDetails {
	snapshot := psOrderProviderSnapshot(order)
	if snapshot == nil || snapshot.ProviderKey != payment.TypeBinancePay {
		return nil
	}
	return &BinancePaymentDetails{
		ReceiverID:   snapshot.MerchantID,
		ExactAmount:  payment.FormatAmountForCurrency(order.PayAmount, "USDT"),
		CNYAmount:    psSnapshotStringValue(order.ProviderSnapshot["cny_amount"]),
		CNYPayAmount: psSnapshotStringValue(order.ProviderSnapshot["cny_pay_amount"]),
		Rate:         psSnapshotStringValue(order.ProviderSnapshot["usdt_cny_rate"]),
		QuotedAt:     psSnapshotStringValue(order.ProviderSnapshot["rate_quoted_at"]),
	}
}
