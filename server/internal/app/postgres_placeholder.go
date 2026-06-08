package app

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/lib/pq"
)

type PostgresConversationRepository struct {
	db *sql.DB
}

func NewPostgresConversationRepository(db *sql.DB) *PostgresConversationRepository {
	log.Println("postgres conversation repository initialized")
	return &PostgresConversationRepository{db: db}
}

func (r *PostgresConversationRepository) Prepare() error {
	_, err := r.db.Exec(`
		CREATE TABLE IF NOT EXISTS app_conversations (
			id BIGSERIAL PRIMARY KEY,
			user_id BIGINT NOT NULL DEFAULT 0,
			title TEXT NOT NULL,
			scene_code TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'active',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	if err != nil {
		return err
	}

	// 既有库迁移：补充 user_id 列（旧会话归属未知，置 0 → 任何用户都无法读取，安全默认）。
	if _, err = r.db.Exec(`ALTER TABLE app_conversations ADD COLUMN IF NOT EXISTS user_id BIGINT NOT NULL DEFAULT 0`); err != nil {
		return err
	}
	if _, err = r.db.Exec(`CREATE INDEX IF NOT EXISTS idx_app_conversations_user_id ON app_conversations (user_id)`); err != nil {
		return err
	}

	_, err = r.db.Exec(`
		CREATE TABLE IF NOT EXISTS app_conversation_messages (
			id BIGSERIAL PRIMARY KEY,
			conversation_id BIGINT NOT NULL,
			role TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	return err
}

func (r *PostgresConversationRepository) CreateConversation(req CreateConversationRequest) ConversationRecord {
	if req.Title == "" {
		req.Title = "未命名创作会话"
	}
	if req.SceneCode == "" {
		req.SceneCode = "general"
	}

	row := r.db.QueryRow(`
		INSERT INTO app_conversations (user_id, title, scene_code, status, created_at)
		VALUES ($1, $2, $3, 'active', NOW())
		RETURNING id, user_id, title, scene_code, status, created_at
	`, req.UserID, req.Title, req.SceneCode)

	var item ConversationRecord
	if err := row.Scan(&item.ID, &item.UserID, &item.Title, &item.SceneCode, &item.Status, &item.CreatedAt); err != nil {
		panic(err)
	}
	return item
}

func (r *PostgresConversationRepository) ListConversations() []ConversationRecord {
	rows, err := r.db.Query(`
		SELECT id, user_id, title, scene_code, status, created_at
		FROM app_conversations
		ORDER BY id DESC
	`)
	if err != nil {
		return []ConversationRecord{}
	}
	defer rows.Close()

	result := make([]ConversationRecord, 0)
	for rows.Next() {
		var item ConversationRecord
		if err := rows.Scan(&item.ID, &item.UserID, &item.Title, &item.SceneCode, &item.Status, &item.CreatedAt); err != nil {
			continue
		}
		result = append(result, item)
	}

	return result
}

func (r *PostgresConversationRepository) ListConversationsByUserID(userID int64) []ConversationRecord {
	if userID <= 0 {
		return []ConversationRecord{}
	}
	rows, err := r.db.Query(`
		SELECT id, user_id, title, scene_code, status, created_at
		FROM app_conversations
		WHERE user_id = $1
		ORDER BY id DESC
	`, userID)
	if err != nil {
		return []ConversationRecord{}
	}
	defer rows.Close()

	result := make([]ConversationRecord, 0)
	for rows.Next() {
		var item ConversationRecord
		if err := rows.Scan(&item.ID, &item.UserID, &item.Title, &item.SceneCode, &item.Status, &item.CreatedAt); err != nil {
			continue
		}
		result = append(result, item)
	}

	return result
}

func (r *PostgresConversationRepository) FindConversation(id int64) (ConversationRecord, bool) {
	row := r.db.QueryRow(`
		SELECT id, user_id, title, scene_code, status, created_at
		FROM app_conversations
		WHERE id = $1
	`, id)

	var item ConversationRecord
	if err := row.Scan(&item.ID, &item.UserID, &item.Title, &item.SceneCode, &item.Status, &item.CreatedAt); err != nil {
		return ConversationRecord{}, false
	}
	return item, true
}

func (r *PostgresConversationRepository) AddMessage(conversationID int64, req AddConversationMessageRequest) ConversationMessageRecord {
	row := r.db.QueryRow(`
		INSERT INTO app_conversation_messages (conversation_id, role, content, created_at)
		VALUES ($1, $2, $3, NOW())
		RETURNING id, conversation_id, role, content, created_at
	`, conversationID, req.Role, req.Content)

	var item ConversationMessageRecord
	if err := row.Scan(&item.ID, &item.ConversationID, &item.Role, &item.Content, &item.CreatedAt); err != nil {
		panic(err)
	}
	return item
}

func (r *PostgresConversationRepository) ListMessages(conversationID int64) []ConversationMessageRecord {
	rows, err := r.db.Query(`
		SELECT id, conversation_id, role, content, created_at
		FROM app_conversation_messages
		WHERE conversation_id = $1
		ORDER BY id ASC
	`, conversationID)
	if err != nil {
		return []ConversationMessageRecord{}
	}
	defer rows.Close()

	result := make([]ConversationMessageRecord, 0)
	for rows.Next() {
		var item ConversationMessageRecord
		if err := rows.Scan(&item.ID, &item.ConversationID, &item.Role, &item.Content, &item.CreatedAt); err != nil {
			continue
		}
		result = append(result, item)
	}

	return result
}

type PostgresTaskRepository struct {
	db *sql.DB
}

func NewPostgresTaskRepository(db *sql.DB) *PostgresTaskRepository {
	log.Println("postgres task repository initialized")
	return &PostgresTaskRepository{db: db}
}

func (r *PostgresTaskRepository) Prepare() error {
	_, err := r.db.Exec(`
		CREATE TABLE IF NOT EXISTS app_tasks (
			id BIGSERIAL PRIMARY KEY,
			user_id BIGINT NOT NULL DEFAULT 0,
			conversation_id BIGINT NOT NULL DEFAULT 0,
			task_type TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'queued',
			prompt TEXT NOT NULL,
			generate_count INTEGER NOT NULL DEFAULT 1,
			resolution TEXT NOT NULL DEFAULT '1024x1024',
			backend_id TEXT,
			backend_name TEXT,
			backend_type TEXT,
			endpoint TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(`
		ALTER TABLE app_tasks ADD COLUMN IF NOT EXISTS user_id BIGINT NOT NULL DEFAULT 0;
		ALTER TABLE app_tasks ADD COLUMN IF NOT EXISTS metadata JSONB NOT NULL DEFAULT '{}'::jsonb;
	`)
	return err
}

func (r *PostgresTaskRepository) CreateTask(req CreateTaskRequest) TaskRecord {
	normalizeCreateTaskRequest(&req)

	row := r.db.QueryRow(`
		INSERT INTO app_tasks (
			user_id, conversation_id, task_type, status, prompt, generate_count, resolution,
			backend_id, backend_name, backend_type, endpoint, metadata, created_at
		)
		VALUES ($1, $2, $3, 'queued', $4, $5, $6, $7, $8, $9, $10, $11::jsonb, NOW())
		RETURNING id, user_id, conversation_id, task_type, status, prompt, generate_count, resolution,
		          backend_id, backend_name, backend_type, endpoint, metadata, created_at
	`,
		req.UserID,
		req.ConversationID,
		req.TaskType,
		req.Prompt,
		req.GenerateCount,
		req.Resolution,
		req.BackendID,
		req.BackendName,
		req.BackendType,
		req.Endpoint,
		mustJSON(BuildTaskMetadata("postgres", req)),
	)

	var item TaskRecord
	var metadataBytes []byte
	if err := row.Scan(
		&item.ID,
		&item.UserID,
		&item.ConversationID,
		&item.TaskType,
		&item.Status,
		&item.Prompt,
		&item.GenerateNum,
		&item.Resolution,
		&item.BackendID,
		&item.BackendName,
		&item.BackendType,
		&item.Endpoint,
		&metadataBytes,
		&item.CreatedAt,
	); err != nil {
		panic(err)
	}
	_ = json.Unmarshal(metadataBytes, &item.Metadata)
	return item
}

func (r *PostgresTaskRepository) UpdateTask(record TaskRecord) TaskRecord {
	_, _ = r.db.Exec(`
		UPDATE app_tasks
		SET status = $1, prompt = $2, generate_count = $3, resolution = $4,
		    backend_id = $5, backend_name = $6, backend_type = $7, endpoint = $8, metadata = $9::jsonb
		WHERE id = $10
	`,
		record.Status,
		record.Prompt,
		record.GenerateNum,
		record.Resolution,
		record.BackendID,
		record.BackendName,
		record.BackendType,
		record.Endpoint,
		mustJSON(record.Metadata),
		record.ID,
	)
	return record
}

// ClaimTaskRefund 用带条件的单条 UPDATE 实现跨进程原子退款抢占：
// 仅当 billing_status 当前为 charged 时翻转为 refunded，受影响行数为 1 即赢得退款资格。
func (r *PostgresTaskRepository) ClaimTaskRefund(id int64) bool {
	res, err := r.db.Exec(`
		UPDATE app_tasks
		SET metadata = jsonb_set(COALESCE(metadata, '{}'::jsonb), '{billing_status}', '"refunded"')
		WHERE id = $1 AND metadata->>'billing_status' = 'charged' AND status <> 'succeeded'
	`, id)
	if err != nil {
		// 不能静默：数据库瞬时错误会被调用方当成「已退款/抢占失败」从而跳过退款，必须记录以便人工核对。
		log.Printf("[ClaimTaskRefund] task #%d 退款抢占数据库错误（已跳过退款，请人工核对）: %v", id, err)
		return false
	}
	affected, err := res.RowsAffected()
	if err != nil {
		log.Printf("[ClaimTaskRefund] task #%d 读取受影响行数失败（已跳过退款，请人工核对）: %v", id, err)
		return false
	}
	return affected == 1
}

// MarkTaskFailedIfRunning 用带条件的单条 UPDATE 抢占仍在执行的任务（跨进程原子）。
func (r *PostgresTaskRepository) MarkTaskFailedIfRunning(id int64, failureReason string) (TaskRecord, bool) {
	res, err := r.db.Exec(`
		UPDATE app_tasks
		SET status = 'failed',
		    metadata = jsonb_set(
		        jsonb_set(
		            jsonb_set(COALESCE(metadata, '{}'::jsonb), '{workflow_status}', '"failed"'),
		            '{failure_reason}', to_jsonb($2::text)),
		        '{finished_at}', to_jsonb(NOW()))
		WHERE id = $1 AND status IN ('processing', 'retrying')
	`, id, failureReason)
	if err != nil {
		log.Printf("[MarkTaskFailedIfRunning] task #%d 抢占数据库错误（本轮跳过，下次巡检重试）: %v", id, err)
		task, _ := r.FindTask(id)
		return task, false
	}
	affected, err := res.RowsAffected()
	if err != nil || affected != 1 {
		task, _ := r.FindTask(id)
		return task, false
	}
	task, _ := r.FindTask(id)
	return task, true
}

// UpdateTaskIfStatus 仅当当前状态命中 allowed 时才写回（跨进程原子）。
func (r *PostgresTaskRepository) UpdateTaskIfStatus(record TaskRecord, allowed ...string) (TaskRecord, bool) {
	if len(allowed) == 0 {
		return r.UpdateTask(record), true
	}
	res, err := r.db.Exec(`
		UPDATE app_tasks
		SET status = $1, prompt = $2, generate_count = $3, resolution = $4,
		    backend_id = $5, backend_name = $6, backend_type = $7, endpoint = $8, metadata = $9::jsonb
		WHERE id = $10 AND status = ANY($11)
	`,
		record.Status,
		record.Prompt,
		record.GenerateNum,
		record.Resolution,
		record.BackendID,
		record.BackendName,
		record.BackendType,
		record.Endpoint,
		mustJSON(record.Metadata),
		record.ID,
		pq.Array(allowed),
	)
	if err != nil {
		return record, false
	}
	affected, err := res.RowsAffected()
	if err != nil || affected != 1 {
		current, _ := r.FindTask(record.ID)
		return current, false
	}
	return record, true
}

func (r *PostgresTaskRepository) DeleteTask(id int64) bool {
	result, err := r.db.Exec(`DELETE FROM app_tasks WHERE id = $1`, id)
	if err != nil {
		return false
	}
	affected, err := result.RowsAffected()
	return err == nil && affected > 0
}

func (r *PostgresTaskRepository) ListTasks() []TaskRecord {
	rows, err := r.db.Query(`
		SELECT id, user_id, conversation_id, task_type, status, prompt, generate_count, resolution,
		       backend_id, backend_name, backend_type, endpoint, metadata, created_at
		FROM app_tasks
		ORDER BY id DESC
	`)
	if err != nil {
		return []TaskRecord{}
	}
	defer rows.Close()

	result := make([]TaskRecord, 0)
	for rows.Next() {
		item, ok := scanTaskRow(rows)
		if ok {
			result = append(result, item)
		}
	}

	return result
}

func (r *PostgresTaskRepository) ListTasksByConversationID(conversationID int64) []TaskRecord {
	rows, err := r.db.Query(`
		SELECT id, user_id, conversation_id, task_type, status, prompt, generate_count, resolution,
		       backend_id, backend_name, backend_type, endpoint, metadata, created_at
		FROM app_tasks
		WHERE conversation_id = $1
		ORDER BY id DESC
	`, conversationID)
	if err != nil {
		return []TaskRecord{}
	}
	defer rows.Close()

	result := make([]TaskRecord, 0)
	for rows.Next() {
		item, ok := scanTaskRow(rows)
		if ok {
			result = append(result, item)
		}
	}

	return result
}

func (r *PostgresTaskRepository) ListTasksByUserID(userID int64) []TaskRecord {
	rows, err := r.db.Query(`
		SELECT id, user_id, conversation_id, task_type, status, prompt, generate_count, resolution,
		       backend_id, backend_name, backend_type, endpoint, metadata, created_at
		FROM app_tasks
		WHERE user_id = $1
		ORDER BY id DESC
	`, userID)
	if err != nil {
		return []TaskRecord{}
	}
	defer rows.Close()

	result := make([]TaskRecord, 0)
	for rows.Next() {
		item, ok := scanTaskRow(rows)
		if ok {
			result = append(result, item)
		}
	}
	return result
}

func (r *PostgresTaskRepository) FindTask(id int64) (TaskRecord, error) {
	row := r.db.QueryRow(`
		SELECT id, user_id, conversation_id, task_type, status, prompt, generate_count, resolution,
		       backend_id, backend_name, backend_type, endpoint, metadata, created_at
		FROM app_tasks
		WHERE id = $1
	`, id)

	var item TaskRecord
	var metadataBytes []byte
	if err := row.Scan(
		&item.ID,
		&item.UserID,
		&item.ConversationID,
		&item.TaskType,
		&item.Status,
		&item.Prompt,
		&item.GenerateNum,
		&item.Resolution,
		&item.BackendID,
		&item.BackendName,
		&item.BackendType,
		&item.Endpoint,
		&metadataBytes,
		&item.CreatedAt,
	); err != nil {
		return TaskRecord{}, errors.New("task not found")
	}
	_ = json.Unmarshal(metadataBytes, &item.Metadata)
	return item, nil
}

func scanTaskRow(scanner interface {
	Scan(dest ...any) error
}) (TaskRecord, bool) {
	var item TaskRecord
	var metadataBytes []byte
	err := scanner.Scan(
		&item.ID,
		&item.UserID,
		&item.ConversationID,
		&item.TaskType,
		&item.Status,
		&item.Prompt,
		&item.GenerateNum,
		&item.Resolution,
		&item.BackendID,
		&item.BackendName,
		&item.BackendType,
		&item.Endpoint,
		&metadataBytes,
		&item.CreatedAt,
	)
	if err != nil {
		return TaskRecord{}, false
	}
	_ = json.Unmarshal(metadataBytes, &item.Metadata)
	if item.Metadata == nil {
		item.Metadata = BuildTaskMetadata("postgres", CreateTaskRequest{
			UserID:        item.UserID,
			TaskType:      item.TaskType,
			GenerateCount: item.GenerateNum,
			Resolution:    item.Resolution,
		})
	}
	return item, true
}

func seedPostgresDemoData(db *sql.DB) error {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM app_conversations`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	if _, err := db.Exec(`
		INSERT INTO app_conversations (title, scene_code, status, created_at)
		VALUES ('Postgres 电商示例会话', 'ecommerce', 'active', $1)
	`, time.Now()); err != nil {
		return err
	}

	if _, err := db.Exec(`
		INSERT INTO app_tasks (
			user_id, conversation_id, task_type, status, prompt, generate_count, resolution,
			backend_id, backend_name, backend_type, endpoint, metadata, created_at
		)
		VALUES (2, 1, 'image_generate', 'queued', 'Postgres 示例任务', 1, '1024x1024',
		        'postgres-demo-backend', 'Postgres 示例后端', 'openai-compatible', 'https://example.com/v1', '{}'::jsonb, $1)
	`, time.Now()); err != nil {
		return err
	}

	return nil
}

func mustJSON(value interface{}) string {
	if value == nil {
		return "{}"
	}
	bytes, err := json.Marshal(value)
	if err != nil {
		return "{}"
	}
	return string(bytes)
}
