package app

import "testing"

func TestPersistenceHealthIncludesSignedPaymentCallbackEvidence(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("APP_STORAGE_DRIVER", "json")

	state := RuntimeState{
		PaymentCallbacks: []PaymentCallbackRecord{
			{OrderNo: "signed", Verified: true, Metadata: map[string]interface{}{"signature_verified": true}},
			{OrderNo: "unsigned", Verified: true, Metadata: map[string]interface{}{}},
			{OrderNo: "failed", Verified: false, Metadata: map[string]interface{}{"signature_verified": true}},
		},
	}

	health := BuildPersistenceHealth(ConfigLifecycleStatus{Storage: "local-file"}, state, nil, nil)
	item := findPersistenceHealthItemForTest(health.Items, "payment_callback_signature")
	if item.Key == "" {
		t.Fatal("expected payment callback signature health item")
	}
	if item.Status != "ready" || item.Count != 1 {
		t.Fatalf("expected one signed callback evidence item, got %#v", item)
	}
	if !containsStringForTest(item.TableNames, "app_payment_callbacks") {
		t.Fatalf("expected payment callback table name, got %#v", item.TableNames)
	}
}

func TestPersistenceHealthWarnsWhenPaymentCallbackEvidenceMissing(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("APP_STORAGE_DRIVER", "json")

	health := BuildPersistenceHealth(ConfigLifecycleStatus{Storage: "local-file"}, RuntimeState{}, nil, nil)
	item := findPersistenceHealthItemForTest(health.Items, "payment_callback_signature")
	if item.Status != "warning" || item.Count != 0 || !item.Required {
		t.Fatalf("expected missing signature evidence warning, got %#v", item)
	}
}

func TestPersistenceHealthIncludesStateMachineGuards(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("APP_STORAGE_DRIVER", "json")

	health := BuildPersistenceHealth(ConfigLifecycleStatus{Storage: "local-file"}, RuntimeState{}, nil, nil)
	item := findPersistenceHealthItemForTest(health.Items, "state_machine_guards")
	if item.Key == "" {
		t.Fatal("expected state machine guard health item")
	}
	if item.Count < 10 || !item.Required {
		t.Fatalf("expected state guard constraints to be counted from migration file, got %#v", item)
	}
	if !containsStringForTest(item.TableNames, "app_recharge_orders") || !containsStringForTest(item.TableNames, "app_tasks") {
		t.Fatalf("expected state guard table names, got %#v", item.TableNames)
	}
}

func findPersistenceHealthItemForTest(items []PersistenceHealthItem, key string) PersistenceHealthItem {
	for _, item := range items {
		if item.Key == key {
			return item
		}
	}
	return PersistenceHealthItem{}
}

func containsStringForTest(items []string, needle string) bool {
	for _, item := range items {
		if item == needle {
			return true
		}
	}
	return false
}
