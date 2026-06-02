package app

import "testing"

func TestUATConsistencyRequiresSignedPaymentCallbacks(t *testing.T) {
	state := RuntimeState{
		RechargeOrders: []RechargeOrderRecord{
			{OrderNo: "paid-signed", Status: "paid"},
			{OrderNo: "paid-unsigned", Status: "paid"},
		},
		WalletTransactions: []WalletTransactionRecord{
			{RefType: "order", RefID: "paid-signed"},
			{RefType: "order", RefID: "paid-unsigned"},
		},
		PaymentCallbacks: []PaymentCallbackRecord{
			{OrderNo: "paid-signed", Verified: true, Metadata: map[string]interface{}{"signature_verified": true}},
			{OrderNo: "paid-unsigned", Verified: true, Metadata: map[string]interface{}{}},
		},
	}

	checks := BuildUATConsistencyChecks(state, nil)
	check := findUATConsistencyCheck(checks, "payment_callback_signature")
	if check.Status != "warning" || check.Count != 1 {
		t.Fatalf("expected one unsigned paid order warning, got %#v", check)
	}

	state.PaymentCallbacks[1].Metadata = map[string]interface{}{"signature_verified": true}
	checks = BuildUATConsistencyChecks(state, nil)
	check = findUATConsistencyCheck(checks, "payment_callback_signature")
	if check.Status != "ready" || check.Count != 2 {
		t.Fatalf("expected signed payment callbacks to be ready, got %#v", check)
	}
}

func findUATConsistencyCheck(items []UATConsistencyCheck, key string) UATConsistencyCheck {
	for _, item := range items {
		if item.Key == key {
			return item
		}
	}
	return UATConsistencyCheck{}
}
