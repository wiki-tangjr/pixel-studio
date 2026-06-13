package app

import (
	"fmt"
	"log"
	"strings"
	"time"
)

type UserProfileRecord struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Mobile    string    `json:"mobile"`
	Nickname  string    `json:"nickname"`
	AvatarURL string    `json:"avatar_url"`
	Bio       string    `json:"bio"`
	Locale    string    `json:"locale"`
	Theme     string    `json:"theme"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UpdateUserProfileRequest struct {
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
	Bio       string `json:"bio"`
	Locale    string `json:"locale"`
	Theme     string `json:"theme"`
}

// AuthUserRecord 真实注册用户（含密码哈希），是生产鉴权的账号来源。
type AuthUserRecord struct {
	ID                     int64      `json:"id"`
	Email                  string     `json:"email"`
	Mobile                 string     `json:"mobile"`
	PasswordHash           string     `json:"password_hash"`
	Nickname               string     `json:"nickname"`
	Roles                  []string   `json:"roles"`
	Status                 string     `json:"status"`
	TokenVersion           int        `json:"token_version"`
	PasswordResetTokenHash string     `json:"password_reset_token_hash,omitempty"`
	PasswordResetExpiresAt *time.Time `json:"password_reset_expires_at,omitempty"`
	PasswordResetSentAt    *time.Time `json:"password_reset_sent_at,omitempty"`
	InvitedBy              int64      `json:"invited_by,omitempty"` // 推荐人(上级)用户ID，注册时绑定，用于分销返佣
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
}

// FindAuthUserByAccount 按邮箱或手机号查找真实注册用户。
func (s *BusinessStateStore) FindAuthUserByAccount(email, mobile string) (AuthUserRecord, bool) {
	email = strings.ToLower(strings.TrimSpace(email))
	mobile = strings.TrimSpace(mobile)
	if email == "" && mobile == "" {
		return AuthUserRecord{}, false
	}
	state, err := s.stateStore.Load()
	if err != nil {
		return AuthUserRecord{}, false
	}
	for _, item := range state.AuthUsers {
		if email != "" && strings.ToLower(item.Email) == email {
			return item, true
		}
		if mobile != "" && item.Mobile == mobile {
			return item, true
		}
	}
	return AuthUserRecord{}, false
}

func (s *BusinessStateStore) FindAuthUserByID(userID int64) (AuthUserRecord, bool) {
	if userID <= 0 {
		return AuthUserRecord{}, false
	}
	state, err := s.stateStore.Load()
	if err != nil {
		return AuthUserRecord{}, false
	}
	for _, item := range state.AuthUsers {
		if item.ID == userID {
			return item, true
		}
	}
	return AuthUserRecord{}, false
}

func authUserIsActive(user AuthUserRecord) bool {
	status := strings.ToLower(strings.TrimSpace(user.Status))
	return status == "" || status == "active"
}

func (s *BusinessStateStore) IncrementAuthTokenVersion(userID int64) bool {
	if userID <= 0 {
		return false
	}
	found := false
	_ = s.stateStore.Update(func(state *RuntimeState) {
		for i := range state.AuthUsers {
			if state.AuthUsers[i].ID != userID {
				continue
			}
			state.AuthUsers[i].TokenVersion++
			state.AuthUsers[i].UpdatedAt = time.Now()
			found = true
			return
		}
	})
	return found
}

func (s *BusinessStateStore) StorePasswordResetToken(userID int64, tokenHash string, expiresAt time.Time) bool {
	if userID <= 0 || strings.TrimSpace(tokenHash) == "" {
		return false
	}
	now := time.Now()
	found := false
	_ = s.stateStore.Update(func(state *RuntimeState) {
		for i := range state.AuthUsers {
			if state.AuthUsers[i].ID != userID {
				continue
			}
			state.AuthUsers[i].PasswordResetTokenHash = tokenHash
			state.AuthUsers[i].PasswordResetExpiresAt = &expiresAt
			state.AuthUsers[i].PasswordResetSentAt = &now
			state.AuthUsers[i].UpdatedAt = now
			found = true
			return
		}
	})
	return found
}

func (s *BusinessStateStore) ResetPasswordWithToken(account, tokenHash, passwordHash string) (bool, string) {
	account = strings.ToLower(strings.TrimSpace(account))
	tokenHash = strings.TrimSpace(tokenHash)
	if account == "" || tokenHash == "" || strings.TrimSpace(passwordHash) == "" {
		return false, "重置链接无效"
	}
	now := time.Now()
	ok := false
	reason := "重置链接无效"
	_ = s.stateStore.Update(func(state *RuntimeState) {
		for i := range state.AuthUsers {
			item := state.AuthUsers[i]
			if strings.ToLower(strings.TrimSpace(item.Email)) != account && strings.TrimSpace(item.Mobile) != account {
				continue
			}
			if item.PasswordResetTokenHash == "" || item.PasswordResetTokenHash != tokenHash {
				reason = "重置链接无效"
				return
			}
			if item.PasswordResetExpiresAt == nil || now.After(*item.PasswordResetExpiresAt) {
				reason = "重置链接已过期"
				return
			}
			state.AuthUsers[i].PasswordHash = passwordHash
			state.AuthUsers[i].PasswordResetTokenHash = ""
			state.AuthUsers[i].PasswordResetExpiresAt = nil
			state.AuthUsers[i].PasswordResetSentAt = nil
			state.AuthUsers[i].TokenVersion++
			state.AuthUsers[i].Status = "active"
			state.AuthUsers[i].UpdatedAt = now
			ok = true
			reason = ""
			return
		}
	})
	return ok, reason
}

// CreateAuthUser 创建真实用户，并同步初始化用户资料与赠送 100 积分钱包。
// 唯一性在事务内二次校验，防并发重复注册。
func (s *BusinessStateStore) CreateAuthUser(email, mobile, passwordHash, nickname string) (AuthUserRecord, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	mobile = strings.TrimSpace(mobile)
	if nickname == "" {
		nickname = defaultNicknameFor(email, mobile)
	}
	now := time.Now()
	var created AuthUserRecord
	var dupErr error
	err := s.stateStore.Update(func(state *RuntimeState) {
		for _, item := range state.AuthUsers {
			if (email != "" && strings.ToLower(item.Email) == email) || (mobile != "" && item.Mobile == mobile) {
				dupErr = ErrAccountExists
				return
			}
		}
		nextID := int64(100)
		for _, item := range state.AuthUsers {
			if item.ID >= nextID {
				nextID = item.ID + 1
			}
		}
		created = AuthUserRecord{
			ID:           nextID,
			Email:        email,
			Mobile:       mobile,
			PasswordHash: passwordHash,
			Nickname:     nickname,
			Roles:        []string{"user"},
			Status:       "active",
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		state.AuthUsers = append(state.AuthUsers, created)
		state.UserProfiles = append(state.UserProfiles, UserProfileRecord{
			ID: nextID, Email: email, Mobile: mobile, Nickname: nickname,
			Locale: "zh-CN", Theme: "light", CreatedAt: now, UpdatedAt: now,
		})
		state.Wallets = append(state.Wallets, WalletRecord{
			UserID: nextID, Balance: 100, FrozenBalance: 0, Currency: "CNY", UpdatedAt: now,
		})
	})
	if dupErr != nil {
		return AuthUserRecord{}, dupErr
	}
	if err != nil {
		return AuthUserRecord{}, err
	}
	return created, nil
}

type WalletRecord struct {
	UserID        int64     `json:"user_id"`
	Balance       float64   `json:"balance"`
	FrozenBalance float64   `json:"frozen_balance"`
	Currency      string    `json:"currency"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type RechargeOrderRecord struct {
	ID         int64                  `json:"id"`
	UserID     int64                  `json:"user_id"`
	OrderNo    string                 `json:"order_no"`
	ProviderID string                 `json:"provider_id"`
	Amount     float64                `json:"amount"`
	Credits    float64                `json:"credits"`
	Status     string                 `json:"status"`
	PayURL     string                 `json:"pay_url"`
	FailReason string                 `json:"fail_reason,omitempty"`
	CreatedAt  time.Time              `json:"created_at"`
	PaidAt     *time.Time             `json:"paid_at,omitempty"`
	ClosedAt   *time.Time             `json:"closed_at,omitempty"`
	RefundedAt *time.Time             `json:"refunded_at,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

type CreateRechargeOrderRequest struct {
	ProviderID string  `json:"provider_id"`
	Amount     float64 `json:"amount"`
}

type AgentProfileRecord struct {
	ID                     int64     `json:"id"`
	UserID                 int64     `json:"user_id"`
	BrandName              string    `json:"brand_name"`
	Subdomain              string    `json:"subdomain"`
	CustomDomain           string    `json:"custom_domain"`
	WhitelabelEnabled      bool      `json:"whitelabel_enabled"`
	CanViewCustomerImages  bool      `json:"can_view_customer_images"`
	CanViewCustomerPrompts bool      `json:"can_view_customer_prompts"`
	RetailMarkupRate       float64   `json:"retail_markup_rate"`
	MonthlyAgencyFee       float64   `json:"monthly_agency_fee"`
	Status                 string    `json:"status"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}

type UpdateAgentProfileRequest struct {
	BrandName         string  `json:"brand_name"`
	Subdomain         string  `json:"subdomain"`
	CustomDomain      string  `json:"custom_domain"`
	WhitelabelEnabled bool    `json:"whitelabel_enabled"`
	RetailMarkupRate  float64 `json:"retail_markup_rate"`
}

type AgentCustomerRecord struct {
	ID             int64     `json:"id"`
	AgentID        int64     `json:"agent_id"`
	UserID         int64     `json:"user_id"`
	Nickname       string    `json:"nickname"`
	RechargeAmount float64   `json:"recharge_amount"`
	TaskCount      int       `json:"task_count"`
	LastActiveAt   time.Time `json:"last_active_at"`
}

type ExternalKeyRecord struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	Provider      string    `json:"provider"`
	Name          string    `json:"name"`
	MaskedKey     string    `json:"masked_key"`
	BaseURL       string    `json:"base_url"`
	Status        string    `json:"status"`
	LastCheckedAt time.Time `json:"last_checked_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type UpsertExternalKeyRequest struct {
	Provider string `json:"provider"`
	Name     string `json:"name"`
	APIKey   string `json:"api_key"`
	BaseURL  string `json:"base_url"`
}

type WorkRecord struct {
	ID         int64                  `json:"id"`
	UserID     int64                  `json:"user_id"`
	TaskID     int64                  `json:"task_id"`
	Title      string                 `json:"title"`
	SceneCode  string                 `json:"scene_code"`
	ImageURL   string                 `json:"image_url"`
	Prompt     string                 `json:"prompt"`
	Resolution string                 `json:"resolution"`
	ModelName  string                 `json:"model_name"`
	Favorited  bool                   `json:"favorited"`
	Published  bool                   `json:"published"`
	Metadata   map[string]interface{} `json:"metadata"`
	CreatedAt  time.Time              `json:"created_at"`
}

type MediaAssetRecord struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	Name        string    `json:"name"`
	URL         string    `json:"url"`
	ContentType string    `json:"content_type"`
	SizeBytes   int64     `json:"size_bytes"`
	SceneCode   string    `json:"scene_code"`
	Purpose     string    `json:"purpose"`
	Width       int       `json:"width"`
	Height      int       `json:"height"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateMediaAssetRequest struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	ContentType string `json:"content_type"`
	SizeBytes   int64  `json:"size_bytes"`
	SceneCode   string `json:"scene_code"`
	Purpose     string `json:"purpose"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
}

type WalletTransactionRecord struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Type      string    `json:"type"`
	RefType   string    `json:"ref_type,omitempty"`
	RefID     string    `json:"ref_id,omitempty"`
	Amount    float64   `json:"amount"`
	Balance   float64   `json:"balance"`
	Remark    string    `json:"remark"`
	CreatedAt time.Time `json:"created_at"`
}

type PaymentCallbackRecord struct {
	ID         int64                  `json:"id"`
	OrderNo    string                 `json:"order_no"`
	ProviderID string                 `json:"provider_id"`
	Mode       string                 `json:"mode"`
	Status     string                 `json:"status"`
	Message    string                 `json:"message"`
	Verified   bool                   `json:"verified"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt  time.Time              `json:"created_at"`
}

type ModelCallRecord struct {
	ID          int64                  `json:"id"`
	TaskID      int64                  `json:"task_id"`
	UserID      int64                  `json:"user_id"`
	BackendID   string                 `json:"backend_id"`
	BackendName string                 `json:"backend_name"`
	Mode        string                 `json:"mode"`
	Status      string                 `json:"status"`
	Message     string                 `json:"message"`
	LatencyMS   int                    `json:"latency_ms"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
}

type NotificationRecord struct {
	ID        int64                  `json:"id"`
	UserID    int64                  `json:"user_id"`
	Channel   string                 `json:"channel"`
	Scene     string                 `json:"scene"`
	Status    string                 `json:"status"`
	Message   string                 `json:"message"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
}

type CoreWorkflowSummary struct {
	Overview      map[string]interface{}      `json:"overview"`
	Alerts        []map[string]interface{}    `json:"alerts"`
	Orders        []RechargeOrderRecord       `json:"orders"`
	Tasks         []TaskRecord                `json:"tasks"`
	Wallets       []WalletRecord              `json:"wallets"`
	Transactions  []WalletTransactionRecord   `json:"transactions"`
	PaymentEvents []PaymentCallbackRecord     `json:"payment_events"`
	ModelCalls    []ModelCallRecord           `json:"model_calls"`
	StorageTests  []ExternalServiceTestRecord `json:"storage_tests"`
	Notifications []NotificationRecord        `json:"notifications"`
	OperationLogs []OperationLogRecord        `json:"operation_logs"`
	SandboxFlags  map[string]interface{}      `json:"sandbox_flags"`
	GeneratedAt   time.Time                   `json:"generated_at"`
}

type AdminAdjustOrderRequest struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

type TaskCompletionOptions struct {
	UserID         int64
	Actor          string
	IP             string
	RefundOnFail   bool
	Notify         bool
	RecordModel    bool
	RecordStorage  bool
	RecordAudit    bool
	ForceFail      bool
	FailureMessage string
	// 真实模型执行：开启且节点已配置时，FinalizeTaskExecution 调真实网关，失败自动退款；否则走沙箱
	RealModel    bool
	ModelBackend ModelBackendConfig
	// Watermark 平台水印配置（M2）：图片产出时水印版写公开目录、干净原图写私有目录，下载端点按会员档发。
	Watermark WatermarkSettingsConfig
	// QueuePriority / ConcurrencyLimit 来自会员档（M3）：调度器据此决定出队优先级与该用户并发上限。
	QueuePriority    int
	ConcurrencyLimit int
	// Moderation / SensitiveWords 输出内容审核（M5）：生成产出后审核，block 策略下不通过则判失败。
	Moderation     ModerationSettingsConfig
	SensitiveWords []string
	// RefundClaim 退款前的原子抢占：返回 true 表示本次调用赢得退款资格（单赢家，防并发/重复退款）。
	// 由调用方注入（通常 = repo.ClaimTaskRefund(taskID)）；为 nil 时退回到基于快照 billing_status=="charged" 的判断。
	RefundClaim func() bool
}

type AffiliateOverviewRecord struct {
	InviteCode         string  `json:"invite_code"`
	InviteURL          string  `json:"invite_url"`
	Level1Rate         float64 `json:"level1_rate"`
	Level2Rate         float64 `json:"level2_rate"`
	PendingAmount      float64 `json:"pending_amount"`
	SettledAmount      float64 `json:"settled_amount"`
	WithdrawableAmount float64 `json:"withdrawable_amount"`
	InvitedUsers       int     `json:"invited_users"`
}

type AffiliateRecord struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"` // 受益人(推荐人)用户ID
	FromUser   string    `json:"from_user"`
	Level      int       `json:"level"`
	Basis      string    `json:"basis"`
	Amount     float64   `json:"amount"`
	Commission float64   `json:"commission"`
	Status     string    `json:"status"`
	RefOrder   string    `json:"ref_order,omitempty"` // 来源充值订单号，作佣金入账幂等键
	CreatedAt  time.Time `json:"created_at"`
}

type WithdrawRecord struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Amount    float64   `json:"amount"`
	Account   string    `json:"account"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateWithdrawRequest struct {
	Amount  float64 `json:"amount"`
	Account string  `json:"account"`
}

type AgentDomainRecord struct {
	ID        int64     `json:"id"`
	AgentID   int64     `json:"agent_id"`
	Domain    string    `json:"domain"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	VerifyTXT string    `json:"verify_txt"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateAgentDomainRequest struct {
	Domain string `json:"domain"`
	Type   string `json:"type"`
}

type AgentApplicationRecord struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	BrandName  string    `json:"brand_name"`
	Industry   string    `json:"industry"`
	Contact    string    `json:"contact"`
	Plan       string    `json:"plan"`
	Status     string    `json:"status"`
	ReviewNote string    `json:"review_note"`
	Reviewer   string    `json:"reviewer"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CreateAgentApplicationRequest struct {
	BrandName string `json:"brand_name"`
	Industry  string `json:"industry"`
	Contact   string `json:"contact"`
	Plan      string `json:"plan"`
}

type ReviewAgentApplicationRequest struct {
	Status     string `json:"status"`
	ReviewNote string `json:"review_note"`
}

type AgentPromoAssetRecord struct {
	ID          int64     `json:"id"`
	AgentID     int64     `json:"agent_id"`
	Eyebrow     string    `json:"eyebrow"`
	Title       string    `json:"title"`
	Text        string    `json:"text"`
	AssetType   string    `json:"asset_type"`
	ImageURL    string    `json:"image_url"`
	DownloadURL string    `json:"download_url"`
	Clicks      int       `json:"clicks"`
	Downloads   int       `json:"downloads"`
	CreatedAt   time.Time `json:"created_at"`
}

type SaveAgentPromoAssetRequest struct {
	Eyebrow     string `json:"eyebrow"`
	Title       string `json:"title"`
	Text        string `json:"text"`
	AssetType   string `json:"asset_type"`
	ImageURL    string `json:"image_url"`
	DownloadURL string `json:"download_url"`
}

type AgentInviteChannelRecord struct {
	ID         int64     `json:"id"`
	AgentID    int64     `json:"agent_id"`
	Name       string    `json:"name"`
	Source     string    `json:"source"`
	InviteURL  string    `json:"invite_url"`
	QRCodeURL  string    `json:"qr_code_url"`
	Clicks     int       `json:"clicks"`
	Registered int       `json:"registered"`
	CreatedAt  time.Time `json:"created_at"`
}

type MFASettingsRecord struct {
	UserID             int64     `json:"user_id"`
	Enabled            bool      `json:"enabled"`
	Method             string    `json:"method"`
	Status             string    `json:"status"`
	SecretMasked       string    `json:"secret_masked"`
	BackupCodesCreated bool      `json:"backup_codes_created"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type UpdateMFASettingsRequest struct {
	Enabled bool   `json:"enabled"`
	Method  string `json:"method"`
	Code    string `json:"code"`
}

type RoleRecord struct {
	ID          int64     `json:"id"`
	Key         string    `json:"key"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Permissions []string  `json:"permissions"`
	Editable    bool      `json:"editable"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type SaveRoleRequest struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

type OperationLogRecord struct {
	ID        int64     `json:"id"`
	Actor     string    `json:"actor"`
	Action    string    `json:"action"`
	Module    string    `json:"module"`
	IP        string    `json:"ip"`
	CreatedAt time.Time `json:"created_at"`
}

type PromptTemplateRecord struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	SceneCode string    `json:"scene_code"`
	Category  string    `json:"category"`
	Prompt    string    `json:"prompt"`
	Tags      []string  `json:"tags"`
	Enabled   bool      `json:"enabled"`
	Version   string    `json:"version"`
	CreatedAt time.Time `json:"created_at"`
}

type SavePromptTemplateRequest struct {
	Title     string   `json:"title"`
	SceneCode string   `json:"scene_code"`
	Category  string   `json:"category"`
	Prompt    string   `json:"prompt"`
	Tags      []string `json:"tags"`
	Enabled   bool     `json:"enabled"`
	Version   string   `json:"version"`
}

type BusinessStateStore struct {
	stateStore *RuntimeStateStore
	// taskRepo 是任务的单一真相源。PG 模式任务存 app_tasks 表、JSONB 的 state.Tasks 恒空；
	// 绑定后所有"作品/统计"读路径统一从这里取任务，杜绝 state.Tasks 在 PG 下空导致的空作品/错统计。
	taskRepo TaskRepository
}

func NewBusinessStateStore(stateStore *RuntimeStateStore) *BusinessStateStore {
	return &BusinessStateStore{stateStore: stateStore}
}

// AttachTaskRepository 绑定任务仓库作为单一真相源（链式返回）。
// 不改 NewBusinessStateStore 签名以免波及 40+ 调用点；未绑定时各方法回退到 state.Tasks（JSON 模式下正确）。
func (s *BusinessStateStore) AttachTaskRepository(repo TaskRepository) *BusinessStateStore {
	s.taskRepo = repo
	return s
}

// tasksSnapshot 返回任务权威快照：优先任务仓库（PG/JSON 一致），未绑定时回退 state.Tasks。
// 必须在进入 stateStore.Update 临界区之前调用，避免 TaskStore↔stateStore 反向加锁死锁。
func (s *BusinessStateStore) tasksSnapshot() []TaskRecord {
	if s.taskRepo != nil {
		return s.taskRepo.ListTasks()
	}
	state, _ := s.stateStore.Load()
	return state.Tasks
}

func DefaultUserProfileForID(userID int64) UserProfileRecord {
	now := time.Now()
	if userID == 1 {
		return UserProfileRecord{
			ID:        1,
			Email:     "admin@example.com",
			Mobile:    "13800000000",
			Nickname:  "平台管理员",
			AvatarURL: "/generated-showcases/china-brand-ip-character-hero.png",
			Bio:       "负责站点配置、代理运营和模型调度。",
			Locale:    "zh-CN",
			Theme:     "light",
			CreatedAt: now,
			UpdatedAt: now,
		}
	}
	return UserProfileRecord{
		ID:        userID,
		Email:     "user@example.com",
		Mobile:    "13900000000",
		Nickname:  "创作用户",
		AvatarURL: "/generated-showcases/china-ecommerce-taobao-fashion-hero.png",
		Bio:       "专注电商、影楼与设计视觉创作。",
		Locale:    "zh-CN",
		Theme:     "light",
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func DefaultUserProfiles() []UserProfileRecord {
	return []UserProfileRecord{
		DefaultUserProfileForID(1),
		DefaultUserProfileForID(2),
	}
}

func DefaultWalletRecordForID(userID int64) WalletRecord {
	balance := 68.0
	if userID == 1 {
		balance = 128
	}
	return WalletRecord{
		UserID:        userID,
		Balance:       balance,
		FrozenBalance: 0,
		Currency:      "CNY",
		UpdatedAt:     time.Now(),
	}
}

func DefaultWalletRecords() []WalletRecord {
	return []WalletRecord{
		DefaultWalletRecordForID(1),
		DefaultWalletRecordForID(2),
	}
}

func DefaultAgentProfileForUser(userID int64) AgentProfileRecord {
	now := time.Now()
	agentID := int64(1)
	if userID != 2 {
		agentID = userID
	}
	return AgentProfileRecord{
		ID:                     agentID,
		UserID:                 userID,
		BrandName:              "高端视觉代理",
		Subdomain:              "premium-agent",
		CustomDomain:           "",
		WhitelabelEnabled:      true,
		CanViewCustomerImages:  false,
		CanViewCustomerPrompts: false,
		RetailMarkupRate:       0.18,
		MonthlyAgencyFee:       399,
		Status:                 "active",
		CreatedAt:              now,
		UpdatedAt:              now,
	}
}

func DefaultAgentProfiles() []AgentProfileRecord {
	return []AgentProfileRecord{DefaultAgentProfileForUser(2)}
}

func DefaultAgentCustomers() []AgentCustomerRecord {
	now := time.Now()
	return []AgentCustomerRecord{
		{ID: 1, AgentID: 1, UserID: 101, Nickname: "影楼客户 A", RechargeAmount: 880, TaskCount: 46, LastActiveAt: now.Add(-2 * time.Hour)},
		{ID: 2, AgentID: 1, UserID: 102, Nickname: "电商客户 B", RechargeAmount: 1260, TaskCount: 82, LastActiveAt: now.Add(-6 * time.Hour)},
	}
}

func (s *BusinessStateStore) GetUserProfile(userID int64) UserProfileRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return DefaultUserProfileForID(userID)
	}
	for _, item := range state.UserProfiles {
		if item.ID == userID {
			return item
		}
	}
	return DefaultUserProfileForID(userID)
}

func (s *BusinessStateStore) UpdateUserProfile(userID int64, req UpdateUserProfileRequest) UserProfileRecord {
	profile := DefaultUserProfileForID(userID)
	_ = s.stateStore.Update(func(state *RuntimeState) {
		for index, item := range state.UserProfiles {
			if item.ID != userID {
				continue
			}
			if req.Nickname != "" {
				item.Nickname = req.Nickname
			}
			if req.AvatarURL != "" {
				item.AvatarURL = req.AvatarURL
			}
			item.Bio = req.Bio
			if req.Locale != "" {
				item.Locale = req.Locale
			}
			if req.Theme != "" {
				item.Theme = req.Theme
			}
			item.UpdatedAt = time.Now()
			state.UserProfiles[index] = item
			profile = item
			return
		}
		if req.Nickname != "" {
			profile.Nickname = req.Nickname
		}
		if req.AvatarURL != "" {
			profile.AvatarURL = req.AvatarURL
		}
		profile.Bio = req.Bio
		if req.Locale != "" {
			profile.Locale = req.Locale
		}
		if req.Theme != "" {
			profile.Theme = req.Theme
		}
		profile.UpdatedAt = time.Now()
		state.UserProfiles = append(state.UserProfiles, profile)
	})
	return profile
}

func (s *BusinessStateStore) GetWallet(userID int64) WalletRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return DefaultWalletRecordForID(userID)
	}
	for _, item := range state.Wallets {
		if item.UserID == userID {
			return item
		}
	}
	return DefaultWalletRecordForID(userID)
}

func (s *BusinessStateStore) CreateRechargeOrder(userID int64, req CreateRechargeOrderRequest, billing BillingSettingsConfig) RechargeOrderRecord {
	billing = NormalizeBillingSettings(billing)
	if req.ProviderID == "" {
		req.ProviderID = "yipay"
	}
	if req.Amount <= 0 {
		req.Amount = billing.MinRechargeAmount
	}
	credits := scaleMoney(req.Amount, billing.CreditRatio) // 定点：金额×比率，整数分四舍五入，杜绝积分尾差
	if credits <= 0 {
		credits = req.Amount
	}
	for _, plan := range billing.RechargePlans {
		if plan.Enabled && plan.Amount == req.Amount {
			credits = plan.Credits
			break
		}
	}

	var order RechargeOrderRecord
	_ = s.stateStore.Update(func(state *RuntimeState) {
		order = RechargeOrderRecord{
			ID:         state.RechargeOrderNextID,
			UserID:     userID,
			OrderNo:    "LOCAL-RCH-" + time.Now().Format("20060102150405") + "-" + string(rune('A'+state.RechargeOrderNextID%26)),
			ProviderID: req.ProviderID,
			Amount:     req.Amount,
			Credits:    credits,
			Status:     "pending",
			PayURL:     "/billing",
			CreatedAt:  time.Now(),
		}
		state.RechargeOrderNextID++
		state.RechargeOrders = append([]RechargeOrderRecord{order}, state.RechargeOrders...)
	})
	return order
}

func (s *BusinessStateStore) FindRechargeOrder(orderNo string) (RechargeOrderRecord, bool) {
	state, err := s.stateStore.Load()
	if err != nil {
		return RechargeOrderRecord{}, false
	}
	orderNo = strings.TrimSpace(orderNo)
	for _, item := range state.RechargeOrders {
		if item.OrderNo == orderNo {
			return item, true
		}
	}
	return RechargeOrderRecord{}, false
}

func (s *BusinessStateStore) MarkRechargeOrderPaid(orderNo string, providerID string) (RechargeOrderRecord, bool, error) {
	return s.MarkRechargeOrderPaidWithCallback(orderNo, providerID, nil)
}

func (s *BusinessStateStore) MarkRechargeOrderPaidWithCallback(orderNo string, providerID string, callbackMetadata map[string]interface{}) (RechargeOrderRecord, bool, error) {
	var record RechargeOrderRecord
	found := false
	var transitionErr error
	updateErr := s.stateStore.Update(func(state *RuntimeState) {
		for index, item := range state.RechargeOrders {
			if item.OrderNo != orderNo {
				continue
			}
			if providerID != "" && item.ProviderID != providerID {
				continue
			}
			record = item
			found = true
			if item.Status == "paid" {
				return
			}
			if !canTransitionRechargeOrder(item.Status, "paid") {
				transitionErr = fmt.Errorf("订单当前为%s，不能通过沙箱回调改为已支付", orderStatusLabel(item.Status))
				return
			}
			paidAt := time.Now()
			item.Status = "paid"
			item.PaidAt = &paidAt
			item.FailReason = ""
			state.RechargeOrders[index] = item
			// 回调模式：真实支付与沙箱的审计字段（流水备注/回调记录/操作日志）必须区分，否则对账/反欺诈失真。
			isRealCallback := false
			if mode, _ := callbackMetadata["callback_mode"].(string); mode == "real" || mode == "production" {
				isRealCallback = true
			}
			remarkPrefix := "沙箱支付入账 "
			if isRealCallback {
				remarkPrefix = "支付入账 "
			}
			state.Wallets = creditWallet(state.Wallets, item.UserID, item.Credits)
			state.WalletTransactions = append([]WalletTransactionRecord{{
				ID:        state.WalletTxnNextID,
				UserID:    item.UserID,
				Type:      "recharge",
				RefType:   "order",
				RefID:     item.OrderNo,
				Amount:    item.Credits,
				Balance:   walletBalance(state.Wallets, item.UserID),
				Remark:    remarkPrefix + item.OrderNo,
				CreatedAt: paidAt,
			}}, state.WalletTransactions...)
			state.WalletTxnNextID++
			// 先并入回调元数据，再写入内部权威字段，确保 credits/amount 不会被回调内容覆盖（防对账被污染）。
			metadata := map[string]interface{}{}
			for key, value := range callbackMetadata {
				metadata[key] = value
			}
			metadata["credits"] = item.Credits
			metadata["amount"] = item.Amount
			verifiedFlag := true
			if v, ok := metadata["signature_verified"].(bool); ok {
				verifiedFlag = v
			}
			callbackMode := "sandbox"
			callbackActor := "payment-sandbox"
			callbackIP := "127.0.0.1"
			message := "沙箱回调验签占位通过，订单已入账。"
			if isRealCallback {
				callbackMode = "real"
				callbackActor = "payment-callback"
				if ip, _ := metadata["remote_ip"].(string); strings.TrimSpace(ip) != "" {
					callbackIP = strings.TrimSpace(ip)
				}
				message = "真实支付回调验签通过，订单已入账。"
			} else if verifiedFlag {
				message = "沙箱回调验签通过，订单已入账。"
			}
			state.PaymentCallbacks = append([]PaymentCallbackRecord{{
				ID:         state.PaymentCallbackNextID,
				OrderNo:    item.OrderNo,
				ProviderID: item.ProviderID,
				Mode:       callbackMode,
				Status:     "verified",
				Message:    message,
				Verified:   verifiedFlag,
				Metadata:   metadata,
				CreatedAt:  paidAt,
			}}, state.PaymentCallbacks...)
			state.PaymentCallbackNextID++
			state.OperationLogs = append([]OperationLogRecord{{
				ID:        nextOperationLogID(state.OperationLogs),
				Actor:     callbackActor,
				Action:    "订单支付成功 " + item.OrderNo,
				Module:    "支付回调",
				IP:        callbackIP,
				CreatedAt: paidAt,
			}}, state.OperationLogs...)
			record = item
			return
		}
	})
	// 关键：入账持久化失败绝不能被吞——否则会向支付渠道回 200(不再重推)却没真正落库，造成"渠道认为已付、积分丢失"。
	// 返回错误让回调处理拒绝 ACK，渠道稍后重推，由订单状态机幂等兜住。
	if updateErr != nil {
		log.Printf("[recharge] 订单 %s 入账持久化失败，拒绝 ACK 以触发渠道重推: %v", orderNo, updateErr)
		if transitionErr == nil {
			transitionErr = updateErr
		}
	}
	return record, found, transitionErr
}

func (s *BusinessStateStore) AdjustRechargeOrder(orderNo string, status string, reason string, actor string, ip string) (RechargeOrderRecord, bool, error) {
	orderNo = strings.TrimSpace(orderNo)
	status = normalizeOrderStatus(status)
	if orderNo == "" {
		return RechargeOrderRecord{}, false, fmt.Errorf("订单号不能为空")
	}
	if status == "" {
		return RechargeOrderRecord{}, false, fmt.Errorf("订单状态不正确")
	}
	if reason == "" {
		reason = "管理员手动修正"
	}
	if actor == "" {
		actor = "管理员"
	}
	if ip == "" {
		ip = "127.0.0.1"
	}

	var record RechargeOrderRecord
	found := false
	var transitionErr error
	_ = s.stateStore.Update(func(state *RuntimeState) {
		for index, item := range state.RechargeOrders {
			if item.OrderNo != orderNo {
				continue
			}
			now := time.Now()
			previous := item.Status
			if previous == status {
				record = item
				found = true
				return
			}
			if !canTransitionRechargeOrder(previous, status) {
				record = item
				found = true
				transitionErr = fmt.Errorf("订单不能从%s改为%s", orderStatusLabel(previous), orderStatusLabel(status))
				return
			}
			if status == "refunded" && item.PaidAt == nil {
				record = item
				found = true
				transitionErr = fmt.Errorf("未支付订单不能退款")
				return
			}
			item.Status = status
			item.FailReason = reason
			switch status {
			case "paid":
				if item.PaidAt == nil {
					item.PaidAt = &now
					state.Wallets = creditWallet(state.Wallets, item.UserID, item.Credits)
					state.WalletTransactions = append([]WalletTransactionRecord{{
						ID:        state.WalletTxnNextID,
						UserID:    item.UserID,
						Type:      "recharge",
						RefType:   "order",
						RefID:     item.OrderNo,
						Amount:    item.Credits,
						Balance:   walletBalance(state.Wallets, item.UserID),
						Remark:    "管理员确认入账 " + item.OrderNo,
						CreatedAt: now,
					}}, state.WalletTransactions...)
					state.WalletTxnNextID++
				}
			case "closed", "canceled":
				item.ClosedAt = &now
			case "refunded":
				if item.RefundedAt == nil {
					item.RefundedAt = &now
					state.Wallets = debitWallet(state.Wallets, item.UserID, item.Credits)
					state.WalletTransactions = append([]WalletTransactionRecord{{
						ID:        state.WalletTxnNextID,
						UserID:    item.UserID,
						Type:      "refund",
						RefType:   "order",
						RefID:     item.OrderNo,
						Amount:    -item.Credits,
						Balance:   walletBalance(state.Wallets, item.UserID),
						Remark:    "管理员退款扣回 " + item.OrderNo,
						CreatedAt: now,
					}}, state.WalletTransactions...)
					state.WalletTxnNextID++

					// 分销返佣回收：订单退款 → 把该订单产生的已结算佣金置为 reversed，
					// 受益人可提现余额据此实时下降（AffiliateOverview/CreateWithdraw 仅计 settled），
					// 杜绝「充值→返佣→退款→提现」套利。已提现部分计平台损失，由本日志人工核对。
					reversedCount := 0
					for i := range state.AffiliateRecords {
						if state.AffiliateRecords[i].RefOrder == item.OrderNo && state.AffiliateRecords[i].Status == "settled" {
							state.AffiliateRecords[i].Status = "reversed"
							reversedCount++
						}
					}
					if reversedCount > 0 {
						state.OperationLogs = append([]OperationLogRecord{{
							ID:        nextOperationLogID(state.OperationLogs),
							Actor:     actor,
							Action:    fmt.Sprintf("订单 %s 退款，回收分销佣金 %d 笔", item.OrderNo, reversedCount),
							Module:    "分销提现",
							IP:        ip,
							CreatedAt: now,
						}}, state.OperationLogs...)
					}
				}
			}
			state.RechargeOrders[index] = item
			state.OperationLogs = append([]OperationLogRecord{{
				ID:        nextOperationLogID(state.OperationLogs),
				Actor:     actor,
				Action:    fmt.Sprintf("修正订单 %s：%s -> %s", item.OrderNo, previous, status),
				Module:    "订单异常",
				IP:        ip,
				CreatedAt: now,
			}}, state.OperationLogs...)
			record = item
			found = true
			return
		}
	})
	return record, found, transitionErr
}

func (s *BusinessStateStore) ListRechargeOrders(userID int64) []RechargeOrderRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return []RechargeOrderRecord{}
	}
	result := make([]RechargeOrderRecord, 0)
	for _, order := range state.RechargeOrders {
		if order.UserID == userID {
			result = append(result, order)
		}
	}
	return result
}

func (s *BusinessStateStore) ListAllRechargeOrders() []RechargeOrderRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return []RechargeOrderRecord{}
	}
	return state.RechargeOrders
}

func (s *BusinessStateStore) ListAllWalletTransactions(limit int) []WalletTransactionRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return []WalletTransactionRecord{}
	}
	if limit <= 0 || len(state.WalletTransactions) <= limit {
		return state.WalletTransactions
	}
	return state.WalletTransactions[:limit]
}

func (s *BusinessStateStore) ListPaymentCallbacks(limit int) []PaymentCallbackRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return []PaymentCallbackRecord{}
	}
	if limit <= 0 || len(state.PaymentCallbacks) <= limit {
		return state.PaymentCallbacks
	}
	return state.PaymentCallbacks[:limit]
}

func (s *BusinessStateStore) ListModelCalls(limit int) []ModelCallRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return []ModelCallRecord{}
	}
	if limit <= 0 || len(state.ModelCalls) <= limit {
		return state.ModelCalls
	}
	return state.ModelCalls[:limit]
}

func (s *BusinessStateStore) ListNotifications(limit int) []NotificationRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return []NotificationRecord{}
	}
	if limit <= 0 || len(state.Notifications) <= limit {
		return state.Notifications
	}
	return state.Notifications[:limit]
}

func creditWallet(wallets []WalletRecord, userID int64, amount float64) []WalletRecord {
	now := time.Now()
	for index, item := range wallets {
		if item.UserID == userID {
			item.Balance = addMoney(item.Balance, amount) // 定点：余额规整到分，杜绝累积尾差
			item.UpdatedAt = now
			wallets[index] = item
			return wallets
		}
	}
	return append(wallets, WalletRecord{UserID: userID, Balance: roundMoney(amount), Currency: "CNY", UpdatedAt: now})
}

func debitWallet(wallets []WalletRecord, userID int64, amount float64) []WalletRecord {
	if amount < 0 {
		amount = -amount
	}
	now := time.Now()
	for index, item := range wallets {
		if item.UserID == userID {
			before := item.Balance
			item.Balance = subMoney(item.Balance, amount) // 定点：余额规整到分
			if item.Balance < 0 {
				// 账本告警：余额不足被钳零，但对应流水仍记完整负额 → 逐笔流水累加 ≠ 钱包 Balance。
				// 仅 admin 退款/超扣等特定时序可达；记录以便对账发现（不改对外扣减行为）。
				log.Printf("[wallet] debit clamp: userID=%d balanceBefore=%.2f debitAmount=%.2f clamped=%.2f (ledger drift)", userID, before, amount, -item.Balance)
				item.Balance = 0
			}
			item.UpdatedAt = now
			wallets[index] = item
			return wallets
		}
	}
	return append(wallets, WalletRecord{UserID: userID, Balance: 0, Currency: "CNY", UpdatedAt: now})
}

func walletBalance(wallets []WalletRecord, userID int64) float64 {
	for _, item := range wallets {
		if item.UserID == userID {
			return item.Balance
		}
	}
	return 0
}

func normalizeOrderStatus(value string) string {
	switch strings.TrimSpace(value) {
	case "pending", "paid", "failed", "closed", "canceled", "refunded", "exception":
		return strings.TrimSpace(value)
	default:
		return ""
	}
}

func canTransitionRechargeOrder(from string, to string) bool {
	from = normalizeOrderStatus(from)
	to = normalizeOrderStatus(to)
	if from == "" || to == "" {
		return false
	}
	if from == to {
		return true
	}
	switch from {
	case "pending":
		return to == "paid" || to == "closed" || to == "canceled" || to == "failed" || to == "exception"
	case "paid":
		return to == "refunded" || to == "exception"
	case "failed":
		return to == "closed" || to == "exception"
	case "exception":
		return to == "closed" || to == "refunded"
	default:
		return false
	}
}

func orderStatusLabel(status string) string {
	switch status {
	case "pending":
		return "待支付"
	case "paid":
		return "已支付"
	case "failed":
		return "失败"
	case "closed":
		return "已关闭"
	case "canceled":
		return "已取消"
	case "refunded":
		return "已退款"
	case "exception":
		return "异常"
	default:
		if status == "" {
			return "未知"
		}
		return status
	}
}

func (s *BusinessStateStore) GetAgentProfile(userID int64) AgentProfileRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return DefaultAgentProfileForUser(userID)
	}
	for _, item := range state.AgentProfiles {
		if item.UserID == userID {
			return item
		}
	}
	return DefaultAgentProfileForUser(userID)
}

func (s *BusinessStateStore) UpdateAgentProfile(userID int64, req UpdateAgentProfileRequest, settings AgentSettingsConfig) AgentProfileRecord {
	agent := DefaultAgentProfileForUser(userID)
	_ = s.stateStore.Update(func(state *RuntimeState) {
		for index, item := range state.AgentProfiles {
			if item.UserID != userID {
				continue
			}
			if req.BrandName != "" {
				item.BrandName = req.BrandName
			}
			if req.Subdomain != "" {
				item.Subdomain = req.Subdomain
			}
			if settings.CustomDomainEnabled {
				item.CustomDomain = req.CustomDomain
			}
			if settings.WhitelabelEnabled {
				item.WhitelabelEnabled = req.WhitelabelEnabled
			}
			if settings.AgentPricingEnabled {
				item.RetailMarkupRate = req.RetailMarkupRate
			}
			item.UpdatedAt = time.Now()
			state.AgentProfiles[index] = item
			agent = item
			return
		}
		if req.BrandName != "" {
			agent.BrandName = req.BrandName
		}
		if req.Subdomain != "" {
			agent.Subdomain = req.Subdomain
		}
		if settings.CustomDomainEnabled {
			agent.CustomDomain = req.CustomDomain
		}
		if settings.WhitelabelEnabled {
			agent.WhitelabelEnabled = req.WhitelabelEnabled
		}
		if settings.AgentPricingEnabled {
			agent.RetailMarkupRate = req.RetailMarkupRate
		}
		agent.UpdatedAt = time.Now()
		state.AgentProfiles = append(state.AgentProfiles, agent)
	})
	return agent
}

func (s *BusinessStateStore) ListAgentCustomers(agentID int64) []AgentCustomerRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return []AgentCustomerRecord{}
	}
	result := make([]AgentCustomerRecord, 0)
	for _, item := range state.AgentCustomers {
		if item.AgentID == agentID {
			result = append(result, item)
		}
	}
	return result
}

func DefaultExternalKeys() []ExternalKeyRecord {
	now := time.Now()
	return []ExternalKeyRecord{
		{ID: 1, UserID: 2, Provider: "external-gateway", Name: "外部接口密钥", MaskedKey: "sk-****-demo", BaseURL: "https://api.example.com/v1", Status: "unchecked", LastCheckedAt: now.Add(-1 * time.Hour), CreatedAt: now.Add(-24 * time.Hour), UpdatedAt: now.Add(-1 * time.Hour)},
	}
}

// DefaultAffiliateRecords 返回空：佣金必须由真实推荐充值入账（CreditReferralCommission），
// 不再注入演示数据，避免假佣金变成真实可提现余额。
func DefaultAffiliateRecords() []AffiliateRecord {
	return []AffiliateRecord{}
}

func DefaultWithdraws() []WithdrawRecord {
	return []WithdrawRecord{}
}

func DefaultAgentDomains() []AgentDomainRecord {
	now := time.Now()
	return []AgentDomainRecord{
		{ID: 1, AgentID: 1, Domain: "premium-agent.brand-domain.cn", Type: "platform-subdomain", Status: "active", VerifyTXT: "image-site-agent-1", CreatedAt: now.Add(-48 * time.Hour)},
	}
}

func DefaultAgentApplications() []AgentApplicationRecord {
	return []AgentApplicationRecord{}
}

func DefaultAgentPromoAssets() []AgentPromoAssetRecord {
	now := time.Now()
	return []AgentPromoAssetRecord{
		{ID: 1, AgentID: 1, Eyebrow: "ECOMMERCE", Title: "电商主图", Text: "一句话生成中国电商主图，先出预览，再做高清精修。", AssetType: "copy", ImageURL: "/generated-showcases/china-ecommerce-product-hero.png", DownloadURL: "/generated-showcases/china-ecommerce-product-hero.png", Clicks: 168, Downloads: 24, CreatedAt: now.Add(-72 * time.Hour)},
		{ID: 2, AgentID: 1, Eyebrow: "PHOTO", Title: "影楼修复", Text: "老照片修复、婚纱样片和证件照质感优化，一站完成。", AssetType: "poster", ImageURL: "/generated-showcases/china-studio-old-photo-restoration-hero.png", DownloadURL: "/generated-showcases/china-studio-old-photo-restoration-hero.png", Clicks: 92, Downloads: 19, CreatedAt: now.Add(-70 * time.Hour)},
		{ID: 3, AgentID: 1, Eyebrow: "LOCAL", Title: "本地商家", Text: "活动海报、门店宣传图和朋友圈配图，适合本地营销。", AssetType: "copy", ImageURL: "/generated-showcases/china-brand-shopping-festival-hero.png", DownloadURL: "/generated-showcases/china-brand-shopping-festival-hero.png", Clicks: 76, Downloads: 11, CreatedAt: now.Add(-68 * time.Hour)},
		{ID: 4, AgentID: 1, Eyebrow: "INTERIOR", Title: "空间概念", Text: "装修、民宿、展厅和商业空间快速生成概念图。", AssetType: "poster", ImageURL: "/generated-showcases/china-interior-living-room-hero.png", DownloadURL: "/generated-showcases/china-interior-living-room-hero.png", Clicks: 54, Downloads: 8, CreatedAt: now.Add(-66 * time.Hour)},
		{ID: 5, AgentID: 1, Eyebrow: "AGENT", Title: "代理招募", Text: "开通白标站点，管理客户和返佣，适合本地行业服务商。", AssetType: "copy", ImageURL: "/brand/pixel-workshop-logo-dark.png", DownloadURL: "/brand/pixel-workshop-logo-dark.png", Clicks: 43, Downloads: 6, CreatedAt: now.Add(-64 * time.Hour)},
		{ID: 6, AgentID: 1, Eyebrow: "CASE", Title: "案例引导", Text: "先看案例，再进入工作台复用场景与参数。", AssetType: "copy", ImageURL: "/generated-showcases/china-brand-skincare-kv-hero.png", DownloadURL: "/generated-showcases/china-brand-skincare-kv-hero.png", Clicks: 118, Downloads: 17, CreatedAt: now.Add(-62 * time.Hour)},
	}
}

func DefaultAgentInviteChannels() []AgentInviteChannelRecord {
	now := time.Now()
	return []AgentInviteChannelRecord{
		{ID: 1, AgentID: 1, Name: "微信私域", Source: "wechat", InviteURL: "https://brand-domain.cn/?invite=LUX1001&ch=wechat", QRCodeURL: "/api/agent/invites/qrcode?source=wechat", Clicks: 128, Registered: 8, CreatedAt: now.Add(-36 * time.Hour)},
		{ID: 2, AgentID: 1, Name: "代理落地页", Source: "landing", InviteURL: "https://brand-domain.cn/?invite=LUX1001&ch=landing", QRCodeURL: "/api/agent/invites/qrcode?source=landing", Clicks: 76, Registered: 3, CreatedAt: now.Add(-24 * time.Hour)},
		{ID: 3, AgentID: 1, Name: "客户转介绍", Source: "referral", InviteURL: "https://brand-domain.cn/?invite=LUX1001&ch=referral", QRCodeURL: "/api/agent/invites/qrcode?source=referral", Clicks: 42, Registered: 2, CreatedAt: now.Add(-12 * time.Hour)},
	}
}

func DefaultMFASettings() []MFASettingsRecord {
	return []MFASettingsRecord{
		{UserID: 1, Enabled: false, Method: "totp", Status: "not_enabled", SecretMasked: "px-****-1001", BackupCodesCreated: false, UpdatedAt: time.Now().Add(-24 * time.Hour)},
	}
}

func DefaultRoles() []RoleRecord {
	now := time.Now()
	return []RoleRecord{
		{ID: 1, Key: "root", Name: "总管理员", Description: "拥有站点、模型、支付、代理和风控全部权限。", Permissions: []string{"site:write", "model:write", "payment:write", "agent:write", "risk:write", "role:write"}, Editable: false, UpdatedAt: now.Add(-48 * time.Hour)},
		{ID: 2, Key: "ops", Name: "运营人员", Description: "负责模板、行业、案例和基础数据运营。", Permissions: []string{"template:write", "showcase:write", "analytics:read"}, Editable: true, UpdatedAt: now.Add(-36 * time.Hour)},
		{ID: 3, Key: "agent", Name: "代理商", Description: "管理自己的客户、域名、邀请和返佣。", Permissions: []string{"customer:read", "invite:write", "commission:read"}, Editable: true, UpdatedAt: now.Add(-24 * time.Hour)},
		{ID: 4, Key: "user", Name: "普通用户", Description: "使用工作台、生图、充值和作品管理。", Permissions: []string{"workspace:write", "order:read", "work:write"}, Editable: true, UpdatedAt: now.Add(-12 * time.Hour)},
	}
}

func DefaultOperationLogs() []OperationLogRecord {
	now := time.Now()
	return []OperationLogRecord{
		{ID: 1, Actor: "平台管理员", Action: "刷新模型路由配置", Module: "模型调度", IP: "127.0.0.1", CreatedAt: now.Add(-20 * time.Minute)},
		{ID: 2, Actor: "平台管理员", Action: "创建本地备份", Module: "备份中心", IP: "127.0.0.1", CreatedAt: now.Add(-2 * time.Hour)},
	}
}

func DefaultPromptTemplates() []PromptTemplateRecord {
	now := time.Now()
	return []PromptTemplateRecord{
		{ID: 1, Title: "中国影楼婚纱样片", SceneCode: "photo_studio", Category: "商业样片", Prompt: "中国影楼婚纱样片，香槟色柔光，真实皮肤质感，婚纱材质清晰，适合影楼套餐页与客片展示。", Tags: []string{"影楼", "婚纱", "柔光"}, Enabled: true, Version: "v1", CreatedAt: now.Add(-72 * time.Hour)},
		{ID: 2, Title: "淘宝服饰鞋包主图", SceneCode: "ecommerce", Category: "商品主图", Prompt: "面向淘宝、天猫和京东的服饰鞋包主图，中国模特，干净棚拍，柔和阴影，突出商品质感、穿搭卖点和点击率。", Tags: []string{"电商", "淘宝", "服饰"}, Enabled: true, Version: "v1", CreatedAt: now.Add(-70 * time.Hour)},
		{ID: 3, Title: "中国改善型客厅提案", SceneCode: "interior_design", Category: "空间提案", Prompt: "中国改善型三居客厅效果图，石材、胡桃木、收纳柜、柔和自然光，真实空间层次，适合装修方案沟通。", Tags: []string{"装修", "室内", "效果图"}, Enabled: true, Version: "v1", CreatedAt: now.Add(-68 * time.Hour)},
	}
}

func DefaultMediaAssets() []MediaAssetRecord {
	now := time.Now()
	return []MediaAssetRecord{
		{ID: 1, UserID: 1, Name: "淘宝服饰主图素材", URL: "/generated-showcases/china-ecommerce-taobao-fashion-hero.png", ContentType: "image/png", SizeBytes: 920000, SceneCode: "ecommerce", Purpose: "upscale", Width: 1536, Height: 1024, CreatedAt: now.Add(-18 * time.Hour)},
		{ID: 2, UserID: 1, Name: "影楼旧照修复样片", URL: "/generated-showcases/china-studio-old-photo-restoration-hero.png", ContentType: "image/png", SizeBytes: 1180000, SceneCode: "photo_studio", Purpose: "restore", Width: 1536, Height: 1024, CreatedAt: now.Add(-10 * time.Hour)},
	}
}

func DefaultWalletTransactions() []WalletTransactionRecord {
	now := time.Now()
	return []WalletTransactionRecord{
		{ID: 1, UserID: 1, Type: "recharge", Amount: 128, Balance: 128, Remark: "初始化体验额度", CreatedAt: now.Add(-24 * time.Hour)},
	}
}

func (s *BusinessStateStore) ListExternalKeys(userID int64) []ExternalKeyRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return []ExternalKeyRecord{}
	}
	result := make([]ExternalKeyRecord, 0)
	for _, item := range state.ExternalKeys {
		if item.UserID == userID {
			result = append(result, item)
		}
	}
	return result
}

func (s *BusinessStateStore) ListMediaAssets(userID int64) []MediaAssetRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return []MediaAssetRecord{}
	}
	result := make([]MediaAssetRecord, 0)
	for _, item := range state.MediaAssets {
		if item.UserID == userID {
			result = append(result, item)
		}
	}
	return result
}

func (s *BusinessStateStore) CreateMediaAsset(userID int64, req CreateMediaAssetRequest) MediaAssetRecord {
	now := time.Now()
	if req.Name == "" {
		req.Name = "上传素材"
	}
	if req.ContentType == "" {
		req.ContentType = "image/png"
	}
	if req.Purpose == "" {
		req.Purpose = "reference"
	}
	if req.URL == "" {
		req.URL = "/generated-showcases/china-ecommerce-taobao-fashion-hero.png"
	}
	if req.Width == 0 {
		req.Width = 1536
	}
	if req.Height == 0 {
		req.Height = 1024
	}

	var record MediaAssetRecord
	_ = s.stateStore.Update(func(state *RuntimeState) {
		record = MediaAssetRecord{
			ID:          state.MediaAssetNextID,
			UserID:      userID,
			Name:        req.Name,
			URL:         req.URL,
			ContentType: req.ContentType,
			SizeBytes:   req.SizeBytes,
			SceneCode:   req.SceneCode,
			Purpose:     req.Purpose,
			Width:       req.Width,
			Height:      req.Height,
			CreatedAt:   now,
		}
		state.MediaAssetNextID++
		state.MediaAssets = append([]MediaAssetRecord{record}, state.MediaAssets...)
	})
	return record
}

func (s *BusinessStateStore) ListWalletTransactions(userID int64) []WalletTransactionRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return []WalletTransactionRecord{}
	}
	result := make([]WalletTransactionRecord, 0)
	for _, item := range state.WalletTransactions {
		if item.UserID == userID {
			result = append(result, item)
		}
	}
	return result
}

func (s *BusinessStateStore) CreateExternalKey(userID int64, req UpsertExternalKeyRequest) ExternalKeyRecord {
	now := time.Now()
	if req.Provider == "" {
		req.Provider = "external-gateway"
	}
	if req.Name == "" {
		req.Name = "外部接口密钥"
	}
	var record ExternalKeyRecord
	_ = s.stateStore.Update(func(state *RuntimeState) {
		record = ExternalKeyRecord{
			ID:            state.ExternalKeyNextID,
			UserID:        userID,
			Provider:      req.Provider,
			Name:          req.Name,
			MaskedKey:     maskAPIKey(req.APIKey),
			BaseURL:       req.BaseURL,
			Status:        "saved",
			LastCheckedAt: time.Time{},
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		state.ExternalKeyNextID++
		state.ExternalKeys = append([]ExternalKeyRecord{record}, state.ExternalKeys...)
	})
	return record
}

func (s *BusinessStateStore) UpdateExternalKey(userID int64, id int64, req UpsertExternalKeyRequest) (ExternalKeyRecord, bool) {
	var record ExternalKeyRecord
	found := false
	_ = s.stateStore.Update(func(state *RuntimeState) {
		for index, item := range state.ExternalKeys {
			if item.ID != id || item.UserID != userID {
				continue
			}
			if req.Provider != "" {
				item.Provider = req.Provider
			}
			if req.Name != "" {
				item.Name = req.Name
			}
			if req.APIKey != "" {
				item.MaskedKey = maskAPIKey(req.APIKey)
				item.Status = "saved"
			}
			if req.BaseURL != "" {
				item.BaseURL = req.BaseURL
			}
			item.UpdatedAt = time.Now()
			state.ExternalKeys[index] = item
			record = item
			found = true
			return
		}
	})
	return record, found
}

func (s *BusinessStateStore) CheckExternalKey(userID int64, id int64) (ExternalKeyRecord, bool) {
	var record ExternalKeyRecord
	found := false
	_ = s.stateStore.Update(func(state *RuntimeState) {
		for index, item := range state.ExternalKeys {
			if item.ID == id && item.UserID == userID {
				item.Status = "checked"
				item.LastCheckedAt = time.Now()
				item.UpdatedAt = time.Now()
				state.ExternalKeys[index] = item
				record = item
				found = true
				return
			}
		}
	})
	return record, found
}

func (s *BusinessStateStore) DeleteExternalKey(userID int64, id int64) bool {
	deleted := false
	_ = s.stateStore.Update(func(state *RuntimeState) {
		next := make([]ExternalKeyRecord, 0, len(state.ExternalKeys))
		for _, item := range state.ExternalKeys {
			if item.ID == id && item.UserID == userID {
				deleted = true
				continue
			}
			next = append(next, item)
		}
		state.ExternalKeys = next
	})
	return deleted
}

func (s *BusinessStateStore) ListWorks(userID int64) []WorkRecord {
	// 单一真相源：任务从仓库取（PG=app_tasks），不再读 PG 下恒空的 state.Tasks。
	return s.ListWorksFromTasks(userID, s.tasksSnapshot())
}

func (s *BusinessStateStore) ListWorksFromTasks(userID int64, tasks []TaskRecord) []WorkRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return BuildWorksFromTasks(userID, tasks, map[string]bool{})
	}
	return BuildWorksFromTasks(userID, tasks, state.FavoriteTaskIDs)
}

func (s *BusinessStateStore) ListFavoriteWorks(userID int64) []WorkRecord {
	works := s.ListWorks(userID)
	result := make([]WorkRecord, 0)
	for _, item := range works {
		if item.Favorited {
			result = append(result, item)
		}
	}
	return result
}

// ListCustomerWorks 返回某代理(agentID=代理档案 ID)名下所有客户的作品（单一真相源：任务从仓库取）。
// includePrompts=false 时清空 Prompt——落实 AllowAgentViewCustomerPrompts 隐私开关，避免无条件下发客户提示词。
func (s *BusinessStateStore) ListCustomerWorks(agentID int64, includePrompts bool) []WorkRecord {
	customers := s.ListAgentCustomers(agentID)
	custSet := make(map[int64]bool, len(customers))
	for _, c := range customers {
		if c.UserID > 0 {
			custSet[c.UserID] = true
		}
	}
	if len(custSet) == 0 {
		return []WorkRecord{}
	}
	tasks := s.tasksSnapshot()
	result := make([]WorkRecord, 0)
	for _, task := range tasks {
		if !custSet[task.UserID] {
			continue
		}
		for _, w := range BuildWorksFromTasks(task.UserID, []TaskRecord{task}, map[string]bool{}) {
			if !includePrompts {
				w.Prompt = "" // 隐私：未开启「代理可见客户提示词」时不下发
			}
			result = append(result, w)
		}
	}
	return result
}

func (s *BusinessStateStore) ToggleWorkFavorite(userID int64, taskID int64) (WorkRecord, bool) {
	// 单一真相源：先在临界区外取任务快照（避免 TaskStore↔stateStore 反向加锁），再走带 tasks 的实现。
	return s.ToggleWorkFavoriteFromTasks(userID, taskID, s.tasksSnapshot())
}

func (s *BusinessStateStore) ToggleWorkFavoriteFromTasks(userID int64, taskID int64, tasks []TaskRecord) (WorkRecord, bool) {
	var selected WorkRecord
	found := false
	_ = s.stateStore.Update(func(state *RuntimeState) {
		favorites := ensureFavoriteTaskMap(state.FavoriteTaskIDs)
		key := taskFavoriteKey(userID, taskID)
		favorites[key] = !favorites[key]
		state.FavoriteTaskIDs = favorites
		for _, work := range BuildWorksFromTasks(userID, tasks, state.FavoriteTaskIDs) {
			if work.TaskID == taskID {
				selected = work
				found = true
				return
			}
		}
	})
	return selected, found
}

func BuildWorksFromTasks(userID int64, tasks []TaskRecord, favoriteTaskIDs map[string]bool) []WorkRecord {
	favorites := ensureFavoriteTaskMap(favoriteTaskIDs)
	result := make([]WorkRecord, 0)
	for _, task := range tasks {
		if task.Status != "succeeded" {
			continue
		}
		if userID > 0 && task.UserID > 0 && task.UserID != userID {
			continue
		}
		imageURL := firstTaskImageURL(task)
		if imageURL == "" {
			continue
		}
		result = append(result, WorkRecord{
			ID:         task.ID,
			UserID:     userID,
			TaskID:     task.ID,
			Title:      taskTypeTitle(task.TaskType),
			SceneCode:  metadataString(task.Metadata, "scene_code"),
			ImageURL:   imageURL,
			Prompt:     task.Prompt,
			Resolution: task.Resolution,
			ModelName:  "", // 不暴露后端模型代号（白标）；前端回退通用「商业视觉模型」
			Favorited:  favorites[taskFavoriteKey(userID, task.ID)],
			Published:  false,
			Metadata:   sanitizeMetadataForUser(task.Metadata),
			CreatedAt:  task.CreatedAt,
		})
	}
	return result
}

func (s *BusinessStateStore) AffiliateOverview(userID int64, settings CommissionSettingsConfig) AffiliateOverviewRecord {
	state, _ := s.stateStore.Load()
	// 定点累加（分级整数）：避免逐笔 float 累加的二进制尾差，保证 Σ 与对账自洽。
	var pendingFen, settledFen int64
	for _, item := range state.AffiliateRecords {
		if item.UserID != userID {
			continue
		}
		if item.Status == "settled" {
			settledFen += yuanToFen(item.Commission)
		} else {
			pendingFen += yuanToFen(item.Commission)
		}
	}
	// 已占用余额 = 未被驳回的提现（pending/approved/paid 都计入），可提现 = 已结算 − 已占用。
	var committedFen int64
	for _, w := range state.Withdraws {
		if w.UserID == userID && w.Status != "rejected" {
			committedFen += yuanToFen(w.Amount)
		}
	}
	withdrawableFen := settledFen - committedFen
	if withdrawableFen < 0 {
		withdrawableFen = 0
	}
	pending, settled, withdrawable := fenToYuan(pendingFen), fenToYuan(settledFen), fenToYuan(withdrawableFen)
	invited := 0
	for _, u := range state.AuthUsers {
		if u.InvitedBy == userID {
			invited++
		}
	}
	code := inviteCodeForUser(userID)
	return AffiliateOverviewRecord{
		InviteCode:         code,
		InviteURL:          affiliateInviteURL(code),
		Level1Rate:         settings.Level1Rate,
		Level2Rate:         settings.Level2Rate,
		PendingAmount:      pending,
		SettledAmount:      settled,
		WithdrawableAmount: withdrawable,
		InvitedUsers:       invited,
	}
}

func (s *BusinessStateStore) ListAffiliateRecords(userID int64) []AffiliateRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return []AffiliateRecord{}
	}
	result := make([]AffiliateRecord, 0)
	for _, item := range state.AffiliateRecords {
		if item.UserID == userID {
			result = append(result, item)
		}
	}
	return result
}

// CreateWithdraw 发起提现：强制校验「可提现余额（已结算佣金 − 未驳回提现）」，金额>0、账户非空，
// 并在进程锁内原子扣减（杜绝凭空提款与并发双提现）。归属由调用方传入的 userID 决定（防越权他人余额）。
func (s *BusinessStateStore) CreateWithdraw(userID int64, req CreateWithdrawRequest) (WithdrawRecord, error) {
	if userID <= 0 {
		return WithdrawRecord{}, fmt.Errorf("未登录")
	}
	if req.Amount <= 0 {
		return WithdrawRecord{}, fmt.Errorf("提现金额必须大于 0")
	}
	account := strings.TrimSpace(req.Account)
	if account == "" {
		return WithdrawRecord{}, fmt.Errorf("请填写收款账户")
	}
	var record WithdrawRecord
	var bizErr error
	_ = s.stateStore.Update(func(state *RuntimeState) {
		// 定点（分级整数）：可提现 = 已结算 − 未驳回提现；比较用整数分，免 1e-6 epsilon hack。
		var settledFen int64
		for _, item := range state.AffiliateRecords {
			if item.UserID == userID && item.Status == "settled" {
				settledFen += yuanToFen(item.Commission)
			}
		}
		var committedFen int64
		for _, w := range state.Withdraws {
			if w.UserID == userID && w.Status != "rejected" {
				committedFen += yuanToFen(w.Amount)
			}
		}
		withdrawableFen := settledFen - committedFen
		if yuanToFen(req.Amount) > withdrawableFen {
			shown := withdrawableFen
			if shown < 0 {
				shown = 0
			}
			bizErr = fmt.Errorf("可提现余额不足（当前可提现 %.2f）", fenToYuan(shown))
			return
		}
		record = WithdrawRecord{
			ID:        state.WithdrawNextID,
			UserID:    userID,
			Amount:    roundMoney(req.Amount), // 存储值规整到分,与 yuanToFen 校验口径一致,杜绝脏小数/<0.005 边界蹭取
			Account:   account,
			Status:    "pending",
			CreatedAt: time.Now(),
		}
		state.WithdrawNextID++
		state.Withdraws = append([]WithdrawRecord{record}, state.Withdraws...)
	})
	if bizErr != nil {
		return WithdrawRecord{}, bizErr
	}
	return record, nil
}

func (s *BusinessStateStore) ListAgentApplications(userID int64) []AgentApplicationRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return []AgentApplicationRecord{}
	}
	result := make([]AgentApplicationRecord, 0)
	for _, item := range state.AgentApplications {
		if userID == 0 || item.UserID == userID {
			result = append(result, item)
		}
	}
	return result
}

func (s *BusinessStateStore) CreateAgentApplication(userID int64, req CreateAgentApplicationRequest) AgentApplicationRecord {
	if req.Industry == "" {
		req.Industry = "photo_studio"
	}
	var record AgentApplicationRecord
	_ = s.stateStore.Update(func(state *RuntimeState) {
		now := time.Now()
		record = AgentApplicationRecord{
			ID:        state.AgentApplicationNextID,
			UserID:    userID,
			BrandName: req.BrandName,
			Industry:  req.Industry,
			Contact:   req.Contact,
			Plan:      req.Plan,
			Status:    "pending",
			CreatedAt: now,
			UpdatedAt: now,
		}
		state.AgentApplicationNextID++
		state.AgentApplications = append([]AgentApplicationRecord{record}, state.AgentApplications...)
		state.OperationLogs = append([]OperationLogRecord{{
			ID:        nextOperationLogID(state.OperationLogs),
			Actor:     "用户",
			Action:    "提交代理申请 " + req.BrandName,
			Module:    "代理申请",
			IP:        "127.0.0.1",
			CreatedAt: now,
		}}, state.OperationLogs...)
	})
	return record
}

func (s *BusinessStateStore) ReviewAgentApplication(id int64, req ReviewAgentApplicationRequest, reviewer string) (AgentApplicationRecord, bool) {
	if req.Status == "" {
		req.Status = "approved"
	}
	var record AgentApplicationRecord
	found := false
	_ = s.stateStore.Update(func(state *RuntimeState) {
		for index, item := range state.AgentApplications {
			if item.ID != id {
				continue
			}
			item.Status = req.Status
			item.ReviewNote = req.ReviewNote
			item.Reviewer = reviewer
			item.UpdatedAt = time.Now()
			state.AgentApplications[index] = item
			if req.Status == "approved" {
				state.AgentProfiles = upsertAgentProfileFromApplication(state.AgentProfiles, item)
			}
			state.OperationLogs = append([]OperationLogRecord{{
				ID:        nextOperationLogID(state.OperationLogs),
				Actor:     reviewer,
				Action:    "审核代理申请 " + item.BrandName + "：" + req.Status,
				Module:    "代理申请",
				IP:        "127.0.0.1",
				CreatedAt: time.Now(),
			}}, state.OperationLogs...)
			record = item
			found = true
			return
		}
	})
	return record, found
}

func upsertAgentProfileFromApplication(items []AgentProfileRecord, app AgentApplicationRecord) []AgentProfileRecord {
	now := time.Now()
	for index, item := range items {
		if item.UserID == app.UserID {
			if app.BrandName != "" {
				item.BrandName = app.BrandName
			}
			item.Status = "active"
			item.UpdatedAt = now
			items[index] = item
			return items
		}
	}
	return append(items, AgentProfileRecord{
		ID:                     nextAgentProfileID(items),
		UserID:                 app.UserID,
		BrandName:              app.BrandName,
		Subdomain:              fmt.Sprintf("agent-%d", app.UserID),
		WhitelabelEnabled:      true,
		CanViewCustomerImages:  false,
		CanViewCustomerPrompts: false,
		RetailMarkupRate:       0.12,
		MonthlyAgencyFee:       0,
		Status:                 "active",
		CreatedAt:              now,
		UpdatedAt:              now,
	})
}

func nextAgentProfileID(items []AgentProfileRecord) int64 {
	var maxID int64
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func (s *BusinessStateStore) ListAgentPromoAssets(agentID int64) []AgentPromoAssetRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return DefaultAgentPromoAssets()
	}
	result := make([]AgentPromoAssetRecord, 0)
	for _, item := range state.AgentPromoAssets {
		if item.AgentID == agentID {
			result = append(result, item)
		}
	}
	return result
}

func (s *BusinessStateStore) SaveAgentPromoAsset(agentID int64, req SaveAgentPromoAssetRequest) AgentPromoAssetRecord {
	if req.Eyebrow == "" {
		req.Eyebrow = "PROMO"
	}
	if req.Title == "" {
		req.Title = "推广素材"
	}
	if req.AssetType == "" {
		req.AssetType = "copy"
	}
	var record AgentPromoAssetRecord
	_ = s.stateStore.Update(func(state *RuntimeState) {
		record = AgentPromoAssetRecord{
			ID:          state.AgentPromoAssetNextID,
			AgentID:     agentID,
			Eyebrow:     req.Eyebrow,
			Title:       req.Title,
			Text:        req.Text,
			AssetType:   req.AssetType,
			ImageURL:    req.ImageURL,
			DownloadURL: req.DownloadURL,
			CreatedAt:   time.Now(),
		}
		state.AgentPromoAssetNextID++
		state.AgentPromoAssets = append([]AgentPromoAssetRecord{record}, state.AgentPromoAssets...)
	})
	return record
}

func (s *BusinessStateStore) TrackAgentPromoAsset(agentID int64, id int64, action string) (AgentPromoAssetRecord, bool) {
	var record AgentPromoAssetRecord
	found := false
	_ = s.stateStore.Update(func(state *RuntimeState) {
		for index, item := range state.AgentPromoAssets {
			if item.ID != id || item.AgentID != agentID {
				continue
			}
			if action == "download" {
				item.Downloads++
			} else {
				item.Clicks++
			}
			state.AgentPromoAssets[index] = item
			record = item
			found = true
			return
		}
	})
	return record, found
}

func (s *BusinessStateStore) ListInviteChannels(agentID int64) []AgentInviteChannelRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return DefaultAgentInviteChannels()
	}
	result := make([]AgentInviteChannelRecord, 0)
	for _, item := range state.InviteChannels {
		if item.AgentID == agentID {
			result = append(result, item)
		}
	}
	return result
}

func (s *BusinessStateStore) GetMFASettings(userID int64) MFASettingsRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return DefaultMFASettings()[0]
	}
	for _, item := range state.MFASettings {
		if item.UserID == userID {
			return item
		}
	}
	record := DefaultMFASettings()[0]
	record.UserID = userID
	return record
}

func (s *BusinessStateStore) UpdateMFASettings(userID int64, req UpdateMFASettingsRequest) MFASettingsRecord {
	if req.Method == "" {
		req.Method = "totp"
	}
	var record MFASettingsRecord
	_ = s.stateStore.Update(func(state *RuntimeState) {
		now := time.Now()
		record = MFASettingsRecord{
			UserID:             userID,
			Enabled:            req.Enabled,
			Method:             req.Method,
			Status:             "not_enabled",
			SecretMasked:       "px-****-1001",
			BackupCodesCreated: false,
			UpdatedAt:          now,
		}
		if req.Enabled {
			record.Status = "enabled"
			record.BackupCodesCreated = true
		}
		for index, item := range state.MFASettings {
			if item.UserID == userID {
				state.MFASettings[index] = record
				return
			}
		}
		state.MFASettings = append(state.MFASettings, record)
	})
	return record
}

func (s *BusinessStateStore) ListRoles() []RoleRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return DefaultRoles()
	}
	return state.Roles
}

func (s *BusinessStateStore) SaveRole(req SaveRoleRequest) RoleRecord {
	if req.Key == "" {
		req.Key = fmt.Sprintf("role-%d", time.Now().Unix())
	}
	if req.Name == "" {
		req.Name = req.Key
	}
	var record RoleRecord
	_ = s.stateStore.Update(func(state *RuntimeState) {
		now := time.Now()
		for index, item := range state.Roles {
			if item.Key == req.Key {
				item.Name = req.Name
				item.Description = req.Description
				item.Permissions = req.Permissions
				item.UpdatedAt = now
				state.Roles[index] = item
				record = item
				return
			}
		}
		record = RoleRecord{
			ID:          nextRoleID(state.Roles),
			Key:         req.Key,
			Name:        req.Name,
			Description: req.Description,
			Permissions: req.Permissions,
			Editable:    true,
			UpdatedAt:   now,
		}
		state.Roles = append(state.Roles, record)
	})
	return record
}

func nextRoleID(items []RoleRecord) int64 {
	var maxID int64
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func (s *BusinessStateStore) ListWithdraws(userID int64) []WithdrawRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return []WithdrawRecord{}
	}
	result := make([]WithdrawRecord, 0)
	for _, item := range state.Withdraws {
		if userID == 0 || item.UserID == userID {
			result = append(result, item)
		}
	}
	return result
}

func (s *BusinessStateStore) ListAgentDomains(agentID int64) []AgentDomainRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return []AgentDomainRecord{}
	}
	result := make([]AgentDomainRecord, 0)
	for _, item := range state.AgentDomains {
		if item.AgentID == agentID {
			result = append(result, item)
		}
	}
	return result
}

func (s *BusinessStateStore) CreateAgentDomain(agentID int64, req CreateAgentDomainRequest) AgentDomainRecord {
	if req.Type == "" {
		req.Type = "custom"
	}
	var record AgentDomainRecord
	_ = s.stateStore.Update(func(state *RuntimeState) {
		record = AgentDomainRecord{
			ID:        state.AgentDomainNextID,
			AgentID:   agentID,
			Domain:    req.Domain,
			Type:      req.Type,
			Status:    "pending_verify",
			VerifyTXT: fmt.Sprintf("image-site-agent-%d", state.AgentDomainNextID),
			CreatedAt: time.Now(),
		}
		state.AgentDomainNextID++
		state.AgentDomains = append([]AgentDomainRecord{record}, state.AgentDomains...)
	})
	return record
}

func (s *BusinessStateStore) ListOperationLogs() []OperationLogRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return []OperationLogRecord{}
	}
	return state.OperationLogs
}

func (s *BusinessStateStore) AppendOperationLog(actor string, action string, module string, ip string) {
	if actor == "" {
		actor = "system"
	}
	if ip == "" {
		ip = "127.0.0.1"
	}
	_ = s.stateStore.Update(func(state *RuntimeState) {
		state.OperationLogs = append([]OperationLogRecord{{
			ID:        nextOperationLogID(state.OperationLogs),
			Actor:     actor,
			Action:    action,
			Module:    module,
			IP:        ip,
			CreatedAt: time.Now(),
		}}, state.OperationLogs...)
		if len(state.OperationLogs) > 500 {
			state.OperationLogs = state.OperationLogs[:500]
		}
	})
}

func (s *BusinessStateStore) ListPromptTemplates() []PromptTemplateRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return DefaultPromptTemplates()
	}
	return state.PromptTemplates
}

func (s *BusinessStateStore) SavePromptTemplate(req SavePromptTemplateRequest) PromptTemplateRecord {
	if req.Title == "" {
		req.Title = "未命名提示词模板"
	}
	if req.SceneCode == "" {
		req.SceneCode = "general"
	}
	if req.Version == "" {
		req.Version = "v1"
	}
	var record PromptTemplateRecord
	_ = s.stateStore.Update(func(state *RuntimeState) {
		record = PromptTemplateRecord{
			ID:        state.PromptTemplateNextID,
			Title:     req.Title,
			SceneCode: req.SceneCode,
			Category:  req.Category,
			Prompt:    req.Prompt,
			Tags:      req.Tags,
			Enabled:   req.Enabled,
			Version:   req.Version,
			CreatedAt: time.Now(),
		}
		state.PromptTemplateNextID++
		state.PromptTemplates = append([]PromptTemplateRecord{record}, state.PromptTemplates...)
	})
	return record
}

func maskAPIKey(value string) string {
	if len(value) <= 8 {
		return "sk-****"
	}
	return value[:4] + "****" + value[len(value)-4:]
}

func firstTaskImageURL(task TaskRecord) string {
	if assets, ok := task.Metadata["result_assets"].([]interface{}); ok && len(assets) > 0 {
		if first, ok := assets[0].(map[string]interface{}); ok {
			if url, ok := first["url"].(string); ok {
				return url
			}
		}
	}
	if assets, ok := task.Metadata["result_assets"].([]map[string]interface{}); ok && len(assets) > 0 {
		if url, ok := assets[0]["url"].(string); ok {
			return url
		}
	}
	return metadataString(task.Metadata, "output_asset_url")
}

func metadataString(metadata map[string]interface{}, key string) string {
	if metadata == nil {
		return ""
	}
	value, _ := metadata[key].(string)
	return value
}

func taskTypeTitle(value string) string {
	switch value {
	case "image_edit":
		return "图像修复作品"
	case "image_upscale":
		return "分辨率放大作品"
	case "inpaint":
		return "局部重绘作品"
	case "video_generate":
		return "视频预览作品"
	default:
		return "AI 生图作品"
	}
}

func ensureFavoriteTaskMap(value map[string]bool) map[string]bool {
	if value == nil {
		return map[string]bool{}
	}
	return value
}

func taskFavoriteKey(userID int64, taskID int64) string {
	return fmt.Sprintf("%d:%d", userID, taskID)
}

func nextOperationLogID(items []OperationLogRecord) int64 {
	var maxID int64
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}
