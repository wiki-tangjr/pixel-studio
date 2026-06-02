package app

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

type OnboardingStep struct {
	Key         string `json:"key"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Link        string `json:"link"`
	Required    bool   `json:"required"`
}

type OnboardingResponse struct {
	Completed int              `json:"completed"`
	Total     int              `json:"total"`
	Progress  int              `json:"progress"`
	Steps     []OnboardingStep `json:"steps"`
	UpdatedAt time.Time        `json:"updated_at"`
}

type LaunchReadinessItem struct {
	Key         string `json:"key"`
	Module      string `json:"module"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Severity    string `json:"severity"`
	Action      string `json:"action"`
	Link        string `json:"link,omitempty"`
}

type LaunchReadinessSummary struct {
	Ready    int `json:"ready"`
	Warning  int `json:"warning"`
	Critical int `json:"critical"`
	Info     int `json:"info"`
	Total    int `json:"total"`
}

type LaunchReadinessResponse struct {
	Environment     string                 `json:"environment"`
	StorageDriver   string                 `json:"storage_driver"`
	ConfigVersion   int                    `json:"config_version"`
	HasDraft        bool                   `json:"has_draft"`
	ProductionReady bool                   `json:"production_ready"`
	Summary         LaunchReadinessSummary `json:"summary"`
	Items           []LaunchReadinessItem  `json:"items"`
	GeneratedAt     time.Time              `json:"generated_at"`
}

type PreflightCheckResponse struct {
	OK        bool      `json:"ok"`
	Module    string    `json:"module"`
	Status    string    `json:"status"`
	Message   string    `json:"message"`
	Mode      string    `json:"mode"`
	CheckedAt time.Time `json:"checked_at"`
}

func BuildOnboardingResponse(config PublicSiteConfig, status ConfigLifecycleStatus) OnboardingResponse {
	steps := []OnboardingStep{
		onboardingStep("site", "站点信息", "名称、Logo、客服、SEO", hasSiteBasics(config), "/admin/config-center", true),
		onboardingStep("auth", "登录注册", "开放方式和密码规则", hasAuthBasics(config), "/admin/config-center", true),
		onboardingStep("billing", "套餐积分", "充值套餐和积分比例", hasBillingBasics(config), "/admin/config-center", true),
		onboardingStep("payment", "支付沙箱", "先用沙箱完成订单闭环", hasPaymentBasics(config), "/admin/config-center", true),
		onboardingStep("model", "模型占位", "节点、默认模型和生成参数", hasModelBasics(config), "/admin/config-center", true),
		onboardingStep("agent", "代理规则", "申请、佣金和结算周期", hasAgentBasics(config), "/admin/config-center", false),
		onboardingStep("storage", "上传存储", "文件类型、大小和目录", hasStorageBasics(config), "/admin/config-center", true),
		onboardingStep("risk", "基础风控", "CORS、频率限制和审计", hasSecurityBasics(config), "/admin/config-center", true),
		onboardingStep("admin", "管理员安全", "关闭默认密钥前不要上线", hasRuntimeSecurityBasics(), "/admin/launch-readiness", true),
	}
	if status.HasDraft {
		steps = append(steps, OnboardingStep{
			Key:         "publish",
			Title:       "发布草稿",
			Description: "草稿发布后才会生效",
			Status:      "pending",
			Link:        "/admin/config-center",
			Required:    true,
		})
	} else {
		steps = append(steps, OnboardingStep{
			Key:         "publish",
			Title:       "发布配置",
			Description: "当前无待发布草稿",
			Status:      "done",
			Link:        "/admin/config-center",
			Required:    true,
		})
	}

	completed := 0
	for _, step := range steps {
		if step.Status == "done" {
			completed++
		}
	}
	progress := 0
	if len(steps) > 0 {
		progress = completed * 100 / len(steps)
	}

	return OnboardingResponse{
		Completed: completed,
		Total:     len(steps),
		Progress:  progress,
		Steps:     steps,
		UpdatedAt: time.Now(),
	}
}

func BuildLaunchReadinessResponse(config PublicSiteConfig, status ConfigLifecycleStatus, testGroups ...[]ExternalServiceTestRecord) LaunchReadinessResponse {
	items := make([]LaunchReadinessItem, 0, 32)
	add := func(item LaunchReadinessItem) {
		items = append(items, item)
	}
	externalTests := []ExternalServiceTestRecord{}
	if len(testGroups) > 0 {
		externalTests = testGroups[0]
	}

	add(readinessItem("site-name", "站点", "网站名称", strings.TrimSpace(config.AppName) != "", "ready", "critical", "填写站点名称", "/admin/config-center"))
	add(readinessItem("site-logo", "站点", "Logo", strings.TrimSpace(config.LogoURL) != "", "ready", "warning", "上传或填写 Logo 地址", "/admin/config-center"))
	add(readinessItem("site-contact", "站点", "客服信息", strings.TrimSpace(config.CustomerServiceEmail+config.CustomerServicePhone+config.CustomerServiceURL) != "", "ready", "warning", "至少填写一种客服方式", "/admin/config-center"))
	add(readinessItem("seo", "站点", "SEO 信息", strings.TrimSpace(config.SEOTitle) != "" && strings.TrimSpace(config.SEODescription) != "", "ready", "warning", "填写 SEO 标题和描述", "/admin/config-center"))
	add(readinessItem("icp", "合规", "备案信息", strings.TrimSpace(config.OperationsSettings.Compliance.ICPNumber) != "", "ready", "info", "测试环境可稍后补备案号", "/admin/config-center"))

	add(readinessItem("auth-method", "登录", "登录方式", anyAuthEnabled(config), "ready", "critical", "至少开启一种登录方式", "/admin/config-center"))
	add(readinessItem("register", "登录", "注册开关", config.OperationsSettings.Auth.RegistrationEnabled, "ready", "warning", "确认是否开放新用户注册", "/admin/config-center"))
	add(readinessItem("password", "登录", "密码规则", config.OperationsSettings.Auth.PasswordMinLength >= 8, "ready", "critical", "密码最短 8 位", "/admin/config-center"))
	add(readinessItem("mfa", "登录", "MFA 策略", config.OperationsSettings.Auth.MFARequired, "ready", "info", "测试环境可先提醒，生产建议开启", "/admin/config-center"))

	add(readinessItem("payment-enabled", "支付", "支付开关", config.OperationsSettings.Payment.Enabled, "ready", "warning", "确认充值系统是否开启", "/admin/config-center"))
	add(readinessItem("payment-provider", "支付", "支付渠道", enabledPaymentProviderCount(config) > 0, "ready", "critical", "至少开启一个支付渠道", "/admin/config-center"))
	add(readinessItem("payment-sandbox", "支付", "支付沙箱", config.OperationsSettings.Payment.SandboxEnabled && PaymentSandboxEnabled(), "ready", "warning", "测试/预生产应保持沙箱", "/admin/config-center"))
	add(readinessItem("payment-secret-placeholder", "支付", "支付密钥", paymentSecretsConfigured(config), "ready", "info", "真实上线前再填正式密钥", "/admin/config-center"))
	add(readinessItem("payment-sandbox-tested", "外部联调", "支付沙箱联调", latestExternalServiceTestReady(externalTests, "payment"), "ready", "warning", "创建沙箱单并模拟回调", "/admin/external-services"))

	add(readinessItem("plans", "套餐", "充值套餐", enabledRechargePlanCount(config) > 0, "ready", "critical", "至少启用一个套餐", "/admin/config-center"))
	add(readinessItem("credit-ratio", "套餐", "积分比例", config.OperationsSettings.Billing.CreditRatio > 0, "ready", "critical", "积分比例必须大于 0", "/admin/config-center"))
	add(readinessItem("pricing", "套餐", "计费规则", enabledPricingRuleCount(config) > 0, "ready", "warning", "至少启用一条计费规则", "/admin/config-center"))

	add(readinessItem("model-disabled", "模型", "真实模型调用", !config.OperationsSettings.ExternalServices.ModelServiceEnabled && !EnvBool("MODEL_SERVICE_ENABLED", false), "ready", "warning", "接入前保持关闭", "/admin/config-center"))
	add(readinessItem("model-route", "模型", "模型节点", enabledModelBackendCount(config) > 0, "ready", "critical", "至少启用一个模型节点", "/admin/config-center"))
	add(readinessItem("generation", "模型", "生成参数", hasGenerationBasics(config), "ready", "critical", "检查分辨率、数量和默认模型", "/admin/config-center"))
	add(readinessItem("model-route-tested", "外部联调", "模型路由探测", latestExternalServiceTestReady(externalTests, "model"), "ready", "warning", "执行模型路由探测", "/admin/external-services"))

	add(readinessItem("agent", "代理", "代理规则", hasAgentBasics(config), "ready", "warning", "确认代理申请和佣金比例", "/admin/config-center"))
	add(readinessItem("storage", "存储", "上传限制", hasStorageBasics(config), "ready", "critical", "检查上传大小和类型", "/admin/config-center"))
	add(readinessItem("object-storage", "存储", "对象存储", config.OperationsSettings.Storage.ObjectStorageEnabled, "ready", "info", "预生产可先用本地存储", "/admin/config-center"))
	add(readinessItem("storage-tested", "外部联调", "存储权限检查", latestStorageTestReadyForConfig(externalTests, config.OperationsSettings.Storage), "ready", "warning", "执行存储连接和权限检查", "/admin/external-services"))
	add(readinessItem("notice-tested", "外部联调", "通知通道检查", latestExternalServiceTestReady(externalTests, "smtp", "sms"), "ready", "info", "检查邮件或短信通道", "/admin/external-services"))
	add(readinessItem("monitor-tested", "外部联调", "监控配置检查", latestExternalServiceTestReady(externalTests, "error_tracking", "analytics"), "ready", "info", "检查错误追踪或统计配置", "/admin/external-services"))
	add(readinessItem("risk", "风控", "频率限制", config.OperationsSettings.Security.RateLimitPerMinute > 0, "ready", "critical", "设置每分钟请求限制", "/admin/config-center"))
	add(readinessItem("cors", "风控", "CORS 白名单", len(config.OperationsSettings.Security.CORSAllowedOrigins) > 0 && !containsString(config.OperationsSettings.Security.CORSAllowedOrigins, "*"), "ready", "critical", "填写明确域名，不能使用 *", "/admin/config-center"))
	add(readinessItem("audit", "风控", "操作审计", config.OperationsSettings.Security.AdminAuditEnabled, "ready", "warning", "开启后台操作审计", "/admin/config-center"))

	add(readinessItem("runtime-storage", "部署", "数据持久化", CurrentStorageDriver() == "postgres", "ready", "warning", "预生产建议使用 Postgres", "/admin/launch-readiness"))
	add(readinessItem("runtime-jwt", "部署", "JWT 密钥", strongRuntimeSecret("JWT_SECRET"), "ready", "critical", "设置强 JWT_SECRET", "/admin/launch-readiness"))
	add(readinessItem("runtime-config-key", "部署", "配置加密密钥", strongRuntimeSecret("APP_CONFIG_ENCRYPTION_KEY"), "ready", "critical", "设置强配置加密密钥", "/admin/launch-readiness"))
	add(readinessItem("runtime-local-auth", "部署", "模拟登录", !LocalDevAuthEnabled() || !IsProductionEnv(), "ready", "warning", "生产必须关闭模拟登录", "/admin/launch-readiness"))
	add(readinessItem("runtime-payment", "部署", "真实扣款保护", !IsProductionEnv() || !PaymentSandboxEnabled(), "ready", "critical", "生产环境必须关闭支付沙箱环境变量", "/admin/launch-readiness"))
	add(readinessItem("docker", "部署", "Docker Compose", fileExists("deploy/docker-compose.preprod.yml"), "ready", "critical", "保留预生产 Compose 文件", "/admin/launch-readiness"))
	add(readinessItem("env", "部署", ".env.preprod.example", fileExists(".env.preprod.example"), "ready", "warning", "补齐预生产环境变量模板", "/admin/launch-readiness"))
	add(readinessItem("migration", "部署", "数据库迁移", fileExists("server/migrations/001_app_runtime.sql") && fileExists("server/migrations/002_v1_business_core.sql") && fileExists("server/migrations/003_uat_preprod.sql"), "ready", "critical", "保留数据库初始化 SQL", "/admin/launch-readiness"))
	add(readinessItem("backup", "部署", "备份目录", ensureWritableDir(localBackupDirPath()), "ready", "warning", "确认备份目录可写", "/admin/backups"))
	add(readinessItem("config-version", "配置", "配置发布", status.Version > 0 && !status.HasDraft, "ready", "warning", "发布草稿后再交付测试", "/admin/config-center"))

	summary := LaunchReadinessSummary{Total: len(items)}
	for _, item := range items {
		switch item.Status {
		case "ready":
			summary.Ready++
		case "critical":
			summary.Critical++
		case "warning":
			summary.Warning++
		default:
			summary.Info++
		}
	}

	return LaunchReadinessResponse{
		Environment:     AppEnv(),
		StorageDriver:   CurrentStorageDriver(),
		ConfigVersion:   status.Version,
		HasDraft:        status.HasDraft,
		ProductionReady: summary.Critical == 0,
		Summary:         summary,
		Items:           items,
		GeneratedAt:     time.Now(),
	}
}

func BuildPreflightCheck(module string, config PublicSiteConfig) PreflightCheckResponse {
	module = strings.TrimSpace(module)
	if module == "" {
		module = "全站"
	}
	message := module + "预检通过，未调用真实外部服务。"
	mode := "local-check"
	ok := true
	status := "ready"

	switch module {
	case "支付服务", "支付":
		mode = "sandbox-only"
		ok = config.OperationsSettings.Payment.SandboxEnabled && PaymentSandboxEnabled()
		if !ok {
			status = "warning"
			message = "支付沙箱未开启，仅做配置检查，不会扣款。"
		} else {
			message = "支付沙箱可用，本次未发起真实扣款。"
		}
	case "模型服务", "模型":
		mode = "no-production-call"
		ok = !config.OperationsSettings.ExternalServices.ModelServiceEnabled && !EnvBool("MODEL_SERVICE_ENABLED", false)
		if !ok {
			status = "warning"
			message = "模型服务开关已开启，本次只检查配置，不调用真实模型。"
		} else {
			message = "模型服务仍为接入前模式，本次未调用真实模型。"
		}
	case "对象存储", "存储":
		mode = "permission-check"
		if config.OperationsSettings.Storage.ObjectStorageEnabled {
			ok = strings.TrimSpace(config.OperationsSettings.Storage.Endpoint) != "" && strings.TrimSpace(config.OperationsSettings.Storage.Bucket) != ""
			if ok {
				message = "对象存储配置字段已填写，本次未上传文件。"
			} else {
				status = "warning"
				message = "对象存储已开启，但 Endpoint 或 Bucket 未填写。"
			}
		} else {
			message = "当前使用本地存储，本次只检查目录配置。"
		}
	}

	return PreflightCheckResponse{
		OK:        ok,
		Module:    module,
		Status:    status,
		Message:   message,
		Mode:      mode,
		CheckedAt: time.Now(),
	}
}

func onboardingStep(key string, title string, description string, done bool, link string, required bool) OnboardingStep {
	status := "pending"
	if done {
		status = "done"
	}
	return OnboardingStep{Key: key, Title: title, Description: description, Status: status, Link: link, Required: required}
}

func readinessItem(key string, module string, title string, ok bool, readyStatus string, severity string, action string, link string) LaunchReadinessItem {
	status := readyStatus
	if !ok {
		status = severity
	}
	return LaunchReadinessItem{
		Key:         key,
		Module:      module,
		Title:       title,
		Description: readinessDescription(ok, severity),
		Status:      status,
		Severity:    severity,
		Action:      action,
		Link:        link,
	}
}

func readinessDescription(ok bool, severity string) string {
	if ok {
		return "已就绪"
	}
	switch severity {
	case "critical":
		return "必须处理"
	case "warning":
		return "建议处理"
	default:
		return "可稍后处理"
	}
}

func hasSiteBasics(config PublicSiteConfig) bool {
	return strings.TrimSpace(config.AppName) != "" &&
		strings.TrimSpace(config.LogoURL) != "" &&
		strings.TrimSpace(config.SEOTitle) != "" &&
		strings.TrimSpace(config.SEODescription) != ""
}

func anyAuthEnabled(config PublicSiteConfig) bool {
	auth := config.OperationsSettings.Auth
	return auth.EmailLoginEnabled || auth.PhoneLoginEnabled || auth.WechatLoginEnabled
}

func hasAuthBasics(config PublicSiteConfig) bool {
	return anyAuthEnabled(config) && config.OperationsSettings.Auth.PasswordMinLength >= 8
}

func hasBillingBasics(config PublicSiteConfig) bool {
	return config.OperationsSettings.Billing.CreditRatio > 0 &&
		config.OperationsSettings.Billing.MinRechargeAmount >= 0 &&
		enabledRechargePlanCount(config) > 0 &&
		enabledPricingRuleCount(config) > 0
}

func hasPaymentBasics(config PublicSiteConfig) bool {
	return !config.OperationsSettings.Payment.Enabled || enabledPaymentProviderCount(config) > 0
}

func hasModelBasics(config PublicSiteConfig) bool {
	return enabledModelBackendCount(config) > 0 && strings.TrimSpace(config.OperationsSettings.Generation.DefaultModel) != ""
}

func hasAgentBasics(config PublicSiteConfig) bool {
	agent := config.OperationsSettings.Agent
	commission := config.OperationsSettings.Commission
	return !agent.Enabled || (agent.SettlementCycle != "" && agent.CustomerScope != "" && commission.Level1Rate >= 0 && commission.Level1Rate < 1)
}

func hasGenerationBasics(config PublicSiteConfig) bool {
	generation := config.OperationsSettings.Generation
	return strings.TrimSpace(generation.DefaultModel) != "" &&
		generation.MaxConcurrentTasks > 0 &&
		generation.MaxGenerateCount > 0 &&
		len(generation.AllowedResolutions) > 0 &&
		strings.TrimSpace(generation.DefaultResolution) != ""
}

func hasStorageBasics(config PublicSiteConfig) bool {
	storage := config.OperationsSettings.Storage
	return storage.MaxUploadMB > 0 && len(storage.AllowedTypes) > 0 && strings.TrimSpace(storage.LocalUploadDir) != ""
}

func hasSecurityBasics(config PublicSiteConfig) bool {
	security := config.OperationsSettings.Security
	return security.RateLimitPerMinute > 0 && len(security.CORSAllowedOrigins) > 0 && !containsString(security.CORSAllowedOrigins, "*")
}

func hasRuntimeSecurityBasics() bool {
	if IsProductionEnv() {
		return strongRuntimeSecret("JWT_SECRET") &&
			strongRuntimeSecret("APP_CONFIG_ENCRYPTION_KEY") &&
			!LocalDevAuthEnabled() &&
			!PaymentSandboxEnabled() &&
			CurrentStorageDriver() == "postgres"
	}
	return strongRuntimeSecret("JWT_SECRET") || !IsReleaseEnv()
}

func enabledPaymentProviderCount(config PublicSiteConfig) int {
	count := 0
	for _, provider := range config.OperationsSettings.Payment.Providers {
		if provider.Enabled {
			count++
		}
	}
	return count
}

func enabledRechargePlanCount(config PublicSiteConfig) int {
	count := 0
	for _, plan := range config.OperationsSettings.Billing.RechargePlans {
		if plan.Enabled {
			count++
		}
	}
	return count
}

func enabledPricingRuleCount(config PublicSiteConfig) int {
	count := 0
	for _, rule := range config.OperationsSettings.Billing.PricingRules {
		if rule.Enabled {
			count++
		}
	}
	return count
}

func enabledModelBackendCount(config PublicSiteConfig) int {
	count := 0
	for _, backend := range config.ModelRouting.Backends {
		if backend.Enabled {
			count++
		}
	}
	return count
}

func paymentSecretsConfigured(config PublicSiteConfig) bool {
	for _, provider := range config.OperationsSettings.Payment.Providers {
		if provider.Enabled && strings.TrimSpace(provider.APIKey) != "" {
			return true
		}
	}
	return false
}

func strongRuntimeSecret(key string) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if len(value) < 24 {
		return false
	}
	weak := []string{"replace-with", "change-me", "dev", "local", "secret"}
	lower := strings.ToLower(value)
	for _, item := range weak {
		if strings.Contains(lower, item) {
			return false
		}
	}
	return true
}

func fileExists(path string) bool {
	if filepath.IsAbs(path) {
		_, err := os.Stat(path)
		return err == nil
	}
	candidates := []string{path, filepath.Join("..", path)}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return true
		}
	}
	return false
}

func ensureWritableDir(path string) bool {
	if strings.TrimSpace(path) == "" {
		return false
	}
	if err := os.MkdirAll(path, 0o755); err != nil {
		return false
	}
	testFile := filepath.Join(path, ".write-check")
	if err := os.WriteFile(testFile, []byte("ok"), 0o600); err != nil {
		return false
	}
	_ = os.Remove(testFile)
	return true
}
