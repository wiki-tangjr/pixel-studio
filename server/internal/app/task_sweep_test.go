package app

import (
	"path/filepath"
	"testing"
	"time"
)

// 用临时状态文件隔离，避免触碰开发态运行数据。
func newIsolatedStores(t *testing.T) (*TaskStore, *BusinessStateStore) {
	t.Helper()
	t.Setenv("APP_STORAGE_DRIVER", "json")
	t.Setenv("APP_RUNTIME_STATE_FILE", filepath.Join(t.TempDir(), "runtime_state.test.json"))
	stateStore := NewRuntimeStateStore()
	return NewTaskStore(stateStore), NewBusinessStateStore(stateStore)
}

func setProcessing(repo *TaskStore, taskType string, startedAgo time.Duration, cost float64, billingStatus string) TaskRecord {
	task := repo.CreateTask(CreateTaskRequest{UserID: 2, TaskType: taskType, Prompt: "x", GenerateCount: 1, Resolution: "1024x1024"})
	if task.Metadata == nil {
		task.Metadata = map[string]interface{}{}
	}
	task.Status = "processing"
	task.Metadata["workflow_status"] = "processing"
	task.Metadata["processing_started_at"] = time.Now().Add(-startedAgo)
	task.Metadata["cost"] = cost
	task.Metadata["billing_status"] = billingStatus
	return repo.UpdateTask(task)
}

func TestSweepStuckTasks(t *testing.T) {
	repo, business := newIsolatedStores(t)

	stuck := setProcessing(repo, "image_generate", 30*time.Minute, 10, "charged")
	recent := setProcessing(repo, "image_generate", 1*time.Minute, 10, "charged")
	alreadyRefunded := setProcessing(repo, "text_generate", 30*time.Minute, 5, "refunded")

	succeeded := repo.CreateTask(CreateTaskRequest{UserID: 2, TaskType: "image_generate", Prompt: "y"})
	succeeded.Status = "succeeded"
	succeeded = repo.UpdateTask(succeeded)

	n := SweepStuckTasks(repo, business, 15*time.Minute)
	if n != 1 {
		t.Fatalf("expected 1 swept task, got %d", n)
	}

	got, _ := repo.FindTask(stuck.ID)
	if got.Status != "failed" {
		t.Errorf("stuck task should be failed, got %q", got.Status)
	}
	if reason, _ := got.Metadata["failure_reason"].(string); reason == "" {
		t.Error("swept task should have a failure_reason")
	}
	if bs, _ := got.Metadata["billing_status"].(string); bs != "refunded" {
		t.Errorf("swept task should be refunded, billing_status=%q", bs)
	}

	if r, _ := repo.FindTask(recent.ID); r.Status != "processing" {
		t.Errorf("recent task must remain processing, got %q", r.Status)
	}
	if ar, _ := repo.FindTask(alreadyRefunded.ID); ar.Status != "processing" {
		t.Errorf("already-refunded stuck task must be skipped (still processing), got %q", ar.Status)
	}
	if s, _ := repo.FindTask(succeeded.ID); s.Status != "succeeded" {
		t.Errorf("succeeded task must be untouched, got %q", s.Status)
	}
}
