package app

import (
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

func newIsolatedRuntimeStore(t *testing.T) *RuntimeStateStore {
	t.Helper()
	t.Setenv("APP_STORAGE_DRIVER", "json")
	t.Setenv("APP_RUNTIME_STATE_FILE", filepath.Join(t.TempDir(), "runtime_state.test.json"))
	return NewRuntimeStateStore()
}

// 会话必须按用户隔离：A 看不到 B 的会话；非本人 / 游客 / 历史无归属一律判定为无权访问。
func TestConversationOwnershipIsolation(t *testing.T) {
	store := NewConversationStore(newIsolatedRuntimeStore(t))
	a := store.CreateConversation(CreateConversationRequest{UserID: 1, Title: "A"})
	b := store.CreateConversation(CreateConversationRequest{UserID: 2, Title: "B"})

	if !conversationOwnedBy(a, 1) {
		t.Fatal("owner must pass ownership check")
	}
	if conversationOwnedBy(a, 2) {
		t.Fatal("non-owner must fail ownership check (IDOR)")
	}
	if conversationOwnedBy(a, 0) {
		t.Fatal("guest (userID<=0) must not own any conversation")
	}
	if conversationOwnedBy(ConversationRecord{ID: 9, UserID: 0}, 1) {
		t.Fatal("orphan conversation (UserID=0) must be inaccessible to everyone")
	}

	listA := store.ListConversationsByUserID(1)
	if len(listA) != 1 || listA[0].ID != a.ID {
		t.Fatalf("user1 should see only own conversation, got %d", len(listA))
	}
	listB := store.ListConversationsByUserID(2)
	if len(listB) != 1 || listB[0].ID != b.ID {
		t.Fatalf("user2 should see only own conversation, got %d", len(listB))
	}
	if len(store.ListConversationsByUserID(0)) != 0 {
		t.Fatal("guest must see zero conversations")
	}
}

// 任务脱敏：面向普通用户的响应必须抹掉上游网关地址/后端类型/后端ID，metadata 仅白名单放行（防泄露国外模型上游与内部细节）。
func TestSanitizeTaskForUserHidesUpstream(t *testing.T) {
	task := TaskRecord{
		ID:          7,
		TaskType:    "image_generate",
		Status:      "succeeded",
		BackendID:   "sub2api-node-1",
		BackendName: "像素工坊 Pro", // 品牌名，应保留
		BackendType: "sub2api",
		Endpoint:    "https://secret-upstream.example.com/v1",
		Metadata: map[string]interface{}{
			"result_assets":  []map[string]interface{}{{"url": "/generated/x.png"}},
			"cost":           1.0,
			"model_mode":     "production",          // 内部，必须剔除
			"execution_mode": "real",                // 内部，必须剔除
			"storage_mode":   "local",               // 内部，必须剔除
			"endpoint":       "https://leak.example", // 任何上游线索，必须剔除
		},
	}

	got := sanitizeTaskForUser(task)

	if got.Endpoint != "" || got.BackendType != "" || got.BackendID != "" {
		t.Fatalf("upstream fields must be cleared, got endpoint=%q type=%q id=%q", got.Endpoint, got.BackendType, got.BackendID)
	}
	if got.BackendName != "" {
		t.Fatalf("BackendName must be cleared (no model name leak), got %q", got.BackendName)
	}
	for _, leak := range []string{"model_mode", "execution_mode", "storage_mode", "endpoint"} {
		if _, exists := got.Metadata[leak]; exists {
			t.Fatalf("internal metadata key %q must be stripped", leak)
		}
	}
	if _, ok := got.Metadata["result_assets"]; !ok {
		t.Fatal("whitelisted result_assets must be kept")
	}
	if _, ok := got.Metadata["cost"]; !ok {
		t.Fatal("whitelisted cost must be kept")
	}

	// 原任务不可被原地篡改（脱敏返回的是副本）。
	if task.Endpoint == "" || task.Metadata["model_mode"] != "production" {
		t.Fatal("sanitize must not mutate the original task")
	}
}

// 充值回调入账抢占：同一订单只能赢一次（防重放/重复回调双入账）；释放后可再抢；空订单号 fail-closed 报错。
func TestClaimRechargeCallbackSingleWinner(t *testing.T) {
	store := newIsolatedRuntimeStore(t)

	won, err := store.ClaimRechargeCallback("ORDER-1")
	if err != nil || !won {
		t.Fatalf("first claim should win, won=%v err=%v", won, err)
	}
	won2, err := store.ClaimRechargeCallback("ORDER-1")
	if err != nil || won2 {
		t.Fatalf("second claim must lose (duplicate/replay), won=%v err=%v", won2, err)
	}
	if won3, _ := store.ClaimRechargeCallback("ORDER-2"); !won3 {
		t.Fatal("a different order must be independently claimable")
	}

	// 释放后可再抢（用于「抢占成功但入账失败」的重试路径）。
	store.ReleaseRechargeCallback("ORDER-1")
	if wonAfter, _ := store.ClaimRechargeCallback("ORDER-1"); !wonAfter {
		t.Fatal("after release the order must be claimable again")
	}

	if _, err := store.ClaimRechargeCallback("   "); err == nil {
		t.Fatal("empty order_no must return error (fail-closed)")
	}
}

// 真实回调入账：审计记录必须标记为 real（非 sandbox）、操作日志 IP/Actor 不得硬编码为 127.0.0.1/payment-sandbox；
// 同一订单两次回调（重放）只入账一次。覆盖审计完整性修复(#3) + claim/幂等组合。
func TestRealRechargeCallbackAuditAndCreditOnce(t *testing.T) {
	store := newIsolatedRuntimeStore(t)
	business := NewBusinessStateStore(store)

	billing := NormalizeBillingSettings(BillingSettingsConfig{})
	order := business.CreateRechargeOrder(7, CreateRechargeOrderRequest{ProviderID: "yipay", Amount: billing.MinRechargeAmount}, billing)

	creditOnce := func() {
		claimed, err := store.ClaimRechargeCallback(order.OrderNo)
		if err != nil || !claimed {
			return
		}
		meta := map[string]interface{}{"callback_mode": "real", "remote_ip": "203.0.113.9", "signature_verified": true}
		if _, found, txErr := business.MarkRechargeOrderPaidWithCallback(order.OrderNo, "yipay", meta); !found || txErr != nil {
			store.ReleaseRechargeCallback(order.OrderNo)
		}
	}

	creditOnce() // 首次回调
	creditOnce() // 重放/渠道重推

	state, _ := store.Load()
	if bal := walletBalance(state.Wallets, 7); bal != order.Credits {
		t.Fatalf("wallet must be credited exactly once: got %v want %v", bal, order.Credits)
	}
	if len(state.PaymentCallbacks) != 1 {
		t.Fatalf("exactly one payment callback record expected, got %d", len(state.PaymentCallbacks))
	}
	if cb := state.PaymentCallbacks[0]; cb.Mode != "real" {
		t.Fatalf("real callback must be labeled mode=real (审计完整性), got %q", cb.Mode)
	}
	foundLog := false
	for _, lg := range state.OperationLogs {
		if lg.Module == "支付回调" {
			if lg.IP == "127.0.0.1" || lg.Actor == "payment-sandbox" {
				t.Fatalf("real callback op-log must not be hardcoded sandbox: actor=%q ip=%q", lg.Actor, lg.IP)
			}
			foundLog = true
		}
	}
	if !foundLog {
		t.Fatal("expected a 支付回调 operation log for the real callback")
	}
}

// 并发抢占同一订单：必须恰好一个赢家，杜绝并发回调双入账。
func TestClaimRechargeCallbackConcurrentExactlyOneWinner(t *testing.T) {
	store := newIsolatedRuntimeStore(t)
	const n = 64
	var wins int64
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			if won, err := store.ClaimRechargeCallback("RACE-1"); err == nil && won {
				atomic.AddInt64(&wins, 1)
			}
		}()
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("exactly one concurrent claim must win, got %d", wins)
	}
}
