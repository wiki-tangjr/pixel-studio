package app

type ConversationRepository interface {
	Prepare() error
	CreateConversation(req CreateConversationRequest) ConversationRecord
	ListConversations() []ConversationRecord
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
	FindTask(id int64) (TaskRecord, error)
}

type RuntimeStats struct {
	StorageDriver     string `json:"storage_driver"`
	StateStoreDriver  string `json:"state_store_driver"`
	ConversationCount int    `json:"conversation_count"`
	TaskCount         int    `json:"task_count"`
}
