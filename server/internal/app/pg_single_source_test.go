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

// TestListCustomerWorksScopesAndGatesPrompts 锁定代理客户作品修复：
// 只返回代理名下客户(非代理本人)的作品；AllowAgentViewCustomerPrompts=false 时清空提示词。
func TestListCustomerWorksScopesAndGatesPrompts(t *testing.T) {
	store := NewBusinessStateStore(newIsolatedRuntimeStore(t))
	// 代理档案 ID=10 名下客户 user=200；user=999 非其客户。
	if err := store.stateStore.Update(func(s *RuntimeState) {
		s.AgentCustomers = []AgentCustomerRecord{{ID: 1, AgentID: 10, UserID: 200, Nickname: "客户A"}}
	}); err != nil {
		t.Fatalf("seed AgentCustomers failed: %v", err)
	}
	mkTask := func(id, uid int64) TaskRecord {
		return TaskRecord{
			ID: id, UserID: uid, Status: "succeeded", TaskType: "image_generate", Prompt: "机密提示词",
			Metadata: map[string]interface{}{"output_asset_url": "http://img/x.png"},
		}
	}
	store.AttachTaskRepository(stubTaskRepo{tasks: []TaskRecord{mkTask(1, 200), mkTask(2, 999)}})

	// 关闭提示词可见：只返回客户200 的 1 个作品（排除非客户999），且提示词被清空。
	works := store.ListCustomerWorks(10, false)
	if len(works) != 1 {
		t.Fatalf("应只返回客户(200)的 1 个作品、排除非客户(999), got %d", len(works))
	}
	if works[0].Prompt != "" {
		t.Fatalf("AllowAgentViewCustomerPrompts=false 时应清空客户提示词, got %q", works[0].Prompt)
	}
	// 开启提示词可见：保留提示词。
	works2 := store.ListCustomerWorks(10, true)
	if len(works2) != 1 || works2[0].Prompt != "机密提示词" {
		t.Fatalf("开启后应保留提示词, got %+v", works2)
	}
}
