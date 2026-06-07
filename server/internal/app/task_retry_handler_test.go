package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func newRetryTestRouter(t *testing.T) (*gin.Engine, *TaskStore, *BusinessStateStore) {
	t.Helper()
	t.Setenv("APP_STORAGE_DRIVER", "json")
	t.Setenv("APP_RUNTIME_STATE_FILE", filepath.Join(t.TempDir(), "runtime_state.test.json"))
	t.Setenv("AUTH_LOCAL_DEV_ENABLED", "true")
	gin.SetMode(gin.TestMode)

	stateStore := NewRuntimeStateStore()
	taskRepo := NewTaskStore(stateStore)
	business := NewBusinessStateStore(stateStore)
	configStore := NewConfigStore()

	r := gin.New()
	RegisterTaskRoutes(r, configStore, taskRepo, business)
	return r, taskRepo, business
}

func setExactBalance(business *BusinessStateStore, userID int64, amount float64) {
	_ = business.stateStore.Update(func(state *RuntimeState) {
		for i := range state.Wallets {
			if state.Wallets[i].UserID == userID {
				state.Wallets[i].Balance = amount
				return
			}
		}
		state.Wallets = append(state.Wallets, WalletRecord{UserID: userID, Balance: amount, Currency: "CNY"})
	})
}

func postRetry(r *gin.Engine, id int64) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/tasks/"+strconv.FormatInt(id, 10)+"/retry", nil)
	req.Header.Set("Authorization", "Bearer dev-user-token")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func doGet(r *gin.Engine, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer dev-user-token")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// 越权防护：他人任务的读取/媒体/重试一律 404；任务列表只含本人任务。
func TestTaskEndpointsRejectNonOwner(t *testing.T) {
	r, repo, _ := newRetryTestRouter(t)
	other := repo.CreateTask(CreateTaskRequest{UserID: 999, TaskType: "image_generate", Prompt: "secret"})
	other.Status = "failed"
	if other.Metadata == nil {
		other.Metadata = map[string]interface{}{}
	}
	other.Metadata["billing_status"] = "refunded"
	other = repo.UpdateTask(other)
	otherID := strconv.FormatInt(other.ID, 10)

	if w := doGet(r, "/api/tasks/"+otherID); w.Code != http.StatusNotFound {
		t.Fatalf("GET others task should be 404, got %d", w.Code)
	}
	if w := doGet(r, "/api/tasks/"+otherID+"/media"); w.Code != http.StatusNotFound {
		t.Fatalf("GET others media should be 404, got %d", w.Code)
	}
	if w := postRetry(r, other.ID); w.Code != http.StatusNotFound {
		t.Fatalf("retry others task should be 404, got %d", w.Code)
	}

	mine := makeTask(repo, "failed", "charged", 1) // dev-user-token => UserID 2
	w := doGet(r, "/api/tasks")
	if w.Code != http.StatusOK {
		t.Fatalf("list should be 200, got %d", w.Code)
	}
	var resp struct {
		Data []TaskRecord `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	foundMine := false
	for _, tk := range resp.Data {
		if tk.UserID != 2 {
			t.Fatalf("task list leaked task of user %d", tk.UserID)
		}
		if tk.ID == mine.ID {
			foundMine = true
		}
	}
	if !foundMine {
		t.Fatal("task list should contain own task")
	}
}

func makeTask(repo *TaskStore, status, billingStatus string, cost float64) TaskRecord {
	task := repo.CreateTask(CreateTaskRequest{UserID: 2, TaskType: "image_generate", Prompt: "x", GenerateCount: 1, Resolution: "1024x1024"})
	if task.Metadata == nil {
		task.Metadata = map[string]interface{}{}
	}
	task.Status = status
	task.Metadata["billing_status"] = billingStatus
	task.Metadata["cost"] = cost
	return repo.UpdateTask(task)
}

// 已成功任务不可重试（防免费重跑 + 覆盖已交付结果）。
func TestRetryRejectsSucceeded(t *testing.T) {
	r, repo, _ := newRetryTestRouter(t)
	task := makeTask(repo, "succeeded", "charged", 1)
	w := postRetry(r, task.ID)
	if w.Code != http.StatusConflict {
		t.Fatalf("succeeded retry should be 409, got %d (%s)", w.Code, w.Body.String())
	}
}

// 执行中任务不可重试（防并发双扣双跑）。
func TestRetryRejectsProcessing(t *testing.T) {
	r, repo, _ := newRetryTestRouter(t)
	task := makeTask(repo, "processing", "charged", 1)
	if w := postRetry(r, task.ID); w.Code != http.StatusConflict {
		t.Fatalf("processing retry should be 409, got %d", w.Code)
	}
}

// 从未扣费(billing=failed)的失败任务重试必须重新计费：余额不足时返回 402，绝不免费重跑。
func TestRetryNeverChargedRebills(t *testing.T) {
	r, repo, business := newRetryTestRouter(t)
	setExactBalance(business, 2, 0)
	task := makeTask(repo, "failed", "failed", 1)

	w := postRetry(r, task.ID)
	if w.Code != http.StatusPaymentRequired {
		t.Fatalf("never-charged failed retry must re-bill and 402 on no balance, got %d (%s)", w.Code, w.Body.String())
	}
}

// 持有有效扣费(billing=charged)的失败任务重试复用原扣费：即便余额为 0 也不再扣费，直接受理。
func TestRetryChargedReusesBilling(t *testing.T) {
	r, repo, business := newRetryTestRouter(t)
	setExactBalance(business, 2, 0)
	task := makeTask(repo, "failed", "charged", 1)

	w := postRetry(r, task.ID)
	if w.Code != http.StatusAccepted {
		t.Fatalf("charged failed retry should reuse billing and be accepted (202), got %d (%s)", w.Code, w.Body.String())
	}
	var resp APIResponse
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.RequestID != "task-retry-accepted" {
		t.Fatalf("unexpected request id %q", resp.RequestID)
	}
	// 给异步收尾留出时间，避免 TempDir 清理与后台写竞争。
	time.Sleep(120 * time.Millisecond)
}
