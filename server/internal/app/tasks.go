package app

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

type TaskRecord struct {
	ID             int64                  `json:"id"`
	UserID         int64                  `json:"user_id,omitempty"`
	ConversationID int64                  `json:"conversation_id,omitempty"`
	TaskType       string                 `json:"task_type"`
	Status         string                 `json:"status"`
	Prompt         string                 `json:"prompt"`
	GenerateNum    int                    `json:"generate_count"`
	Resolution     string                 `json:"resolution"`
	BackendID      string                 `json:"backend_id,omitempty"`
	BackendName    string                 `json:"backend_name,omitempty"`
	BackendType    string                 `json:"backend_type,omitempty"`
	Endpoint       string                 `json:"endpoint,omitempty"`
	CreatedAt      time.Time              `json:"created_at"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
}

type CreateTaskRequest struct {
	UserID         int64                 `json:"user_id,omitempty"`
	ConversationID int64                 `json:"conversation_id"`
	TaskType       string                `json:"task_type"`
	SceneCode      string                `json:"scene_code,omitempty"`
	Prompt         string                `json:"prompt"`
	GenerateCount  int                   `json:"generate_count"`
	Resolution     string                `json:"resolution"`
	InputAssetURL  string                `json:"input_asset_url,omitempty"`
	OutputAssetURL string                `json:"output_asset_url,omitempty"`
	BackendID      string                `json:"backend_id,omitempty"`
	BackendName    string                `json:"backend_name,omitempty"`
	BackendType    string                `json:"backend_type,omitempty"`
	Endpoint       string                `json:"endpoint,omitempty"`
	Billing        BillingSettingsConfig `json:"-"`
}

type TaskStore struct {
	mu         sync.RWMutex
	nextID     int64
	tasks      []TaskRecord
	stateStore *RuntimeStateStore
}

func NewTaskStore(stateStore *RuntimeStateStore) *TaskStore {
	state, err := stateStore.Load()
	if err != nil {
		state = RuntimeState{
			TaskNextID: 1,
			Tasks:      make([]TaskRecord, 0, 16),
		}
	}

	return &TaskStore{
		nextID:     state.TaskNextID,
		tasks:      state.Tasks,
		stateStore: stateStore,
	}
}

func (s *TaskStore) Prepare() error {
	return nil
}

func (s *TaskStore) CreateTask(req CreateTaskRequest) TaskRecord {
	s.mu.Lock()
	defer s.mu.Unlock()

	normalizeCreateTaskRequest(&req)

	record := TaskRecord{
		ID:             s.nextID,
		UserID:         req.UserID,
		ConversationID: req.ConversationID,
		TaskType:       req.TaskType,
		Status:         "queued",
		Prompt:         req.Prompt,
		GenerateNum:    req.GenerateCount,
		Resolution:     req.Resolution,
		BackendID:      req.BackendID,
		BackendName:    req.BackendName,
		BackendType:    req.BackendType,
		Endpoint:       req.Endpoint,
		CreatedAt:      time.Now(),
		Metadata:       BuildTaskMetadata("local-dev", req),
	}

	s.nextID++
	s.tasks = append([]TaskRecord{record}, s.tasks...)
	s.persist()
	return taskWithClonedMetadata(record)
}

func (s *TaskStore) UpdateTask(record TaskRecord) TaskRecord {
	s.mu.Lock()
	defer s.mu.Unlock()

	for index, item := range s.tasks {
		if item.ID == record.ID {
			s.tasks[index] = taskWithClonedMetadata(record)
			s.persist()
			return record
		}
	}

	s.tasks = append([]TaskRecord{taskWithClonedMetadata(record)}, s.tasks...)
	s.persist()
	return record
}

// cloneTaskMetadata 复制元数据 map，避免原地修改被并发读取者（ListTasks 返回的副本共享 map 指针）看到。
func cloneTaskMetadata(m map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(m)+2)
	for k, v := range m {
		out[k] = v
	}
	return out
}

// taskWithClonedMetadata 返回 record 的浅拷贝，但 Metadata(引用类型 map) 被深拷贝成独立 map。
// 用于 TaskStore 所有出/入口：保证 s.tasks 内的 Metadata map 永不与锁外代码共享指针，
// 杜绝"一个请求原地改 Metadata、另一个请求 range 遍历同一 map"导致的 Go fatal 并发 map 读写崩溃。
func taskWithClonedMetadata(t TaskRecord) TaskRecord {
	if t.Metadata != nil {
		t.Metadata = cloneTaskMetadata(t.Metadata)
	}
	return t
}

// ClaimTaskRefund 原子地把 billing_status 从 charged 翻转为 refunded，返回是否本次赢得退款资格。
func (s *TaskStore) ClaimTaskRefund(id int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	for index := range s.tasks {
		if s.tasks[index].ID != id {
			continue
		}
		// 仅退「持有有效扣费且未成功」的任务：已成功任务即便 billing 仍是 charged 也绝不退款，
		// 否则 panic-recover / 误调用等路径会对已出图的任务退款，造成「出图 + 退款」免费出图。
		billingStatus, _ := s.tasks[index].Metadata["billing_status"].(string)
		if billingStatus != "charged" || s.tasks[index].Status == "succeeded" {
			return false
		}
		md := cloneTaskMetadata(s.tasks[index].Metadata)
		md["billing_status"] = "refunded"
		s.tasks[index].Metadata = md
		s.persist()
		return true
	}
	return false
}

// MarkTaskFailedIfRunning 原子地把仍在执行的任务置为 failed，返回最新记录与是否抢占成功。
func (s *TaskStore) MarkTaskFailedIfRunning(id int64, failureReason string) (TaskRecord, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for index := range s.tasks {
		if s.tasks[index].ID != id {
			continue
		}
		if s.tasks[index].Status != "processing" && s.tasks[index].Status != "retrying" {
			return s.tasks[index], false
		}
		md := cloneTaskMetadata(s.tasks[index].Metadata)
		md["workflow_status"] = "failed"
		if failureReason != "" {
			md["failure_reason"] = failureReason
		}
		md["finished_at"] = time.Now()
		s.tasks[index].Status = "failed"
		s.tasks[index].Metadata = md
		s.persist()
		return s.tasks[index], true
	}
	return TaskRecord{}, false
}

// UpdateTaskIfStatus 仅当当前状态命中 allowed 时才写回。
func (s *TaskStore) UpdateTaskIfStatus(record TaskRecord, allowed ...string) (TaskRecord, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for index := range s.tasks {
		if s.tasks[index].ID != record.ID {
			continue
		}
		current := s.tasks[index].Status
		matched := false
		for _, status := range allowed {
			if current == status {
				matched = true
				break
			}
		}
		if !matched {
			return taskWithClonedMetadata(s.tasks[index]), false
		}
		s.tasks[index] = taskWithClonedMetadata(record) // 与 UpdateTask 一致：存入独立 Metadata,杜绝共享 map 与并发 ListTasks 撞车 fatal
		s.persist()
		return record, true
	}
	return record, false
}

func (s *TaskStore) DeleteTask(id int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	deleted := false
	next := make([]TaskRecord, 0, len(s.tasks))
	for _, item := range s.tasks {
		if item.ID == id {
			deleted = true
			continue
		}
		next = append(next, item)
	}
	if deleted {
		s.tasks = next
		s.persist()
	}
	return deleted
}

func BuildTaskMetadata(source string, req CreateTaskRequest) map[string]interface{} {
	return map[string]interface{}{
		"source":           source,
		"scene_code":       req.SceneCode,
		"input_asset_url":  req.InputAssetURL,
		"output_asset_url": req.OutputAssetURL,
		"estimated_cost":   EstimateTaskCost(req),
		"ai_label_policy":  BuildTaskAILabelPolicy(req),
	}
}

func EstimateTaskCost(req CreateTaskRequest) map[string]interface{} {
	return EstimateTaskCostWithBilling(req, NormalizeBillingSettings(req.Billing))
}

func EstimateTaskCostWithBilling(req CreateTaskRequest, billing BillingSettingsConfig) map[string]interface{} {
	billing = NormalizeBillingSettings(billing)
	count := req.GenerateCount
	if count <= 0 {
		count = 1
	}

	unitPrice, ruleID := FindBillingUnitPrice(req, billing)
	amount := unitPrice * float64(count)

	return map[string]interface{}{
		"unit":       billing.CreditUnitName,
		"currency":   billing.Currency,
		"amount":     amount,
		"unit_price": unitPrice,
		"count":      count,
		"rule_id":    ruleID,
	}
}

func FindBillingUnitPrice(req CreateTaskRequest, billing BillingSettingsConfig) (float64, string) {
	billing = NormalizeBillingSettings(billing)

	for _, rule := range billing.PricingRules {
		if !rule.Enabled || rule.TaskType != req.TaskType {
			continue
		}
		if rule.Resolution == req.Resolution {
			return rule.UnitPrice, rule.ID
		}
	}

	for _, rule := range billing.PricingRules {
		if !rule.Enabled || rule.TaskType != req.TaskType {
			continue
		}
		if rule.Resolution == "*" {
			return rule.UnitPrice, rule.ID
		}
	}

	switch req.TaskType {
	case "image_to_image":
		return 1.3, "fallback-image-to-image"
	case "image_edit", "inpaint":
		return 1.4, "fallback-image-edit"
	case "image_upscale":
		return 2, "fallback-image-upscale"
	case "background_replace":
		return 1.6, "fallback-background-replace"
	case "video_generate":
		return 12, "fallback-video-generate"
	default:
		return 1, "fallback-image-generate"
	}
}

func NormalizeBillingSettings(billing BillingSettingsConfig) BillingSettingsConfig {
	defaults := DefaultOperationsSettingsConfig().Billing
	if billing.Currency == "" {
		billing.Currency = defaults.Currency
	}
	if billing.CreditUnitName == "" {
		billing.CreditUnitName = defaults.CreditUnitName
	}
	if billing.CreditRatio == 0 {
		billing.CreditRatio = defaults.CreditRatio
	}
	if billing.MinRechargeAmount == 0 {
		billing.MinRechargeAmount = defaults.MinRechargeAmount
	}
	if billing.FreeTrialCredits == 0 {
		billing.FreeTrialCredits = defaults.FreeTrialCredits
	}
	if len(billing.RechargePlans) == 0 {
		billing.RechargePlans = defaults.RechargePlans
	}
	if len(billing.PricingRules) == 0 {
		billing.PricingRules = defaults.PricingRules
	}
	return billing
}

func BuildTaskAILabelPolicy(req CreateTaskRequest) map[string]interface{} {
	visible := true
	downloadClean := false
	if req.TaskType == "video_generate" {
		visible = true
	}

	return map[string]interface{}{
		"visible_label_enabled":  visible,
		"metadata_label_enabled": true,
		"download_clean_allowed": downloadClean,
		"strategy_source":        "guest_or_free_default",
	}
}

func normalizeCreateTaskRequest(req *CreateTaskRequest) {
	if req.TaskType == "" {
		req.TaskType = "image_generate"
	}
	if req.GenerateCount <= 0 {
		req.GenerateCount = 1
	}
	if req.Resolution == "" {
		req.Resolution = "1024x1024"
	}
	if req.Prompt == "" {
		req.Prompt = "生成一张高质量商业可用的行业场景图片。"
	}
}

func applyGenerationPolicy(req *CreateTaskRequest, settings GenerationSettingsConfig) error {
	defaults := DefaultOperationsSettingsConfig().Generation
	if settings.DefaultModel == "" {
		settings.DefaultModel = defaults.DefaultModel
	}
	if settings.DefaultProvider == "" {
		settings.DefaultProvider = defaults.DefaultProvider
	}
	if settings.DefaultResolution == "" {
		settings.DefaultResolution = defaults.DefaultResolution
	}
	if settings.MaxGenerateCount <= 0 {
		settings.MaxGenerateCount = defaults.MaxGenerateCount
	}
	if len(settings.AllowedResolutions) == 0 {
		settings.AllowedResolutions = defaults.AllowedResolutions
	}
	normalizeCreateTaskRequest(req)
	if req.GenerateCount > settings.MaxGenerateCount {
		return fmt.Errorf("单次最多生成 %d 张", settings.MaxGenerateCount)
	}
	if req.Resolution == "" {
		req.Resolution = settings.DefaultResolution
	}
	if !containsString(settings.AllowedResolutions, req.Resolution) {
		return fmt.Errorf("当前分辨率不可用")
	}
	if req.BackendID == "" {
		req.BackendID = settings.DefaultProvider
	}
	if req.BackendName == "" {
		req.BackendName = settings.DefaultModel
	}
	return nil
}

func containsString(items []string, expected string) bool {
	for _, item := range items {
		if item == expected {
			return true
		}
	}
	return false
}

func containsSensitiveWord(text string, words []string) bool {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == "" || len(words) == 0 {
		return false
	}
	for _, word := range words {
		word = strings.ToLower(strings.TrimSpace(word))
		if word != "" && strings.Contains(text, word) {
			return true
		}
	}
	return false
}

func (s *TaskStore) ListTasks() []TaskRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]TaskRecord, len(s.tasks))
	for i, task := range s.tasks {
		result[i] = taskWithClonedMetadata(task)
	}
	return result
}

func (s *TaskStore) ListTasksByConversationID(conversationID int64) []TaskRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]TaskRecord, 0)
	for _, task := range s.tasks {
		if task.ConversationID == conversationID {
			result = append(result, taskWithClonedMetadata(task))
		}
	}
	return result
}

func (s *TaskStore) ListTasksByUserID(userID int64) []TaskRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]TaskRecord, 0)
	for _, task := range s.tasks {
		if task.UserID == userID {
			result = append(result, taskWithClonedMetadata(task))
		}
	}
	return result
}

func (s *TaskStore) FindTask(id int64) (TaskRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, task := range s.tasks {
		if task.ID == id {
			return taskWithClonedMetadata(task), nil
		}
	}

	return TaskRecord{}, errors.New("task not found")
}

func (s *TaskStore) persist() {
	if s.stateStore == nil {
		return
	}

	_ = s.stateStore.Update(func(state *RuntimeState) {
		state.TaskNextID = s.nextID
		state.Tasks = s.tasks
	})
}
