package app

import (
	"sync"
	"time"
)

type ConversationRecord struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Title     string    `json:"title"`
	SceneCode string    `json:"scene_code"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type ConversationMessageRecord struct {
	ID             int64     `json:"id"`
	ConversationID int64     `json:"conversation_id"`
	Role           string    `json:"role"`
	Content        string    `json:"content"`
	CreatedAt      time.Time `json:"created_at"`
}

type CreateConversationRequest struct {
	// UserID 由服务端从登录态注入，client 无法伪造（json:"-"）。
	UserID    int64  `json:"-"`
	Title     string `json:"title"`
	SceneCode string `json:"scene_code"`
}

type AddConversationMessageRequest struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ConversationStore struct {
	mu            sync.RWMutex
	nextID        int64
	nextMessageID int64
	conversations []ConversationRecord
	messages      []ConversationMessageRecord
	stateStore    *RuntimeStateStore
}

func NewConversationStore(stateStore *RuntimeStateStore) *ConversationStore {
	state, err := stateStore.Load()
	if err != nil {
		state = RuntimeState{
			ConversationNextID: 1,
			MessageNextID:      1,
			Conversations:      make([]ConversationRecord, 0, 16),
			Messages:           make([]ConversationMessageRecord, 0, 32),
		}
	}

	return &ConversationStore{
		nextID:        state.ConversationNextID,
		nextMessageID: state.MessageNextID,
		conversations: state.Conversations,
		messages:      state.Messages,
		stateStore:    stateStore,
	}
}

func (s *ConversationStore) Prepare() error {
	return nil
}

func (s *ConversationStore) CreateConversation(req CreateConversationRequest) ConversationRecord {
	s.mu.Lock()
	defer s.mu.Unlock()

	if req.Title == "" {
		req.Title = "未命名创作会话"
	}
	if req.SceneCode == "" {
		req.SceneCode = "general"
	}

	record := ConversationRecord{
		ID:        s.nextID,
		UserID:    req.UserID,
		Title:     req.Title,
		SceneCode: req.SceneCode,
		Status:    "active",
		CreatedAt: time.Now(),
	}

	s.nextID++
	s.conversations = append([]ConversationRecord{record}, s.conversations...)
	s.persist()
	return record
}

func (s *ConversationStore) ListConversations() []ConversationRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]ConversationRecord, len(s.conversations))
	copy(result, s.conversations)
	return result
}

// ListConversationsByUserID 仅返回归属指定用户的会话，防止越权读取他人会话列表。
func (s *ConversationStore) ListConversationsByUserID(userID int64) []ConversationRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]ConversationRecord, 0)
	if userID <= 0 {
		return result
	}
	for _, item := range s.conversations {
		if item.UserID == userID {
			result = append(result, item)
		}
	}
	return result
}

func (s *ConversationStore) FindConversation(id int64) (ConversationRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, item := range s.conversations {
		if item.ID == id {
			return item, true
		}
	}

	return ConversationRecord{}, false
}

func (s *ConversationStore) AddMessage(conversationID int64, req AddConversationMessageRequest) ConversationMessageRecord {
	s.mu.Lock()
	defer s.mu.Unlock()

	record := ConversationMessageRecord{
		ID:             s.nextMessageID,
		ConversationID: conversationID,
		Role:           req.Role,
		Content:        req.Content,
		CreatedAt:      time.Now(),
	}

	s.nextMessageID++
	s.messages = append(s.messages, record)
	s.persist()
	return record
}

func (s *ConversationStore) ListMessages(conversationID int64) []ConversationMessageRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]ConversationMessageRecord, 0)
	for _, item := range s.messages {
		if item.ConversationID == conversationID {
			result = append(result, item)
		}
	}
	return result
}

func (s *ConversationStore) persist() {
	if s.stateStore == nil {
		return
	}

	_ = s.stateStore.Update(func(state *RuntimeState) {
		state.ConversationNextID = s.nextID
		state.MessageNextID = s.nextMessageID
		state.Conversations = s.conversations
		state.Messages = s.messages
	})
}
