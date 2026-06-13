package app

import (
	"os"
	"strings"
)

type AIStrategyRule struct {
	VisibleLabelEnabled  bool `json:"visible_label_enabled"`
	MetadataLabelEnabled bool `json:"metadata_label_enabled"`
	DownloadCleanAllowed bool `json:"download_clean_allowed"`
}

type AIStrategyConfig struct {
	Enabled      bool           `json:"enabled"`
	GuestRule    AIStrategyRule `json:"guest_rule"`
	FreeUserRule AIStrategyRule `json:"free_user_rule"`
	PaidUserRule AIStrategyRule `json:"paid_user_rule"`
}

type ModelBackendConfig struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	BackendType    string `json:"backend_type"`
	Capability     string `json:"capability"`
	BaseURL        string `json:"base_url"`
	ModelCode      string `json:"model_code"`
	APIKey         string `json:"api_key"`
	Enabled        bool   `json:"enabled"`
	Weight         int    `json:"weight"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	RetryCount     int    `json:"retry_count"`
	SupportsText   bool   `json:"supports_text"`
	SupportsImage  bool   `json:"supports_image"`
}

type ModelRoutingConfig struct {
	Strategy string               `json:"strategy"`
	Backends []ModelBackendConfig `json:"backends"`
}

type AuthSettingsConfig struct {
	RegistrationEnabled      bool `json:"registration_enabled"`
	EmailLoginEnabled        bool `json:"email_login_enabled"`
	PhoneLoginEnabled        bool `json:"phone_login_enabled"`
	WechatLoginEnabled       bool `json:"wechat_login_enabled"`
	EmailVerifyEnabled       bool `json:"email_verify_enabled"`
	SMSVerifyEnabled         bool `json:"sms_verify_enabled"`
	HumanVerificationEnabled bool `json:"human_verification_enabled"`
	MFARequired              bool `json:"mfa_required"`
	PasswordMinLength        int  `json:"password_min_length"`
}

type PaymentProviderConfig struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Enabled    bool   `json:"enabled"`
	Mode       string `json:"mode"`
	AppID      string `json:"app_id"`
	MerchantID string `json:"merchant_id"`
	APIKey     string `json:"api_key"`
	// PublicKey 渠道方公钥（用于验回调签名，非机密）：支付宝公钥 / 微信支付平台公钥（PEM 或 base64 DER）。
	PublicKey string `json:"public_key"`
	NotifyURL string `json:"notify_url"`
	ReturnURL string `json:"return_url"`
}

type PaymentSettingsConfig struct {
	Enabled             bool                    `json:"enabled"`
	SandboxEnabled      bool                    `json:"sandbox_enabled"`
	OrderTimeoutMinutes int                     `json:"order_timeout_minutes"`
	Providers           []PaymentProviderConfig `json:"providers"`
}

type PricingRuleConfig struct {
	ID          string  `json:"id"`
	TaskType    string  `json:"task_type"`
	Resolution  string  `json:"resolution"`
	UnitPrice   float64 `json:"unit_price"`
	Enabled     bool    `json:"enabled"`
	Description string  `json:"description"`
}

type BillingSettingsConfig struct {
	Currency          string               `json:"currency"`
	CreditUnitName    string               `json:"credit_unit_name"`
	CreditRatio       float64              `json:"credit_ratio"`
	MinRechargeAmount float64              `json:"min_recharge_amount"`
	FreeTrialCredits  float64              `json:"free_trial_credits"`
	RechargePlans     []RechargePlanConfig `json:"recharge_plans"`
	PricingRules      []PricingRuleConfig  `json:"pricing_rules"`
}

type RechargePlanConfig struct {
	ID      string  `json:"id"`
	Amount  float64 `json:"amount"`
	Credits float64 `json:"credits"`
	Label   string  `json:"label"`
	Enabled bool    `json:"enabled"`
}

type CommissionSettingsConfig struct {
	Enabled         bool    `json:"enabled"`
	SettlementBasis string  `json:"settlement_basis"`
	Level1Rate      float64 `json:"level1_rate"`
	Level2Rate      float64 `json:"level2_rate"`
}

type AgentSettingsConfig struct {
	Enabled                       bool   `json:"enabled"`
	ApplicationEnabled            bool   `json:"application_enabled"`
	CustomDomainEnabled           bool   `json:"custom_domain_enabled"`
	WhitelabelEnabled             bool   `json:"whitelabel_enabled"`
	AgentPricingEnabled           bool   `json:"agent_pricing_enabled"`
	AllowAgentViewCustomerImages  bool   `json:"allow_agent_view_customer_images"`
	AllowAgentViewCustomerPrompts bool   `json:"allow_agent_view_customer_prompts"`
	LimitAgentCustomerExport      bool   `json:"limit_agent_customer_export"`
	MinPriceProtectionEnabled     bool   `json:"min_price_protection_enabled"`
	SettlementCycle               string `json:"settlement_cycle"`
	InviteCodePrefix              string `json:"invite_code_prefix"`
	CustomerScope                 string `json:"customer_scope"`
}

type GenerationSettingsConfig struct {
	DefaultModel            string   `json:"default_model"`
	DefaultProvider         string   `json:"default_provider"`
	MaxConcurrentTasks      int      `json:"max_concurrent_tasks"`
	MaxGenerateCount        int      `json:"max_generate_count"`
	AllowedResolutions      []string `json:"allowed_resolutions"`
	DefaultResolution       string   `json:"default_resolution"`
	FailureRetryCount       int      `json:"failure_retry_count"`
	QueueStrategy           string   `json:"queue_strategy"`
	PromptModerationEnabled bool     `json:"prompt_moderation_enabled"`
}

type NotificationSettingsConfig struct {
	SMTPEnabled        bool   `json:"smtp_enabled"`
	SMTPHost           string `json:"smtp_host"`
	SMTPPort           int    `json:"smtp_port"`
	SMTPUsername       string `json:"smtp_username"`
	SMTPPassword       string `json:"smtp_password"`
	SMTPSender         string `json:"smtp_sender"`
	SMSEnabled         bool   `json:"sms_enabled"`
	SMSProvider        string `json:"sms_provider"`
	SMSAccessKey       string `json:"sms_access_key"`
	SMSSecret          string `json:"sms_secret"`
	SMSSignName        string `json:"sms_sign_name"`
	SiteNoticeEnabled  bool   `json:"site_notice_enabled"`
	OrderNoticeEnabled bool   `json:"order_notice_enabled"`
	TaskNoticeEnabled  bool   `json:"task_notice_enabled"`
}

type ComplianceSettingsConfig struct {
	ICPNumber              string `json:"icp_number"`
	PoliceRecordNumber     string `json:"police_record_number"`
	ContentReviewEnabled   bool   `json:"content_review_enabled"`
	ReportEntryEnabled     bool   `json:"report_entry_enabled"`
	GeneratedLabelRequired bool   `json:"generated_label_required"`
	AuditLogRetentionDays  int    `json:"audit_log_retention_days"`
}

type Sub2APISettingsConfig struct {
	APIKeyModeEnabled bool   `json:"api_key_mode_enabled"`
	APIKey            string `json:"api_key"`
	TextBaseURL       string `json:"text_base_url"`
	ImageBaseURL      string `json:"image_base_url"`
	VideoBaseURL      string `json:"video_base_url"`
	BalanceSyncMode   string `json:"balance_sync_mode"`
}

type VideoModelSettingsConfig struct {
	Enabled  bool                 `json:"enabled"`
	Backends []ModelBackendConfig `json:"backends"`
}

type StorageSettingsConfig struct {
	Driver                string   `json:"driver"`
	LocalUploadDir        string   `json:"local_upload_dir"`
	LocalGeneratedDir     string   `json:"local_generated_dir"`
	ObjectStorageEnabled  bool     `json:"object_storage_enabled"`
	ObjectStorageProvider string   `json:"object_storage_provider"`
	Endpoint              string   `json:"endpoint"`
	Bucket                string   `json:"bucket"`
	AccessKey             string   `json:"access_key"`
	SecretKey             string   `json:"secret_key"`
	CDNDomain             string   `json:"cdn_domain"`
	MaxUploadMB           int      `json:"max_upload_mb"`
	AllowedTypes          []string `json:"allowed_types"`
}

type SecuritySettingsConfig struct {
	CORSAllowedOrigins       []string `json:"cors_allowed_origins"`
	SensitiveWords           []string `json:"sensitive_words"`
	RateLimitPerMinute       int      `json:"rate_limit_per_minute"`
	IPBlocklist              []string `json:"ip_blocklist"`
	IPAllowlist              []string `json:"ip_allowlist"`
	AdminAuditEnabled        bool     `json:"admin_audit_enabled"`
	AbnormalLoginLockEnabled bool     `json:"abnormal_login_lock_enabled"`
	AbnormalLoginMaxAttempts int      `json:"abnormal_login_max_attempts"`
}

type ExternalServicesSettingsConfig struct {
	ModelServiceEnabled   bool   `json:"model_service_enabled"`
	PaymentServiceEnabled bool   `json:"payment_service_enabled"`
	ErrorTrackingEnabled  bool   `json:"error_tracking_enabled"`
	ErrorTrackingDSN      string `json:"error_tracking_dsn"`
	AnalyticsEnabled      bool   `json:"analytics_enabled"`
	AnalyticsProvider     string `json:"analytics_provider"`
	AnalyticsSiteID       string `json:"analytics_site_id"`
	AnalyticsToken        string `json:"analytics_token"`
}

// MembershipTierConfig 单个会员档位（后台可配）。
type MembershipTierConfig struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	Sort              int     `json:"sort"`
	PriceMonthly      float64 `json:"price_monthly"`
	PriceYearly       float64 `json:"price_yearly"`
	CreditsPerCycle   float64 `json:"credits_per_cycle"`   // 每订阅周期发放的积分额度
	WatermarkRemovable bool   `json:"watermark_removable"` // 该档是否可关闭 AI 标识水印（M2 消费）
	ConcurrencyLimit  int     `json:"concurrency_limit"`   // 同时执行任务上限（M3 消费）
	QueuePriority     int     `json:"queue_priority"`      // 队列优先级，越大越优先（M3 消费）
	Enabled           bool    `json:"enabled"`
	Description       string  `json:"description"`
}

// MembershipSettingsConfig 订阅制会员体系配置（与单购积分包并存）。
type MembershipSettingsConfig struct {
	Enabled bool                   `json:"enabled"`
	Tiers   []MembershipTierConfig `json:"tiers"`
}

// RealNameSettingsConfig 实名认证配置（M6）。可配置二要素（姓名+身份证号），默认关；后台可开并选强制时机。
type RealNameSettingsConfig struct {
	Enabled   bool   `json:"enabled"`
	Enforce   bool   `json:"enforce"`    // 是否强制（未实名拦截）
	EnforceAt string `json:"enforce_at"` // register / first_generate / withdraw
	Provider  string `json:"provider"`   // aliyun / juhe / ""（空=仅格式校验，不做三方二要素核验）
	Endpoint  string `json:"endpoint"`
	AccessKey string `json:"access_key"`
	SecretKey string `json:"secret_key"`
}

// ModerationSettingsConfig 输出内容审核配置（M5）。供应商无关，后台可配/可切；未配置真实供应商时用敏感词兜底。
type ModerationSettingsConfig struct {
	Enabled   bool   `json:"enabled"`
	Provider  string `json:"provider"`   // aliyun / tencent / netease / ""（空=仅敏感词兜底）
	Action    string `json:"action"`     // block（拦截判失败）/ flag（仅标记）
	Endpoint  string `json:"endpoint"`   // 供应商接入点（后台填）
	AccessKey string `json:"access_key"` // 供应商密钥（后台填，敏感）
	SecretKey string `json:"secret_key"` // 供应商密钥（后台填，敏感）
}

// WatermarkSettingsConfig 平台水印配置（M2）。默认对所有产出加「AI 显式标识 + 品牌」可见水印；
// watermark_removable 会员下载时可去 AI 标识仅留品牌。隐式标识（元数据）始终写入、不可关。
type WatermarkSettingsConfig struct {
	Enabled    bool    `json:"enabled"`
	AILabel    string  `json:"ai_label"`    // 法定 AI 显式标识文案，如「AI生成」
	BrandText  string  `json:"brand_text"`  // 品牌水印文案，如「像素工坊」
	Position   string  `json:"position"`    // bottom-right / bottom-left / top-right / top-left
	Opacity    float64 `json:"opacity"`     // 0~1
	FontSize   float64 `json:"font_size"`   // 基准字号(px)，会按图片尺寸自适应
}

type OperationsSettingsConfig struct {
	Auth             AuthSettingsConfig             `json:"auth"`
	Generation       GenerationSettingsConfig       `json:"generation"`
	Payment          PaymentSettingsConfig          `json:"payment"`
	Billing          BillingSettingsConfig          `json:"billing"`
	Membership       MembershipSettingsConfig       `json:"membership"`
	Watermark        WatermarkSettingsConfig        `json:"watermark"`
	Moderation       ModerationSettingsConfig       `json:"moderation"`
	RealName         RealNameSettingsConfig         `json:"real_name"`
	Commission       CommissionSettingsConfig       `json:"commission"`
	Agent            AgentSettingsConfig            `json:"agent"`
	Storage          StorageSettingsConfig          `json:"storage"`
	Security         SecuritySettingsConfig         `json:"security"`
	Notification     NotificationSettingsConfig     `json:"notification"`
	Compliance       ComplianceSettingsConfig       `json:"compliance"`
	Sub2API          Sub2APISettingsConfig          `json:"sub2api"`
	VideoModels      VideoModelSettingsConfig       `json:"video_models"`
	ExternalServices ExternalServicesSettingsConfig `json:"external_services"`
}

type LanguageOptionConfig struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

type PublicSiteConfig struct {
	AppName              string                   `json:"app_name"`
	LogoURL              string                   `json:"logo_url"`
	HeroImageURL         string                   `json:"hero_image_url"`
	Tagline              string                   `json:"tagline"`
	HomeHeadline         string                   `json:"home_headline"`
	HomeSubheadline      string                   `json:"home_subheadline"`
	CustomerServiceEmail string                   `json:"customer_service_email"`
	CustomerServicePhone string                   `json:"customer_service_phone"`
	CustomerServiceURL   string                   `json:"customer_service_url"`
	FooterText           string                   `json:"footer_text"`
	SEOTitle             string                   `json:"seo_title"`
	SEOKeywords          string                   `json:"seo_keywords"`
	SEODescription       string                   `json:"seo_description"`
	DefaultLocale        string                   `json:"default_locale"`
	Languages            []LanguageOptionConfig   `json:"languages"`
	FeatureGuestTrial    bool                     `json:"feature_guest_trial"`
	FeatureAiLabel       bool                     `json:"feature_ai_label"`
	AiLabelStrategy      AIStrategyConfig         `json:"ai_label_strategy"`
	ModelRouting         ModelRoutingConfig       `json:"model_routing"`
	OperationsSettings   OperationsSettingsConfig `json:"operations_settings"`
}

func defaultPublicSiteConfigFromEnv() PublicSiteConfig {
	appName := os.Getenv("SITE_APP_NAME")
	if appName == "" {
		appName = "像素群岛"
	}

	tagline := os.Getenv("SITE_TAGLINE")
	if tagline == "" {
		tagline = "面向摄影、电商、设计、装修与角色创作的行业化 AI 生图平台"
	}

	aiStrategy := DefaultAIStrategyConfig()

	return PublicSiteConfig{
		AppName:              appName,
		LogoURL:              "/brand/pixel-islands-logo.svg",
		HeroImageURL:         "/generated-ui/workspace-atmosphere.png",
		Tagline:              tagline,
		HomeHeadline:         "行业级 AI 视觉生成平台",
		HomeSubheadline:      "从文生图、图像修复到高清放大，把创意流程收进一个清晰工作台。",
		CustomerServiceEmail: "support@example.com",
		CustomerServicePhone: "",
		CustomerServiceURL:   "",
		FooterText:           "像素群岛",
		SEOTitle:             appName + " - 行业级 AI 视觉生成平台",
		SEOKeywords:          "AI生图,摄影影楼,电商主图,平面设计,装修效果图,角色设计",
		SEODescription:       tagline,
		DefaultLocale:        "zh-CN",
		Languages: []LanguageOptionConfig{
			{Code: "zh-CN", Name: "简体中文", Enabled: true},
			{Code: "en-US", Name: "English", Enabled: true},
		},
		FeatureGuestTrial:  true,
		FeatureAiLabel:     aiStrategy.Enabled,
		AiLabelStrategy:    aiStrategy,
		ModelRouting:       DefaultModelRoutingConfig(),
		OperationsSettings: DefaultOperationsSettingsConfig(),
	}
}

func DefaultAIStrategyConfig() AIStrategyConfig {
	return AIStrategyConfig{
		Enabled: true,
		GuestRule: AIStrategyRule{
			VisibleLabelEnabled:  true,
			MetadataLabelEnabled: true,
			DownloadCleanAllowed: false,
		},
		FreeUserRule: AIStrategyRule{
			VisibleLabelEnabled:  true,
			MetadataLabelEnabled: true,
			DownloadCleanAllowed: false,
		},
		PaidUserRule: AIStrategyRule{
			VisibleLabelEnabled:  false,
			MetadataLabelEnabled: true,
			DownloadCleanAllowed: true,
		},
	}
}

func DefaultModelRoutingConfig() ModelRoutingConfig {
	modelServiceEnabled := EnvBool("MODEL_SERVICE_ENABLED", false)
	backendType := "local-preview"
	imageBaseURL := "local-preview://image"
	textBaseURL := "local-preview://text"
	videoBaseURL := "local-preview://video"
	if modelServiceEnabled {
		backendType = "openai-compatible"
		imageBaseURL = envOr("SUB2API_IMAGE_BASE_URL", "http://127.0.0.1:18080/v1")
		textBaseURL = envOr("SUB2API_TEXT_BASE_URL", "http://127.0.0.1:18080/v1")
		// 视频网关默认留空（local-preview），未配置时回退沙箱；配置后才走真实视频模型。
		if v := envOr("SUB2API_VIDEO_BASE_URL", ""); v != "" {
			videoBaseURL = v
		}
	}

	return ModelRoutingConfig{
		Strategy: "weighted",
		Backends: []ModelBackendConfig{
			{
				ID:             "image-primary-node",
				Name:           "图片主服务节点",
				BackendType:    backendType,
				Capability:     "image_generate",
				BaseURL:        imageBaseURL,
				ModelCode:      "gpt-image-1",
				Enabled:        true,
				Weight:         80,
				TimeoutSeconds: 60,
				RetryCount:     1,
				SupportsText:   false,
				SupportsImage:  true,
			},
			{
				ID:             "text-assist-node",
				Name:           "文本辅助服务节点",
				BackendType:    backendType,
				Capability:     "text_assist",
				BaseURL:        textBaseURL,
				ModelCode:      "gpt-4.1",
				Enabled:        true,
				Weight:         100,
				TimeoutSeconds: 30,
				RetryCount:     1,
				SupportsText:   true,
				SupportsImage:  false,
			},
			{
				ID:             "video-primary-node",
				Name:           "视频生成服务节点",
				BackendType:    backendType,
				Capability:     "video_generate",
				BaseURL:        videoBaseURL,
				ModelCode:      envOr("SUB2API_VIDEO_MODEL", "sora-2"),
				Enabled:        true,
				Weight:         60,
				TimeoutSeconds: 600,
				RetryCount:     1,
				SupportsText:   false,
				SupportsImage:  true,
			},
		},
	}
}

func DefaultOperationsSettingsConfig() OperationsSettingsConfig {
	storageSettings := defaultStorageSettingsConfig()

	return OperationsSettingsConfig{
		Auth: AuthSettingsConfig{
			RegistrationEnabled: true,
			EmailLoginEnabled:   true,
			PhoneLoginEnabled:   true,
			// 以下能力默认关闭，需在后台配置中心显式开启（微信登录尚未接入；
			// 人机验证/邮箱验证/短信验证待接入对应通道后再开，避免开箱即拦截正常注册登录）。
			WechatLoginEnabled:       false,
			EmailVerifyEnabled:       false,
			SMSVerifyEnabled:         false,
			HumanVerificationEnabled: false,
			MFARequired:              false,
			PasswordMinLength:        8,
		},
		Generation: GenerationSettingsConfig{
			DefaultModel:            "gpt-image-1",
			DefaultProvider:         "image-primary-node",
			MaxConcurrentTasks:      4,
			MaxGenerateCount:        4,
			AllowedResolutions:      []string{"1024x1024", "1536x1024", "1024x1536", "2048x2048"},
			DefaultResolution:       "1024x1024",
			FailureRetryCount:       1,
			QueueStrategy:           "balanced",
			PromptModerationEnabled: true,
		},
		Payment: PaymentSettingsConfig{
			Enabled:             true,
			SandboxEnabled:      PaymentSandboxEnabled(),
			OrderTimeoutMinutes: 30,
			Providers: []PaymentProviderConfig{
				{ID: "yipay", Name: "易支付", Enabled: true, Mode: "recharge", NotifyURL: "/api/payment/callback/yipay", ReturnURL: "/billing"},
				{ID: "alipay", Name: "支付宝", Enabled: true, Mode: "recharge", NotifyURL: "/api/payment/callback/alipay", ReturnURL: "/billing"},
				{ID: "wechat_pay", Name: "微信支付", Enabled: true, Mode: "recharge", NotifyURL: "/api/payment/callback/wechat_pay", ReturnURL: "/billing"},
				{ID: "stripe", Name: "Stripe", Enabled: false, Mode: "recharge", NotifyURL: "/api/payment/callback/stripe", ReturnURL: "/billing"},
			},
		},
		Billing: BillingSettingsConfig{
			Currency:          "CNY",
			CreditUnitName:    "积分",
			CreditRatio:       1,
			MinRechargeAmount: 10,
			FreeTrialCredits:  1,
			RechargePlans: []RechargePlanConfig{
				{ID: "starter", Amount: 30, Credits: 30, Label: "轻量体验包", Enabled: true},
				{ID: "creator", Amount: 100, Credits: 108, Label: "商业创作包", Enabled: true},
				{ID: "team", Amount: 500, Credits: 560, Label: "团队高频包", Enabled: true},
			},
			PricingRules: []PricingRuleConfig{
				{ID: "image-generate-1024", TaskType: "image_generate", Resolution: "1024x1024", UnitPrice: 1, Enabled: true, Description: "标准方图生成"},
				{ID: "image-generate-1536-landscape", TaskType: "image_generate", Resolution: "1536x1024", UnitPrice: 1.6, Enabled: true, Description: "横版高清生成"},
				{ID: "image-generate-1536-portrait", TaskType: "image_generate", Resolution: "1024x1536", UnitPrice: 1.6, Enabled: true, Description: "竖版高清生成"},
				{ID: "image-generate-2048", TaskType: "image_generate", Resolution: "2048x2048", UnitPrice: 3.2, Enabled: true, Description: "2K 方图生成"},
				{ID: "image-to-image-any", TaskType: "image_to_image", Resolution: "*", UnitPrice: 1.3, Enabled: true, Description: "图生图基础价"},
				{ID: "image-edit-any", TaskType: "image_edit", Resolution: "*", UnitPrice: 1.4, Enabled: true, Description: "图像修复/重绘基础价"},
				{ID: "image-upscale-any", TaskType: "image_upscale", Resolution: "*", UnitPrice: 2, Enabled: true, Description: "分辨率放大基础价"},
				{ID: "inpaint-any", TaskType: "inpaint", Resolution: "*", UnitPrice: 1.5, Enabled: true, Description: "局部重绘基础价"},
				{ID: "background-replace-any", TaskType: "background_replace", Resolution: "*", UnitPrice: 1.6, Enabled: true, Description: "背景替换基础价"},
				{ID: "video-generate-reserved", TaskType: "video_generate", Resolution: "*", UnitPrice: 12, Enabled: false, Description: "视频生成预留价"},
			},
		},
		Membership: MembershipSettingsConfig{
			Enabled: true,
			Tiers: []MembershipTierConfig{
				{ID: "basic", Name: "基础会员", Sort: 1, PriceMonthly: 39, PriceYearly: 399, CreditsPerCycle: 300, WatermarkRemovable: false, ConcurrencyLimit: 2, QueuePriority: 1, Enabled: true, Description: "每月 300 算力点，标准队列"},
				{ID: "pro", Name: "专业会员", Sort: 2, PriceMonthly: 99, PriceYearly: 999, CreditsPerCycle: 1000, WatermarkRemovable: true, ConcurrencyLimit: 4, QueuePriority: 5, Enabled: true, Description: "每月 1000 算力点，可关 AI 标识，优先队列"},
				{ID: "flagship", Name: "旗舰会员", Sort: 3, PriceMonthly: 299, PriceYearly: 2999, CreditsPerCycle: 4000, WatermarkRemovable: true, ConcurrencyLimit: 8, QueuePriority: 10, Enabled: true, Description: "每月 4000 算力点，可关 AI 标识，最高并发与最优先队列"},
			},
		},
		Watermark: WatermarkSettingsConfig{
			Enabled:   true,
			AILabel:   "AI生成",
			BrandText: "像素工坊",
			Position:  "bottom-right",
			Opacity:   0.85,
			FontSize:  28,
		},
		Moderation: ModerationSettingsConfig{
			Enabled:  true,
			Provider: "", // 默认仅敏感词兜底；接真实供应商后在后台填 provider+key
			Action:   "flag",
		},
		RealName: RealNameSettingsConfig{
			Enabled:   false, // 默认关；开放用户公开发布作品或需合规时在后台开启并设强制时机
			Enforce:   false,
			EnforceAt: "first_generate",
			Provider:  "",
		},
		Commission: CommissionSettingsConfig{
			Enabled:         true,
			SettlementBasis: "recharge",
			Level1Rate:      0.12,
			Level2Rate:      0.04,
		},
		Agent: AgentSettingsConfig{
			Enabled:                       true,
			ApplicationEnabled:            true,
			CustomDomainEnabled:           true,
			WhitelabelEnabled:             true,
			AgentPricingEnabled:           true,
			AllowAgentViewCustomerImages:  false,
			AllowAgentViewCustomerPrompts: false,
			LimitAgentCustomerExport:      true,
			MinPriceProtectionEnabled:     true,
			SettlementCycle:               "monthly",
			InviteCodePrefix:              "PX",
			CustomerScope:                 "own",
		},
		Storage: storageSettings,
		Security: SecuritySettingsConfig{
			CORSAllowedOrigins:       EnvList("APP_CORS_ALLOWED_ORIGINS", []string{"http://localhost:3000"}),
			SensitiveWords:           []string{},
			RateLimitPerMinute:       120,
			IPBlocklist:              []string{},
			IPAllowlist:              []string{},
			AdminAuditEnabled:        true,
			AbnormalLoginLockEnabled: true,
			AbnormalLoginMaxAttempts: 5,
		},
		Notification: NotificationSettingsConfig{
			SMTPEnabled:        true,
			SMTPHost:           envOr("SMTP_SANDBOX_HOST", "smtp.example.com"),
			SMTPPort:           EnvInt("SMTP_SANDBOX_PORT", 465),
			SMTPUsername:       envOr("SMTP_SANDBOX_USERNAME", ""),
			SMTPPassword:       envOr("SMTP_SANDBOX_PASSWORD", ""),
			SMTPSender:         envOr("SMTP_SANDBOX_SENDER", "noreply@example.com"),
			SMSEnabled:         false,
			SMSProvider:        "aliyun",
			SMSAccessKey:       "",
			SMSSecret:          "",
			SMSSignName:        "AI生图平台",
			SiteNoticeEnabled:  true,
			OrderNoticeEnabled: true,
			TaskNoticeEnabled:  true,
		},
		Compliance: ComplianceSettingsConfig{
			ICPNumber:              "",
			PoliceRecordNumber:     "",
			ContentReviewEnabled:   true,
			ReportEntryEnabled:     true,
			GeneratedLabelRequired: true,
			AuditLogRetentionDays:  180,
		},
		Sub2API: Sub2APISettingsConfig{
			APIKeyModeEnabled: EnvBool("SUB2API_API_KEY_MODE_ENABLED", false),
			APIKey:            envOr("SUB2API_API_KEY", ""),
			TextBaseURL:       envOr("SUB2API_TEXT_BASE_URL", ""),
			ImageBaseURL:      envOr("SUB2API_IMAGE_BASE_URL", ""),
			VideoBaseURL:      envOr("SUB2API_VIDEO_BASE_URL", ""),
			BalanceSyncMode:   "separated",
		},
		VideoModels: VideoModelSettingsConfig{
			Enabled:  false,
			Backends: []ModelBackendConfig{},
		},
		ExternalServices: ExternalServicesSettingsConfig{
			ModelServiceEnabled:   EnvBool("MODEL_SERVICE_ENABLED", false),
			PaymentServiceEnabled: false,
			ErrorTrackingEnabled:  false,
			ErrorTrackingDSN:      "",
			AnalyticsEnabled:      false,
			AnalyticsProvider:     "",
			AnalyticsSiteID:       "",
			AnalyticsToken:        "",
		},
	}
}

func defaultStorageSettingsConfig() StorageSettingsConfig {
	provider := strings.TrimSpace(envOr("OBJECT_STORAGE_PROVIDER", "s3"))
	if provider == "" {
		provider = "s3"
	}
	endpoint := strings.TrimSpace(envOr("S3_ENDPOINT", ""))
	bucket := strings.TrimSpace(envOr("S3_BUCKET", ""))
	accessKey := strings.TrimSpace(envOr("S3_ACCESS_KEY", ""))
	secretKey := strings.TrimSpace(envOr("S3_SECRET_KEY", ""))
	objectEnabled := EnvBool("OBJECT_STORAGE_SANDBOX_ENABLED", false) &&
		endpoint != "" && bucket != "" && accessKey != "" && secretKey != ""

	driver := "local"
	if objectEnabled {
		driver = "s3"
	}

	return StorageSettingsConfig{
		Driver:                driver,
		LocalUploadDir:        localUploadDirPath(),
		LocalGeneratedDir:     "../web/public/generated",
		ObjectStorageEnabled:  objectEnabled,
		ObjectStorageProvider: provider,
		Endpoint:              endpoint,
		Bucket:                bucket,
		AccessKey:             accessKey,
		SecretKey:             secretKey,
		CDNDomain:             strings.TrimSpace(envOr("OBJECT_STORAGE_CDN_DOMAIN", "")),
		MaxUploadMB:           20,
		AllowedTypes:          []string{"image/png", "image/jpeg", "image/webp"},
	}
}
