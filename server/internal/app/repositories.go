package app

type ConversationRepository interface {
	Prepare() error
	CreateConversation(req CreateConversationRequest) ConversationRecord
	ListConversations() []ConversationRecord
	// ListConversationsByUserID 仅返回归属指定用户的会话，用于防止跨租户越权读取会话列表。
	ListConversationsByUserID(userID int64) []ConversationRecord
	FindConversation(id int64) (ConversationRecord, bool)
	AddMessage(conversationID int64, req AddConversationMessageRequest) ConversationMessageRecord
	ListMessages(conversationID int64) []ConversationMessageRecord
}

type TaskRepository interface {
	Prepare() error
	CreateTask(req CreateTaskRequest) TaskRecord
	UpdateTask(record TaskRecord) TaskRecord
	DeleteTask(id int64) bool
	ListTasks() []TaskRecord
	ListTasksByConversationID(conversationID int64) []TaskRecord
	ListTasksByUserID(userID int64) []TaskRecord
	FindTask(id int64) (TaskRecord, error)
	// ClaimTaskRefund 原子地把任务计费状态从 charged 翻转为 refunded；返回 true 表示本次赢得退款资格。
	// 调用方据此入账钱包，确保并发/重复触发下退款只发生一次（Postgres 走带 WHERE 的单条 UPDATE，跨进程原子）。
	ClaimTaskRefund(id int64) bool
	// MarkTaskFailedIfRunning 原子地把仍处于 processing/retrying 的任务置为 failed；
	// 返回 (最新记录, 是否本次抢占成功)。巡检用它抢占任务，避免与「已并发完成」的任务竞争退款/覆盖结果。
	MarkTaskFailedIfRunning(id int64, failureReason string) (TaskRecord, bool)
	// UpdateTaskIfStatus 仅当任务当前状态在 allowed 内时才写回；返回 (记录, 是否写入)。
	// 异步执行回写用它，避免把已被巡检判失败/退款的任务覆盖回成功（造成「退款 + 出图」免费出图）。
	UpdateTaskIfStatus(record TaskRecord, allowed ...string) (TaskRecord, bool)
}

type RuntimeStats struct {
	StorageDriver     string `json:"storage_driver"`
	StateStoreDriver  string `json:"state_store_driver"`
	ConversationCount int    `json:"conversation_count"`
	TaskCount         int    `json:"task_count"`
}
