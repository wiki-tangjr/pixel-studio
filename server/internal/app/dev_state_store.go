package app

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type RuntimeState struct {
	ConversationNextID        int64                       `json:"conversation_next_id"`
	MessageNextID             int64                       `json:"message_next_id"`
	TaskNextID                int64                       `json:"task_next_id"`
	RechargeOrderNextID       int64                       `json:"recharge_order_next_id"`
	ExternalServiceTestNextID int64                       `json:"external_service_test_next_id"`
	ExternalKeyNextID         int64                       `json:"external_key_next_id"`
	WithdrawNextID            int64                       `json:"withdraw_next_id"`
	AgentDomainNextID         int64                       `json:"agent_domain_next_id"`
	AgentApplicationNextID    int64                       `json:"agent_application_next_id"`
	AgentPromoAssetNextID     int64                       `json:"agent_promo_asset_next_id"`
	PromptTemplateNextID      int64                       `json:"prompt_template_next_id"`
	MediaAssetNextID          int64                       `json:"media_asset_next_id"`
	WalletTxnNextID           int64                       `json:"wallet_txn_next_id"`
	PaymentCallbackNextID     int64                       `json:"payment_callback_next_id"`
	ModelCallNextID           int64                       `json:"model_call_next_id"`
	NotificationNextID        int64                       `json:"notification_next_id"`
	Conversations             []ConversationRecord        `json:"conversations"`
	Messages                  []ConversationMessageRecord `json:"messages"`
	Tasks                     []TaskRecord                `json:"tasks"`
	UserProfiles              []UserProfileRecord         `json:"user_profiles"`
	Wallets                   []WalletRecord              `json:"wallets"`
	RechargeOrders            []RechargeOrderRecord       `json:"recharge_orders"`
	ExternalServiceTests      []ExternalServiceTestRecord `json:"external_service_tests"`
	AgentProfiles             []AgentProfileRecord        `json:"agent_profiles"`
	AgentCustomers            []AgentCustomerRecord       `json:"agent_customers"`
	ExternalKeys              []ExternalKeyRecord         `json:"external_keys"`
	AffiliateRecords          []AffiliateRecord           `json:"affiliate_records"`
	Withdraws                 []WithdrawRecord            `json:"withdraws"`
	AgentDomains              []AgentDomainRecord         `json:"agent_domains"`
	AgentApplications         []AgentApplicationRecord    `json:"agent_applications"`
	AgentPromoAssets          []AgentPromoAssetRecord     `json:"agent_promo_assets"`
	InviteChannels            []AgentInviteChannelRecord  `json:"invite_channels"`
	MFASettings               []MFASettingsRecord         `json:"mfa_settings"`
	Roles                     []RoleRecord                `json:"roles"`
	OperationLogs             []OperationLogRecord        `json:"operation_logs"`
	PromptTemplates           []PromptTemplateRecord      `json:"prompt_templates"`
	MediaAssets               []MediaAssetRecord          `json:"media_assets"`
	WalletTransactions        []WalletTransactionRecord   `json:"wallet_transactions"`
	PaymentCallbacks          []PaymentCallbackRecord     `json:"payment_callbacks"`
	ModelCalls                []ModelCallRecord           `json:"model_calls"`
	Notifications             []NotificationRecord        `json:"notifications"`
	FavoriteTaskIDs           map[string]bool             `json:"favorite_task_ids"`
	AuthUsers                 []AuthUserRecord            `json:"auth_users"`
	UserMemberships           []UserMembershipRecord      `json:"user_memberships"`
	UserRealNames             []UserRealNameRecord        `json:"user_real_names"`
}

type RuntimeStateStore struct {
	mu          sync.RWMutex
	db          *sql.DB
	documentKey string

	// 充值回调去重：Postgres 模式用 app_recharge_callback_claims 唯一约束跨进程兜底；
	// 本地 JSON 模式用进程内 set（单进程足够）。两者都保证同一订单的并发/重放回调只入账一次。
	callbackClaimMu sync.Mutex
	callbackClaims  map[string]struct{}
}

func NewRuntimeStateStore() *RuntimeStateStore {
	return &RuntimeStateStore{}
}

func NewPostgresRuntimeStateStore(db *sql.DB) *RuntimeStateStore {
	return &RuntimeStateStore{db: db, documentKey: "business_runtime_state"}
}

func (s *RuntimeStateStore) Prepare() error {
	if s.db == nil {
		return nil
	}
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS app_runtime_documents (
			document_key TEXT PRIMARY KEY,
			payload JSONB NOT NULL DEFAULT '{}'::jsonb,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	if err != nil {
		return err
	}

	// 充值回调去重表：order_no 作主键唯一约束，跨进程保证单一赢家入账（防多实例 last-write-wins 双入账 + 回调重放）。
	_, err = s.db.Exec(`
		CREATE TABLE IF NOT EXISTS app_recharge_callback_claims (
			order_no TEXT PRIMARY KEY,
			claimed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	return err
}

// ClaimRechargeCallback 尝试为某充值订单抢占「入账资格」：
//   - 返回 (true, nil)  ：本次赢得资格，调用方应继续入账；若入账失败需调用 ReleaseRechargeCallback 释放以便重试。
//   - 返回 (false, nil) ：该订单已被并发/先前的回调抢占（重复回调/重放），调用方应做幂等处理（不再入账）。
//   - 返回 (_, err)     ：存储错误，调用方应 fail-closed 拒绝（让渠道稍后重推），避免漏账。
//
// Postgres 模式用 INSERT ... ON CONFLICT DO NOTHING 的唯一约束实现跨进程原子抢占；
// 本地 JSON 模式用进程内 set（单进程部署足够）。
func (s *RuntimeStateStore) ClaimRechargeCallback(orderNo string) (bool, error) {
	orderNo = strings.TrimSpace(orderNo)
	if orderNo == "" {
		return false, errors.New("order_no 不能为空")
	}
	if s.db != nil {
		// TTL 兜底：抢占者在"抢占→入账"窗口崩溃/被杀(国内云单实例滚动重启常见)会留下陈旧 claim 行,
		// 否则渠道重推被永久挡住→已付款订单永不入账。陈旧(>15min)的 claim 允许被重新赢得;
		// 因 MarkRechargeOrderPaidWithCallback 对已 paid 订单幂等(不重复入账),重新赢得不会双重加点。
		res, err := s.db.Exec(`
			INSERT INTO app_recharge_callback_claims (order_no, claimed_at) VALUES ($1, NOW())
			ON CONFLICT (order_no) DO UPDATE SET claimed_at = NOW()
			WHERE app_recharge_callback_claims.claimed_at < NOW() - INTERVAL '15 minutes'`, orderNo)
		if err != nil {
			return false, err
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return false, err
		}
		return affected == 1, nil
	}

	s.callbackClaimMu.Lock()
	defer s.callbackClaimMu.Unlock()
	if s.callbackClaims == nil {
		s.callbackClaims = make(map[string]struct{})
	}
	if _, exists := s.callbackClaims[orderNo]; exists {
		return false, nil
	}
	s.callbackClaims[orderNo] = struct{}{}
	return true, nil
}

// ReleaseRechargeCallback 释放此前抢占的入账资格（仅当抢占后入账失败时调用，以便渠道重推可再次抢占）。
func (s *RuntimeStateStore) ReleaseRechargeCallback(orderNo string) {
	orderNo = strings.TrimSpace(orderNo)
	if orderNo == "" {
		return
	}
	if s.db != nil {
		_, _ = s.db.Exec(`DELETE FROM app_recharge_callback_claims WHERE order_no = $1`, orderNo)
		return
	}
	s.callbackClaimMu.Lock()
	defer s.callbackClaimMu.Unlock()
	delete(s.callbackClaims, orderNo)
}

func (s *RuntimeStateStore) DriverName() string {
	if s.db != nil {
		return "postgres-jsonb"
	}
	return "json-file"
}

func (s *RuntimeStateStore) Load() (RuntimeState, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	defaultState := defaultRuntimeState()
	if s.db != nil {
		return s.loadPostgresLocked(defaultState)
	}

	runtimeStateFile := localRuntimeStateFilePath()
	bytes, err := os.ReadFile(runtimeStateFile)
	if err != nil {
		if os.IsNotExist(err) {
			return defaultState, nil
		}
		return defaultState, err
	}

	if err := json.Unmarshal(bytes, &defaultState); err != nil {
		return defaultRuntimeState(), err
	}

	normalizeRuntimeState(&defaultState)
	return defaultState, nil
}

func (s *RuntimeStateStore) Save(state RuntimeState) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.db != nil {
		return s.savePostgresLocked(state)
	}

	runtimeStateFile := localRuntimeStateFilePath()
	if err := os.MkdirAll(filepath.Dir(runtimeStateFile), 0o755); err != nil {
		return err
	}

	bytes, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	return atomicWriteFile(runtimeStateFile, bytes, 0o644)
}

func (s *RuntimeStateStore) Update(mutator func(*RuntimeState)) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	state := defaultRuntimeState()
	if s.db != nil {
		loaded, err := s.loadPostgresLocked(state)
		if err != nil {
			return err
		}
		state = loaded
		mutator(&state)
		return s.savePostgresLocked(state)
	}

	runtimeStateFile := localRuntimeStateFilePath()
	bytes, err := os.ReadFile(runtimeStateFile)
	if err == nil {
		// 已存在的文件若解析失败，说明是损坏数据：中止本次写。
		// 绝不在损坏数据上跑 mutator 再用种子默认值覆盖，否则会把可能可救的损坏文件永久覆写成默认值。
		if err := json.Unmarshal(bytes, &state); err != nil {
			return fmt.Errorf("runtime state 文件已损坏，拒绝覆盖以避免数据丢失: %w", err)
		}
		normalizeRuntimeState(&state)
	} else if !os.IsNotExist(err) {
		return err
	}

	mutator(&state)

	if err := os.MkdirAll(filepath.Dir(runtimeStateFile), 0o755); err != nil {
		return err
	}

	output, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	return atomicWriteFile(runtimeStateFile, output, 0o644)
}

// atomicWriteFile 原子写文件：在目标同目录写临时文件并 fsync 后 rename 到目标，
// 避免直接 O_TRUNC 覆写时写一半崩溃/磁盘满把整份文件截断成非法 JSON。
// 同一文件系统内的 rename 是原子的，读方要么看到旧的完整文件、要么看到新的完整文件。
func atomicWriteFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	// 失败路径统一清理临时文件（成功 rename 后 tmpName 已不存在，Remove 无副作用）。
	cleanup := true
	defer func() {
		if cleanup {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, perm); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func (s *RuntimeStateStore) loadPostgresLocked(defaultState RuntimeState) (RuntimeState, error) {
	var payload []byte
	err := s.db.QueryRow(`
		SELECT payload
		FROM app_runtime_documents
		WHERE document_key = $1
	`, s.runtimeDocumentKey()).Scan(&payload)
	if err != nil {
		if err == sql.ErrNoRows {
			return defaultState, nil
		}
		return defaultState, err
	}
	if len(payload) == 0 {
		return defaultState, nil
	}
	if err := json.Unmarshal(payload, &defaultState); err != nil {
		return defaultRuntimeState(), err
	}
	normalizeRuntimeState(&defaultState)
	return defaultState, nil
}

func (s *RuntimeStateStore) savePostgresLocked(state RuntimeState) error {
	normalizeRuntimeState(&state)
	bytes, err := json.Marshal(state)
	if err != nil {
		return err
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if _, err = tx.Exec(`
		INSERT INTO app_runtime_documents (document_key, payload, created_at, updated_at)
		VALUES ($1, $2::jsonb, NOW(), NOW())
		ON CONFLICT (document_key)
		DO UPDATE SET payload = EXCLUDED.payload, updated_at = NOW()
	`, s.runtimeDocumentKey(), string(bytes)); err != nil {
		return err
	}

	if err := syncRuntimeProjectionLocked(tx, state); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *RuntimeStateStore) runtimeDocumentKey() string {
	if s.documentKey != "" {
		return s.documentKey
	}
	return "business_runtime_state"
}

func syncRuntimeProjectionLocked(tx *sql.Tx, state RuntimeState) error {
	if !projectionTableExists(tx, "app_users") || !projectionTableExists(tx, "app_recharge_orders") {
		return nil
	}

	deleteOrder := []string{
		"app_wallet_transactions",
		"app_payment_callbacks",
		"app_external_service_tests",
		"app_model_calls",
		"app_notifications",
		"app_recharge_orders",
		"app_wallets",
		"app_works",
		"app_agent_profiles",
		"app_agent_applications",
		"app_agent_domains",
		"app_external_keys",
		"app_media_assets",
		"app_commission_records",
		"app_withdraws",
		"app_agent_promo_assets",
		"app_agent_invite_channels",
		"app_mfa_settings",
		"app_roles",
		"app_operation_logs",
		"app_prompt_templates",
		"app_users",
	}
	for _, table := range deleteOrder {
		if !projectionTableExists(tx, table) {
			continue
		}
		if _, err := tx.Exec("DELETE FROM " + table); err != nil {
			return err
		}
	}

	for _, item := range projectionUserProfiles(state) {
		if _, err := tx.Exec(`
			INSERT INTO app_users (
				id, email, mobile, nickname, avatar_url, bio, locale, theme, status, roles, created_at, updated_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'active', $9::jsonb, $10, $11)
		`,
			item.ID,
			item.Email,
			item.Mobile,
			item.Nickname,
			item.AvatarURL,
			item.Bio,
			emptyDefault(item.Locale, "zh-CN"),
			emptyDefault(item.Theme, "light"),
			projectionUserRoles(item),
			nonZeroTime(item.CreatedAt),
			nonZeroTime(item.UpdatedAt),
		); err != nil {
			return err
		}
	}

	for _, item := range state.Wallets {
		if item.UserID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_wallets (user_id, balance, frozen_balance, currency, updated_at)
			VALUES ($1, $2, $3, $4, $5)
		`, item.UserID, item.Balance, item.FrozenBalance, emptyDefault(item.Currency, "CREDITS"), nonZeroTime(item.UpdatedAt)); err != nil {
			return err
		}
	}

	for _, item := range state.WalletTransactions {
		if item.ID <= 0 || item.UserID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_wallet_transactions (id, user_id, transaction_type, ref_type, ref_id, amount, balance, remark, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		`, item.ID, item.UserID, item.Type, item.RefType, item.RefID, item.Amount, item.Balance, item.Remark, nonZeroTime(item.CreatedAt)); err != nil {
			return err
		}
	}

	for _, item := range state.RechargeOrders {
		if item.ID <= 0 || item.UserID <= 0 || item.OrderNo == "" {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_recharge_orders (
				id, user_id, order_no, provider_id, amount, credits, status, pay_url, fail_reason,
				created_at, paid_at, closed_at, refunded_at, metadata
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14::jsonb)
		`,
			item.ID,
			item.UserID,
			item.OrderNo,
			item.ProviderID,
			item.Amount,
			item.Credits,
			emptyDefault(item.Status, "pending"),
			item.PayURL,
			item.FailReason,
			nonZeroTime(item.CreatedAt),
			item.PaidAt,
			item.ClosedAt,
			item.RefundedAt,
			mustJSON(item.Metadata),
		); err != nil {
			return err
		}
	}

	for _, item := range state.PaymentCallbacks {
		if item.ID <= 0 || item.OrderNo == "" {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_payment_callbacks (id, order_no, provider_id, mode, status, message, verified, metadata, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9)
		`, item.ID, item.OrderNo, item.ProviderID, item.Mode, item.Status, item.Message, item.Verified, mustJSON(item.Metadata), nonZeroTime(item.CreatedAt)); err != nil {
			return err
		}
	}

	for _, item := range state.ExternalServiceTests {
		if item.ID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_external_service_tests (id, service, action, status, mode, message, actor, ip, metadata, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9::jsonb, $10)
		`, item.ID, item.Service, item.Action, item.Status, item.Mode, item.Message, item.Actor, item.IP, mustJSON(item.Metadata), nonZeroTime(item.CreatedAt)); err != nil {
			return err
		}
	}

	for _, item := range state.ModelCalls {
		if item.ID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_model_calls (id, task_id, user_id, backend_id, backend_name, mode, status, message, latency_ms, metadata, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10::jsonb, $11)
		`, item.ID, item.TaskID, item.UserID, item.BackendID, item.BackendName, item.Mode, item.Status, item.Message, item.LatencyMS, mustJSON(item.Metadata), nonZeroTime(item.CreatedAt)); err != nil {
			return err
		}
	}

	for _, item := range state.Notifications {
		if item.ID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_notifications (id, user_id, channel, scene, status, message, metadata, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8)
		`, item.ID, item.UserID, item.Channel, item.Scene, item.Status, item.Message, mustJSON(item.Metadata), nonZeroTime(item.CreatedAt)); err != nil {
			return err
		}
	}

	if err := insertBusinessSideTables(tx, state); err != nil {
		return err
	}
	if err := projectWorksFromTasks(tx); err != nil {
		return err
	}
	return resetProjectionSequences(tx)
}

func insertBusinessSideTables(tx *sql.Tx, state RuntimeState) error {
	for _, item := range state.AgentProfiles {
		if item.ID <= 0 || item.UserID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_agent_profiles (
				id, user_id, brand_name, subdomain, custom_domain, whitelabel_enabled,
				can_view_customer_images, can_view_customer_prompts, retail_markup_rate,
				monthly_agency_fee, status, created_at, updated_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		`, item.ID, item.UserID, item.BrandName, item.Subdomain, item.CustomDomain, item.WhitelabelEnabled, item.CanViewCustomerImages, item.CanViewCustomerPrompts, item.RetailMarkupRate, item.MonthlyAgencyFee, item.Status, nonZeroTime(item.CreatedAt), nonZeroTime(item.UpdatedAt)); err != nil {
			return err
		}
	}
	for _, item := range state.AgentApplications {
		if item.ID <= 0 || item.UserID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_agent_applications (id, user_id, brand_name, industry, contact, plan, status, review_note, reviewer, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		`, item.ID, item.UserID, item.BrandName, item.Industry, item.Contact, item.Plan, item.Status, item.ReviewNote, item.Reviewer, nonZeroTime(item.CreatedAt), nonZeroTime(item.UpdatedAt)); err != nil {
			return err
		}
	}
	for _, item := range state.AgentDomains {
		if item.ID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_agent_domains (id, agent_id, domain, domain_type, status, verify_txt, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`, item.ID, item.AgentID, item.Domain, item.Type, item.Status, item.VerifyTXT, nonZeroTime(item.CreatedAt)); err != nil {
			return err
		}
	}
	for _, item := range state.ExternalKeys {
		if item.ID <= 0 || item.UserID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_external_keys (id, user_id, provider, name, masked_key, encrypted_key, base_url, status, last_checked_at, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, '', $6, $7, $8, $9, $10)
		`, item.ID, item.UserID, item.Provider, item.Name, item.MaskedKey, item.BaseURL, item.Status, nonZeroTime(item.LastCheckedAt), nonZeroTime(item.CreatedAt), nonZeroTime(item.UpdatedAt)); err != nil {
			return err
		}
	}
	for _, item := range state.MediaAssets {
		if item.ID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_media_assets (id, user_id, name, url, content_type, size_bytes, scene_code, purpose, width, height, created_at)
			VALUES ($1, NULLIF($2, 0), $3, $4, $5, $6, $7, $8, $9, $10, $11)
		`, item.ID, item.UserID, item.Name, item.URL, item.ContentType, item.SizeBytes, item.SceneCode, item.Purpose, item.Width, item.Height, nonZeroTime(item.CreatedAt)); err != nil {
			return err
		}
	}
	for _, item := range state.AffiliateRecords {
		if item.ID <= 0 || item.UserID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_commission_records (id, user_id, from_user, level, basis, amount, commission, status, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		`, item.ID, item.UserID, item.FromUser, item.Level, item.Basis, item.Amount, item.Commission, item.Status, nonZeroTime(item.CreatedAt)); err != nil {
			return err
		}
	}
	for _, item := range state.Withdraws {
		if item.ID <= 0 || item.UserID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_withdraws (id, user_id, amount, account, status, created_at)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, item.ID, item.UserID, item.Amount, item.Account, item.Status, nonZeroTime(item.CreatedAt)); err != nil {
			return err
		}
	}
	for _, item := range state.AgentPromoAssets {
		if item.ID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_agent_promo_assets (id, agent_id, eyebrow, title, text, asset_type, image_url, download_url, clicks, downloads, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		`, item.ID, item.AgentID, item.Eyebrow, item.Title, item.Text, item.AssetType, item.ImageURL, item.DownloadURL, item.Clicks, item.Downloads, nonZeroTime(item.CreatedAt)); err != nil {
			return err
		}
	}
	for _, item := range state.InviteChannels {
		if item.ID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_agent_invite_channels (id, agent_id, name, source, invite_url, qr_code_url, clicks, registered, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		`, item.ID, item.AgentID, item.Name, item.Source, item.InviteURL, item.QRCodeURL, item.Clicks, item.Registered, nonZeroTime(item.CreatedAt)); err != nil {
			return err
		}
	}
	for _, item := range state.MFASettings {
		if item.UserID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_mfa_settings (user_id, enabled, method, status, secret_masked, backup_codes_created, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`, item.UserID, item.Enabled, item.Method, item.Status, item.SecretMasked, item.BackupCodesCreated, nonZeroTime(item.UpdatedAt)); err != nil {
			return err
		}
	}
	for _, item := range state.Roles {
		if item.ID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_roles (id, role_key, name, description, permissions, editable, updated_at)
			VALUES ($1, $2, $3, $4, $5::jsonb, $6, $7)
		`, item.ID, item.Key, item.Name, item.Description, mustJSON(item.Permissions), item.Editable, nonZeroTime(item.UpdatedAt)); err != nil {
			return err
		}
	}
	for _, item := range state.OperationLogs {
		if item.ID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_operation_logs (id, actor, action, module, ip, created_at)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, item.ID, item.Actor, item.Action, item.Module, item.IP, nonZeroTime(item.CreatedAt)); err != nil {
			return err
		}
	}
	for _, item := range state.PromptTemplates {
		if item.ID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO app_prompt_templates (id, title, scene_code, category, prompt, tags, enabled, version, created_at)
			VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7, $8, $9)
		`, item.ID, item.Title, item.SceneCode, item.Category, item.Prompt, mustJSON(item.Tags), item.Enabled, item.Version, nonZeroTime(item.CreatedAt)); err != nil {
			return err
		}
	}
	return nil
}

func projectWorksFromTasks(tx *sql.Tx) error {
	if !projectionTableExists(tx, "app_tasks") || !projectionTableExists(tx, "app_works") {
		return nil
	}
	_, err := tx.Exec(`
		INSERT INTO app_works (
			id, user_id, task_id, title, scene_code, image_url, prompt, resolution, model_name, favorited, published, metadata, created_at
		)
		SELECT
			t.id,
			t.user_id,
			t.id,
			CASE t.task_type
				WHEN 'image_edit' THEN '图像修复作品'
				WHEN 'image_upscale' THEN '分辨率放大作品'
				WHEN 'inpaint' THEN '局部重绘作品'
				WHEN 'video_generate' THEN '视频预览作品'
				ELSE 'AI 生图作品'
			END,
			COALESCE(t.metadata->>'scene_code', ''),
			COALESCE(t.metadata->'result_assets'->0->>'url', t.metadata->>'output_asset_url'),
			t.prompt,
			t.resolution,
			COALESCE(t.backend_name, ''),
			FALSE,
			FALSE,
			t.metadata,
			t.created_at
		FROM app_tasks t
		JOIN app_users u ON u.id = t.user_id
		WHERE t.status = 'succeeded'
		  AND t.user_id > 0
		  AND COALESCE(t.metadata->'result_assets'->0->>'url', t.metadata->>'output_asset_url', '') <> ''
	`)
	return err
}

func projectionUserProfiles(state RuntimeState) []UserProfileRecord {
	byID := map[int64]UserProfileRecord{}
	for _, item := range state.UserProfiles {
		if item.ID > 0 {
			byID[item.ID] = item
		}
	}
	ensure := func(userID int64) {
		if userID <= 0 {
			return
		}
		if _, ok := byID[userID]; !ok {
			byID[userID] = DefaultUserProfileForID(userID)
		}
	}
	for _, item := range state.Wallets {
		ensure(item.UserID)
	}
	for _, item := range state.WalletTransactions {
		ensure(item.UserID)
	}
	for _, item := range state.RechargeOrders {
		ensure(item.UserID)
	}
	for _, item := range state.AgentProfiles {
		ensure(item.UserID)
	}
	for _, item := range state.AgentApplications {
		ensure(item.UserID)
	}
	for _, item := range state.ExternalKeys {
		ensure(item.UserID)
	}
	for _, item := range state.AffiliateRecords {
		ensure(item.UserID)
	}
	for _, item := range state.Withdraws {
		ensure(item.UserID)
	}
	for _, item := range state.MFASettings {
		ensure(item.UserID)
	}
	result := make([]UserProfileRecord, 0, len(byID))
	for _, item := range byID {
		result = append(result, item)
	}
	return result
}

func projectionUserRoles(item UserProfileRecord) string {
	if item.ID == 1 {
		return mustJSON([]string{"super_admin", "admin", "user"})
	}
	return mustJSON([]string{"user"})
}

func projectionTableExists(tx *sql.Tx, table string) bool {
	var exists bool
	err := tx.QueryRow(`SELECT to_regclass($1) IS NOT NULL`, "public."+table).Scan(&exists)
	return err == nil && exists
}

func resetProjectionSequences(tx *sql.Tx) error {
	sequences := []struct {
		table  string
		column string
	}{
		{"app_users", "id"},
		{"app_wallet_transactions", "id"},
		{"app_recharge_orders", "id"},
		{"app_payment_callbacks", "id"},
		{"app_external_service_tests", "id"},
		{"app_model_calls", "id"},
		{"app_notifications", "id"},
		{"app_agent_profiles", "id"},
		{"app_agent_applications", "id"},
		{"app_agent_domains", "id"},
		{"app_external_keys", "id"},
		{"app_media_assets", "id"},
		{"app_works", "id"},
		{"app_commission_records", "id"},
		{"app_withdraws", "id"},
		{"app_agent_promo_assets", "id"},
		{"app_agent_invite_channels", "id"},
		{"app_roles", "id"},
		{"app_operation_logs", "id"},
		{"app_prompt_templates", "id"},
	}
	for _, item := range sequences {
		if !projectionTableExists(tx, item.table) {
			continue
		}
		var seq sql.NullString
		if err := tx.QueryRow(`SELECT pg_get_serial_sequence($1, $2)`, item.table, item.column).Scan(&seq); err != nil || !seq.Valid {
			continue
		}
		query := fmt.Sprintf(
			`SELECT setval($1::regclass, COALESCE((SELECT MAX(%s) FROM %s), 1), COALESCE((SELECT MAX(%s) FROM %s), 0) > 0)`,
			item.column,
			item.table,
			item.column,
			item.table,
		)
		if _, err := tx.Exec(query, seq.String); err != nil {
			return err
		}
	}
	return nil
}

func nonZeroTime(value time.Time) time.Time {
	if value.IsZero() {
		return time.Now()
	}
	return value
}

func emptyDefault(value string, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func defaultRuntimeState() RuntimeState {
	return RuntimeState{
		ConversationNextID:        1,
		MessageNextID:             1,
		TaskNextID:                1,
		RechargeOrderNextID:       1,
		ExternalServiceTestNextID: 1,
		ExternalKeyNextID:         2,
		WithdrawNextID:            1,
		AgentDomainNextID:         2,
		AgentApplicationNextID:    1,
		AgentPromoAssetNextID:     7,
		PromptTemplateNextID:      4,
		MediaAssetNextID:          3,
		WalletTxnNextID:           2,
		PaymentCallbackNextID:     1,
		ModelCallNextID:           1,
		NotificationNextID:        1,
		Conversations:             make([]ConversationRecord, 0, 16),
		Messages:                  make([]ConversationMessageRecord, 0, 32),
		Tasks:                     make([]TaskRecord, 0, 32),
		UserProfiles:              DefaultUserProfiles(),
		Wallets:                   DefaultWalletRecords(),
		RechargeOrders:            make([]RechargeOrderRecord, 0, 16),
		ExternalServiceTests:      make([]ExternalServiceTestRecord, 0, 16),
		AgentProfiles:             DefaultAgentProfiles(),
		AgentCustomers:            DefaultAgentCustomers(),
		ExternalKeys:              DefaultExternalKeys(),
		AffiliateRecords:          DefaultAffiliateRecords(),
		Withdraws:                 DefaultWithdraws(),
		AgentDomains:              DefaultAgentDomains(),
		AgentApplications:         DefaultAgentApplications(),
		AgentPromoAssets:          DefaultAgentPromoAssets(),
		InviteChannels:            DefaultAgentInviteChannels(),
		MFASettings:               DefaultMFASettings(),
		Roles:                     DefaultRoles(),
		OperationLogs:             DefaultOperationLogs(),
		PromptTemplates:           DefaultPromptTemplates(),
		MediaAssets:               DefaultMediaAssets(),
		WalletTransactions:        DefaultWalletTransactions(),
		PaymentCallbacks:          make([]PaymentCallbackRecord, 0, 16),
		ModelCalls:                make([]ModelCallRecord, 0, 16),
		Notifications:             make([]NotificationRecord, 0, 16),
		FavoriteTaskIDs:           map[string]bool{},
	}
}

func normalizeRuntimeState(state *RuntimeState) {
	if state.ConversationNextID == 0 {
		state.ConversationNextID = 1
	}
	if state.MessageNextID == 0 {
		state.MessageNextID = 1
	}
	if state.TaskNextID == 0 {
		state.TaskNextID = 1
	}
	if state.RechargeOrderNextID == 0 {
		state.RechargeOrderNextID = 1
	}
	if state.ExternalServiceTestNextID == 0 {
		state.ExternalServiceTestNextID = nextExternalServiceTestID(state.ExternalServiceTests)
	}
	if state.ExternalKeyNextID == 0 {
		state.ExternalKeyNextID = nextExternalKeyID(state.ExternalKeys)
	}
	if state.WithdrawNextID == 0 {
		state.WithdrawNextID = nextWithdrawID(state.Withdraws)
	}
	if state.AgentDomainNextID == 0 {
		state.AgentDomainNextID = nextAgentDomainID(state.AgentDomains)
	}
	if state.AgentApplicationNextID == 0 {
		state.AgentApplicationNextID = nextAgentApplicationID(state.AgentApplications)
	}
	if state.AgentPromoAssetNextID == 0 {
		state.AgentPromoAssetNextID = nextAgentPromoAssetID(state.AgentPromoAssets)
	}
	if state.PromptTemplateNextID == 0 {
		state.PromptTemplateNextID = nextPromptTemplateID(state.PromptTemplates)
	}
	if state.MediaAssetNextID == 0 {
		state.MediaAssetNextID = nextMediaAssetID(state.MediaAssets)
	}
	if state.WalletTxnNextID == 0 {
		state.WalletTxnNextID = nextWalletTxnID(state.WalletTransactions)
	}
	if state.PaymentCallbackNextID == 0 {
		state.PaymentCallbackNextID = nextPaymentCallbackID(state.PaymentCallbacks)
	}
	if state.ModelCallNextID == 0 {
		state.ModelCallNextID = nextModelCallID(state.ModelCalls)
	}
	if state.NotificationNextID == 0 {
		state.NotificationNextID = nextNotificationID(state.Notifications)
	}
	if state.Conversations == nil {
		state.Conversations = make([]ConversationRecord, 0, 16)
	}
	if state.Messages == nil {
		state.Messages = make([]ConversationMessageRecord, 0, 32)
	}
	if state.Tasks == nil {
		state.Tasks = make([]TaskRecord, 0, 32)
	}
	if len(state.UserProfiles) == 0 {
		state.UserProfiles = DefaultUserProfiles()
	}
	ensureDefaultUserProfiles(state)
	if len(state.Wallets) == 0 {
		state.Wallets = DefaultWalletRecords()
	}
	ensureDefaultWallets(state)
	if state.RechargeOrders == nil {
		state.RechargeOrders = make([]RechargeOrderRecord, 0, 16)
	}
	if state.ExternalServiceTests == nil {
		state.ExternalServiceTests = make([]ExternalServiceTestRecord, 0, 16)
	}
	if len(state.AgentProfiles) == 0 {
		state.AgentProfiles = DefaultAgentProfiles()
	}
	ensureDefaultAgents(state)
	if len(state.AgentCustomers) == 0 {
		state.AgentCustomers = DefaultAgentCustomers()
	}
	if len(state.ExternalKeys) == 0 {
		state.ExternalKeys = DefaultExternalKeys()
	}
	if len(state.AffiliateRecords) == 0 {
		state.AffiliateRecords = DefaultAffiliateRecords()
	}
	if state.Withdraws == nil {
		state.Withdraws = DefaultWithdraws()
	}
	if len(state.AgentDomains) == 0 {
		state.AgentDomains = DefaultAgentDomains()
	}
	if state.AgentApplications == nil {
		state.AgentApplications = DefaultAgentApplications()
	}
	if len(state.AgentPromoAssets) == 0 {
		state.AgentPromoAssets = DefaultAgentPromoAssets()
	}
	if len(state.InviteChannels) == 0 {
		state.InviteChannels = DefaultAgentInviteChannels()
	}
	if len(state.MFASettings) == 0 {
		state.MFASettings = DefaultMFASettings()
	}
	if len(state.Roles) == 0 {
		state.Roles = DefaultRoles()
	}
	if len(state.OperationLogs) == 0 {
		state.OperationLogs = DefaultOperationLogs()
	}
	if len(state.PromptTemplates) == 0 {
		state.PromptTemplates = DefaultPromptTemplates()
	}
	if len(state.MediaAssets) == 0 {
		state.MediaAssets = DefaultMediaAssets()
	}
	if len(state.WalletTransactions) == 0 {
		state.WalletTransactions = DefaultWalletTransactions()
	}
	if state.PaymentCallbacks == nil {
		state.PaymentCallbacks = make([]PaymentCallbackRecord, 0, 16)
	}
	if state.ModelCalls == nil {
		state.ModelCalls = make([]ModelCallRecord, 0, 16)
	}
	if state.Notifications == nil {
		state.Notifications = make([]NotificationRecord, 0, 16)
	}
	if state.FavoriteTaskIDs == nil {
		state.FavoriteTaskIDs = map[string]bool{}
	}
	if state.ExternalKeyNextID <= maxExternalKeyID(state.ExternalKeys) {
		state.ExternalKeyNextID = nextExternalKeyID(state.ExternalKeys)
	}
	if state.WithdrawNextID <= maxWithdrawID(state.Withdraws) {
		state.WithdrawNextID = nextWithdrawID(state.Withdraws)
	}
	if state.AgentDomainNextID <= maxAgentDomainID(state.AgentDomains) {
		state.AgentDomainNextID = nextAgentDomainID(state.AgentDomains)
	}
	if state.AgentApplicationNextID <= maxAgentApplicationID(state.AgentApplications) {
		state.AgentApplicationNextID = nextAgentApplicationID(state.AgentApplications)
	}
	if state.AgentPromoAssetNextID <= maxAgentPromoAssetID(state.AgentPromoAssets) {
		state.AgentPromoAssetNextID = nextAgentPromoAssetID(state.AgentPromoAssets)
	}
	if state.PromptTemplateNextID <= maxPromptTemplateID(state.PromptTemplates) {
		state.PromptTemplateNextID = nextPromptTemplateID(state.PromptTemplates)
	}
	if state.MediaAssetNextID <= maxMediaAssetID(state.MediaAssets) {
		state.MediaAssetNextID = nextMediaAssetID(state.MediaAssets)
	}
	if state.WalletTxnNextID <= maxWalletTxnID(state.WalletTransactions) {
		state.WalletTxnNextID = nextWalletTxnID(state.WalletTransactions)
	}
	if state.PaymentCallbackNextID <= maxPaymentCallbackID(state.PaymentCallbacks) {
		state.PaymentCallbackNextID = nextPaymentCallbackID(state.PaymentCallbacks)
	}
	if state.ModelCallNextID <= maxModelCallID(state.ModelCalls) {
		state.ModelCallNextID = nextModelCallID(state.ModelCalls)
	}
	if state.NotificationNextID <= maxNotificationID(state.Notifications) {
		state.NotificationNextID = nextNotificationID(state.Notifications)
	}
	if state.ExternalServiceTestNextID <= maxExternalServiceTestID(state.ExternalServiceTests) {
		state.ExternalServiceTestNextID = nextExternalServiceTestID(state.ExternalServiceTests)
	}
}

func ensureDefaultUserProfiles(state *RuntimeState) {
	for _, userID := range []int64{1, 2} {
		found := false
		for _, item := range state.UserProfiles {
			if item.ID == userID {
				found = true
				break
			}
		}
		if !found {
			state.UserProfiles = append(state.UserProfiles, DefaultUserProfileForID(userID))
		}
	}
}

func ensureDefaultWallets(state *RuntimeState) {
	for _, userID := range []int64{1, 2} {
		found := false
		for _, item := range state.Wallets {
			if item.UserID == userID {
				found = true
				break
			}
		}
		if !found {
			state.Wallets = append(state.Wallets, DefaultWalletRecordForID(userID))
		}
	}
}

func ensureDefaultAgents(state *RuntimeState) {
	found := false
	for _, item := range state.AgentProfiles {
		if item.UserID == 2 {
			found = true
			break
		}
	}
	if !found {
		state.AgentProfiles = append(state.AgentProfiles, DefaultAgentProfileForUser(2))
	}
}

func maxExternalKeyID(items []ExternalKeyRecord) int64 {
	return nextExternalKeyID(items) - 1
}

func maxWithdrawID(items []WithdrawRecord) int64 {
	return nextWithdrawID(items) - 1
}

func maxAgentDomainID(items []AgentDomainRecord) int64 {
	return nextAgentDomainID(items) - 1
}

func maxAgentApplicationID(items []AgentApplicationRecord) int64 {
	return nextAgentApplicationID(items) - 1
}

func maxAgentPromoAssetID(items []AgentPromoAssetRecord) int64 {
	return nextAgentPromoAssetID(items) - 1
}

func maxPromptTemplateID(items []PromptTemplateRecord) int64 {
	return nextPromptTemplateID(items) - 1
}

func maxMediaAssetID(items []MediaAssetRecord) int64 {
	return nextMediaAssetID(items) - 1
}

func maxWalletTxnID(items []WalletTransactionRecord) int64 {
	return nextWalletTxnID(items) - 1
}

func maxPaymentCallbackID(items []PaymentCallbackRecord) int64 {
	return nextPaymentCallbackID(items) - 1
}

func maxModelCallID(items []ModelCallRecord) int64 {
	return nextModelCallID(items) - 1
}

func maxNotificationID(items []NotificationRecord) int64 {
	return nextNotificationID(items) - 1
}

func nextExternalKeyID(items []ExternalKeyRecord) int64 {
	var maxID int64
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func nextWithdrawID(items []WithdrawRecord) int64 {
	var maxID int64
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func nextAgentDomainID(items []AgentDomainRecord) int64 {
	var maxID int64
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func nextAgentApplicationID(items []AgentApplicationRecord) int64 {
	var maxID int64
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func nextAgentPromoAssetID(items []AgentPromoAssetRecord) int64 {
	var maxID int64
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func nextPromptTemplateID(items []PromptTemplateRecord) int64 {
	var maxID int64
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func nextMediaAssetID(items []MediaAssetRecord) int64 {
	var maxID int64
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func nextWalletTxnID(items []WalletTransactionRecord) int64 {
	var maxID int64
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func nextPaymentCallbackID(items []PaymentCallbackRecord) int64 {
	var maxID int64
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func nextModelCallID(items []ModelCallRecord) int64 {
	var maxID int64
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func nextNotificationID(items []NotificationRecord) int64 {
	var maxID int64
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}
