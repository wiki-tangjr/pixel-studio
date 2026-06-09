package app

import "testing"

// stubTaskRepo 是满足 TaskRepository 的最小桩，仅 ListTasks 返回固定任务，用于验证单一真相源。
type stubTaskRepo struct{ tasks []TaskRecord }

func (s stubTaskRepo) Prepare() error                                  { return nil }
func (s stubTaskRepo) CreateTask(CreateTaskRequest) TaskRecord         { return TaskRecord{} }
func (s stubTaskRepo) UpdateTask(r TaskRecord) TaskRecord              { return r }
func (s stubTaskRepo) DeleteTask(int64) bool                           { return false }
func (s stubTaskRepo) ListTasks() []TaskRecord                         { return s.tasks }
func (s stubTaskRepo) ListTasksByConversationID(int64) []TaskRecord    { return s.tasks }
func (s stubTaskRepo) ListTasksByUserID(int64) []TaskRecord            { return s.tasks }
func (s stubTaskRepo) FindTask(int64) (TaskRecord, error)              { return TaskRecord{}, nil }
func (s stubTaskRepo) ClaimTaskRefund(int64) bool                      { return false }
func (s stubTaskRepo) MarkTaskFailedIfRunning(int64, string) (TaskRecord, bool) {
	return TaskRecord{}, false
}
func (s stubTaskRepo) UpdateTaskIfStatus(r TaskRecord, _ ...string) (TaskRecord, bool) {
	return r, false
}

// TestTasksSnapshotPrefersTaskRepo 锁定 PG 单一真相源修复：
// 绑定 taskRepo 后，即使 state.Tasks 为空（PG 模式恒空），作品/统计读路径也应从仓库取到任务；
// 未绑定时回退到 state.Tasks（JSON 模式向后兼容）。
func TestTasksSnapshotPrefersTaskRepo(t *testing.T) {
	// 绑定仓库：state.Tasks 空，但仓库有 2 条 → 必须读到仓库的 2 条。
	attached := NewBusinessStateStore(newIsolatedRuntimeStore(t)).
		AttachTaskRepository(stubTaskRepo{tasks: []TaskRecord{{ID: 7}, {ID: 8}}})
	if got := attached.tasksSnapshot(); len(got) != 2 {
		t.Fatalf("绑定 taskRepo 后 tasksSnapshot 应返回仓库的 2 条任务, got %d (state.Tasks 恒空陷阱未消除)", len(got))
	}

	// 未绑定：回退 state.Tasks（此处为空）→ 0 条，且不 panic。
	unattached := NewBusinessStateStore(newIsolatedRuntimeStore(t))
	if got := unattached.tasksSnapshot(); len(got) != 0 {
		t.Fatalf("未绑定 taskRepo 应回退到空 state.Tasks, got %d", len(got))
	}
}
