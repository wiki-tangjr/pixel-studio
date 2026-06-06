package app

import (
	"testing"
	"time"
)

func balanceOf(business *BusinessStateStore, userID int64) float64 {
	state, _ := business.stateStore.Load()
	return walletBalance(state.Wallets, userID)
}

func seedBalance(business *BusinessStateStore, userID int64, amount float64) {
	_ = business.stateStore.Update(func(state *RuntimeState) {
		state.Wallets = creditWallet(state.Wallets, userID, amount)
	})
}

// 退款抢占必须是单赢家：第一次赢、第二次（已退款）必输，杜绝并发/重复退款。
func TestClaimTaskRefundSingleWinner(t *testing.T) {
	repo, _ := newIsolatedStores(t)
	task := setProcessing(repo, "image_generate", time.Minute, 10, "charged")

	if !repo.ClaimTaskRefund(task.ID) {
		t.Fatal("first claim should win")
	}
	if repo.ClaimTaskRefund(task.ID) {
		t.Fatal("second claim must lose (already refunded)")
	}
	got, _ := repo.FindTask(task.ID)
	if bs, _ := got.Metadata["billing_status"].(string); bs != "refunded" {
		t.Fatalf("billing_status should be refunded, got %q", bs)
	}
}

// 只有持有有效扣费(charged)的任务才可被退款抢占；refunded/failed/pending/空一律拒绝。
func TestClaimTaskRefundRejectsNonCharged(t *testing.T) {
	repo, _ := newIsolatedStores(t)
	for _, bs := range []string{"refunded", "failed", "pending", ""} {
		task := setProcessing(repo, "image_generate", time.Minute, 10, bs)
		if repo.ClaimTaskRefund(task.ID) {
			t.Fatalf("claim must reject billing_status=%q", bs)
		}
	}
}

// 已成功的任务即便 billing 仍是 charged 也绝不可被退款抢占（防 panic-recover/误调用造成「出图 + 退款」免费出图）。
func TestClaimTaskRefundRejectsSucceeded(t *testing.T) {
	repo, _ := newIsolatedStores(t)
	task := repo.CreateTask(CreateTaskRequest{UserID: 2, TaskType: "image_generate"})
	task.Status = "succeeded"
	if task.Metadata == nil {
		task.Metadata = map[string]interface{}{}
	}
	task.Metadata["billing_status"] = "charged"
	task = repo.UpdateTask(task)

	if repo.ClaimTaskRefund(task.ID) {
		t.Fatal("must not refund a succeeded task even if billing_status is charged")
	}
	got, _ := repo.FindTask(task.ID)
	if bs, _ := got.Metadata["billing_status"].(string); bs != "charged" {
		t.Fatalf("succeeded task billing_status must stay charged, got %q", bs)
	}
}

// 抢占失败仅对仍在执行的任务生效，且只赢一次；已成功/已失败的任务不可被抢占。
func TestMarkTaskFailedIfRunning(t *testing.T) {
	repo, _ := newIsolatedStores(t)
	task := setProcessing(repo, "image_generate", time.Minute, 10, "charged")

	claimed, ok := repo.MarkTaskFailedIfRunning(task.ID, "超时")
	if !ok || claimed.Status != "failed" {
		t.Fatalf("should claim running task, ok=%v status=%q", ok, claimed.Status)
	}
	if _, ok := repo.MarkTaskFailedIfRunning(task.ID, "超时"); ok {
		t.Fatal("must not re-claim an already-failed task")
	}

	succeeded := repo.CreateTask(CreateTaskRequest{UserID: 2, TaskType: "image_generate"})
	succeeded.Status = "succeeded"
	succeeded = repo.UpdateTask(succeeded)
	if _, ok := repo.MarkTaskFailedIfRunning(succeeded.ID, "超时"); ok {
		t.Fatal("must not claim a succeeded task")
	}
}

// 模拟「巡检已判失败 + 在飞 goroutine 才返回成功」竞态：陈旧的成功回写必须被拒绝，
// 任务保持 failed，杜绝把记录覆盖回成功导致「退款 + 出图」。
func TestUpdateTaskIfStatusRejectsStaleSuccess(t *testing.T) {
	repo, _ := newIsolatedStores(t)
	task := setProcessing(repo, "image_generate", time.Minute, 10, "charged")

	if _, ok := repo.MarkTaskFailedIfRunning(task.ID, "超时"); !ok {
		t.Fatal("janitor claim should succeed")
	}

	staleSuccess := task
	staleSuccess.Status = "succeeded"
	staleSuccess.Metadata = cloneTaskMetadata(task.Metadata)
	staleSuccess.Metadata["billing_status"] = "charged"
	if _, ok := repo.UpdateTaskIfStatus(staleSuccess, "processing", "retrying"); ok {
		t.Fatal("stale success write must be rejected after janitor failed the task")
	}
	got, _ := repo.FindTask(task.ID)
	if got.Status != "failed" {
		t.Fatalf("task must stay failed, got %q", got.Status)
	}
}

// 巡检对同一卡死任务重复运行只退一次款。
func TestSweepNoDoubleRefund(t *testing.T) {
	repo, business := newIsolatedStores(t)
	seedBalance(business, 2, 100)
	before := balanceOf(business, 2)
	stuck := setProcessing(repo, "image_generate", 30*time.Minute, 10, "charged")

	if n := SweepStuckTasks(repo, business, 15*time.Minute); n != 1 {
		t.Fatalf("first sweep should handle 1, got %d", n)
	}
	afterFirst := balanceOf(business, 2)
	if afterFirst-before != 10 {
		t.Fatalf("refund should credit exactly 10, delta=%.2f", afterFirst-before)
	}
	if n := SweepStuckTasks(repo, business, 15*time.Minute); n != 0 {
		t.Fatalf("second sweep should handle 0, got %d", n)
	}
	if balanceOf(business, 2) != afterFirst {
		t.Fatal("second sweep must not refund again")
	}
	if got, _ := repo.FindTask(stuck.ID); got.Status != "failed" {
		t.Fatalf("stuck task should be failed, got %q", got.Status)
	}
}

// 无 RefundClaim 注入时的兜底幂等：已退款不再退、从未扣费不凭空退、charged 正常退一次。
func TestFinalizeRefundIdempotentFallback(t *testing.T) {
	_, business := newIsolatedStores(t)
	seedBalance(business, 2, 100)
	before := balanceOf(business, 2)

	refunded := TaskRecord{ID: 9001, UserID: 2, TaskType: "image_generate", Status: "failed",
		Metadata: map[string]interface{}{"cost": 10.0, "billing_status": "refunded"}}
	business.FinalizeTaskExecution(refunded, TaskCompletionOptions{UserID: 2, ForceFail: true, FailureMessage: "x", RefundOnFail: true, RecordAudit: true})
	if balanceOf(business, 2) != before {
		t.Fatal("already-refunded task must not be refunded again")
	}

	neverCharged := TaskRecord{ID: 9002, UserID: 2, TaskType: "image_generate", Status: "failed",
		Metadata: map[string]interface{}{"cost": 10.0, "billing_status": "failed"}}
	business.FinalizeTaskExecution(neverCharged, TaskCompletionOptions{UserID: 2, ForceFail: true, FailureMessage: "x", RefundOnFail: true, RecordAudit: true})
	if balanceOf(business, 2) != before {
		t.Fatal("never-charged task must not be refunded (phantom refund)")
	}

	charged := TaskRecord{ID: 9003, UserID: 2, TaskType: "image_generate", Status: "failed",
		Metadata: map[string]interface{}{"cost": 10.0, "billing_status": "charged"}}
	business.FinalizeTaskExecution(charged, TaskCompletionOptions{UserID: 2, ForceFail: true, FailureMessage: "x", RefundOnFail: true, RecordAudit: true})
	if delta := balanceOf(business, 2) - before; delta != 10 {
		t.Fatalf("charged failed task should refund 10, delta=%.2f", delta)
	}
}
