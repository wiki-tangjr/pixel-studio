package app

import "testing"

func TestMarkRechargeOrderPaidIsIdempotent(t *testing.T) {
	store := NewBusinessStateStore(NewRuntimeStateStore())
	order := store.CreateRechargeOrder(2, CreateRechargeOrderRequest{ProviderID: "sandbox", Amount: 30}, BillingSettingsConfig{CreditRatio: 10})

	paid, found, err := store.MarkRechargeOrderPaidWithCallback(order.OrderNo, "sandbox", map[string]interface{}{
		"signature_verified":  true,
		"signature_algorithm": "HMAC-SHA256",
		"signature_masked":    "12345678****abcd",
	})
	if err != nil || !found {
		t.Fatalf("expected first sandbox payment to succeed, found=%v err=%v", found, err)
	}
	if paid.Status != "paid" {
		t.Fatalf("expected paid status, got %s", paid.Status)
	}

	again, found, err := store.MarkRechargeOrderPaid(order.OrderNo, "sandbox")
	if err != nil || !found {
		t.Fatalf("expected repeated sandbox payment to be idempotent, found=%v err=%v", found, err)
	}
	if again.Status != "paid" {
		t.Fatalf("expected repeated payment to keep paid status, got %s", again.Status)
	}

	state, err := store.stateStore.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := countWalletTransactionsByRef(state.WalletTransactions, order.OrderNo); got != 1 {
		t.Fatalf("expected exactly one wallet transaction for repeated callback, got %d", got)
	}
	if got := countPaymentCallbacksByOrder(state.PaymentCallbacks, order.OrderNo); got != 1 {
		t.Fatalf("expected exactly one payment callback for repeated callback, got %d", got)
	}
	if len(state.PaymentCallbacks) == 0 || state.PaymentCallbacks[0].Message != "沙箱回调验签通过，订单已入账。" {
		t.Fatalf("expected signed sandbox callback message, got %#v", state.PaymentCallbacks)
	}
	if got := state.PaymentCallbacks[0].Metadata["signature_algorithm"]; got != "HMAC-SHA256" {
		t.Fatalf("expected callback signature metadata, got %#v", state.PaymentCallbacks[0].Metadata)
	}
}

func TestMarkRechargeOrderPaidBlocksClosedOrder(t *testing.T) {
	store := NewBusinessStateStore(NewRuntimeStateStore())
	order := store.CreateRechargeOrder(2, CreateRechargeOrderRequest{ProviderID: "sandbox", Amount: 30}, BillingSettingsConfig{CreditRatio: 10})

	closed, found, err := store.AdjustRechargeOrder(order.OrderNo, "closed", "timeout", "tester", "127.0.0.1")
	if err != nil || !found {
		t.Fatalf("expected close to succeed, found=%v err=%v", found, err)
	}
	if closed.Status != "closed" {
		t.Fatalf("expected closed status, got %s", closed.Status)
	}

	after, found, err := store.MarkRechargeOrderPaid(order.OrderNo, "sandbox")
	if err == nil || !found {
		t.Fatalf("expected closed order payment to be blocked, found=%v err=%v", found, err)
	}
	if after.Status != "closed" {
		t.Fatalf("expected blocked payment to keep closed status, got %s", after.Status)
	}

	state, err := store.stateStore.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := countWalletTransactionsByRef(state.WalletTransactions, order.OrderNo); got != 0 {
		t.Fatalf("expected no wallet transaction for blocked callback, got %d", got)
	}
	if got := countPaymentCallbacksByOrder(state.PaymentCallbacks, order.OrderNo); got != 0 {
		t.Fatalf("expected no payment callback for blocked callback, got %d", got)
	}
}

func TestAdjustRechargeOrderBlocksInvalidTransition(t *testing.T) {
	store := NewBusinessStateStore(NewRuntimeStateStore())
	order := store.CreateRechargeOrder(2, CreateRechargeOrderRequest{ProviderID: "sandbox", Amount: 30}, BillingSettingsConfig{CreditRatio: 10})

	closed, found, err := store.AdjustRechargeOrder(order.OrderNo, "closed", "timeout", "tester", "127.0.0.1")
	if err != nil || !found {
		t.Fatalf("expected close to succeed, found=%v err=%v", found, err)
	}
	if closed.Status != "closed" {
		t.Fatalf("expected closed status, got %s", closed.Status)
	}

	after, found, err := store.AdjustRechargeOrder(order.OrderNo, "paid", "manual override", "tester", "127.0.0.1")
	if err == nil || !found {
		t.Fatalf("expected invalid closed -> paid transition to be blocked, found=%v err=%v", found, err)
	}
	if after.Status != "closed" {
		t.Fatalf("expected invalid transition to keep closed status, got %s", after.Status)
	}
}

func TestAdjustRechargeOrderRefundsPaidOrderAfterException(t *testing.T) {
	store := NewBusinessStateStore(NewRuntimeStateStore())
	order := store.CreateRechargeOrder(2, CreateRechargeOrderRequest{ProviderID: "sandbox", Amount: 30}, BillingSettingsConfig{CreditRatio: 10})

	paid, found, err := store.MarkRechargeOrderPaid(order.OrderNo, "sandbox")
	if err != nil || !found || paid.Status != "paid" {
		t.Fatalf("expected payment to succeed, found=%v status=%s err=%v", found, paid.Status, err)
	}
	exception, found, err := store.AdjustRechargeOrder(order.OrderNo, "exception", "manual review", "tester", "127.0.0.1")
	if err != nil || !found || exception.Status != "exception" {
		t.Fatalf("expected paid -> exception to succeed, found=%v status=%s err=%v", found, exception.Status, err)
	}
	refunded, found, err := store.AdjustRechargeOrder(order.OrderNo, "refunded", "refund after review", "tester", "127.0.0.1")
	if err != nil || !found || refunded.Status != "refunded" {
		t.Fatalf("expected exception -> refunded to succeed, found=%v status=%s err=%v", found, refunded.Status, err)
	}

	state, err := store.stateStore.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := countWalletTransactionsByRef(state.WalletTransactions, order.OrderNo); got != 2 {
		t.Fatalf("expected recharge and refund ledger entries, got %d", got)
	}
}

func TestSandboxPaymentCallbackSignatureEvidence(t *testing.T) {
	order := RechargeOrderRecord{ID: 12, OrderNo: "LOCAL-RCH-TEST", ProviderID: "sandbox", Amount: 30}
	provider := PaymentProviderConfig{ID: "sandbox", Name: "Sandbox", APIKey: "sandbox-secret"}

	payload, metadata, verified, autoSigned := buildSandboxPaymentCallbackEvidence(order, provider, SandboxPaymentCallbackRequest{})
	if !verified || !autoSigned {
		t.Fatalf("expected auto signed sandbox callback to verify, verified=%v auto=%v", verified, autoSigned)
	}
	if payload.Signature == "" || metadata["signature_masked"] == payload.Signature {
		t.Fatalf("expected masked signature evidence, payload=%#v metadata=%#v", payload, metadata)
	}

	_, invalid, verified, autoSigned := buildSandboxPaymentCallbackEvidence(order, provider, SandboxPaymentCallbackRequest{
		OrderNo:    order.OrderNo,
		ProviderID: provider.ID,
		Amount:     order.Amount,
		Timestamp:  1700000000,
		Nonce:      "fixed",
		Signature:  "bad-signature",
	})
	if verified || autoSigned {
		t.Fatalf("expected explicit bad signature to fail, verified=%v auto=%v", verified, autoSigned)
	}
	if invalid["signature_verified"] != false {
		t.Fatalf("expected invalid signature evidence, got %#v", invalid)
	}
}

func countWalletTransactionsByRef(items []WalletTransactionRecord, refID string) int {
	count := 0
	for _, item := range items {
		if item.RefID == refID {
			count++
		}
	}
	return count
}

func countPaymentCallbacksByOrder(items []PaymentCallbackRecord, orderNo string) int {
	count := 0
	for _, item := range items {
		if item.OrderNo == orderNo {
			count++
		}
	}
	return count
}
