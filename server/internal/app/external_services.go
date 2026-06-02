package app

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"net/smtp"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type ExternalServiceAction struct {
	Key       string `json:"key"`
	Label     string `json:"label"`
	Dangerous bool   `json:"dangerous"`
}

type ExternalServiceRequirement struct {
	Key        string `json:"key"`
	Label      string `json:"label"`
	Status     string `json:"status"`
	Configured bool   `json:"configured"`
	Required   bool   `json:"required"`
	Sensitive  bool   `json:"sensitive,omitempty"`
	Source     string `json:"source,omitempty"`
	Hint       string `json:"hint,omitempty"`
}

type ExternalServiceStatus struct {
	Key               string                       `json:"key"`
	Name              string                       `json:"name"`
	Category          string                       `json:"category"`
	Status            string                       `json:"status"`
	Mode              string                       `json:"mode"`
	Message           string                       `json:"message"`
	Configured        bool                         `json:"configured"`
	Sandbox           bool                         `json:"sandbox"`
	ProductionBlocked bool                         `json:"production_blocked"`
	LastTestAt        *time.Time                   `json:"last_test_at,omitempty"`
	LastResult        string                       `json:"last_result,omitempty"`
	Actions           []ExternalServiceAction      `json:"actions"`
	Requirements      []ExternalServiceRequirement `json:"requirements,omitempty"`
	Detail            map[string]interface{}       `json:"detail,omitempty"`
}

type ExternalServicesCenterResponse struct {
	Services                 []ExternalServiceStatus       `json:"services"`
	SandboxCredentialMatrix  []SandboxCredentialMatrixItem `json:"sandbox_credential_matrix"`
	SandboxCredentialHandoff SandboxCredentialHandoff      `json:"sandbox_credential_handoff"`
	RecentTests              []ExternalServiceTestRecord   `json:"recent_tests"`
	SandboxOrders            []RechargeOrderRecord         `json:"sandbox_orders"`
	UpdatedAt                time.Time                     `json:"updated_at"`
}

type SandboxCredentialField struct {
	Key        string `json:"key"`
	Label      string `json:"label"`
	Status     string `json:"status"`
	Configured bool   `json:"configured"`
	Required   bool   `json:"required"`
	Sensitive  bool   `json:"sensitive"`
	Entry      string `json:"entry"`
	Source     string `json:"source"`
	Hint       string `json:"hint"`
}

type SandboxCredentialMatrixItem struct {
	Key               string                   `json:"key"`
	Name              string                   `json:"name"`
	Category          string                   `json:"category"`
	Status            string                   `json:"status"`
	Summary           string                   `json:"summary"`
	TestAction        string                   `json:"test_action"`
	NextAction        string                   `json:"next_action"`
	ConfigPage        string                   `json:"config_page"`
	TestPage          string                   `json:"test_page"`
	RequiredMissing   int                      `json:"required_missing"`
	SensitiveFields   int                      `json:"sensitive_fields"`
	ServerEnvFields   int                      `json:"server_env_fields"`
	AdminConfigFields int                      `json:"admin_config_fields"`
	Fields            []SandboxCredentialField `json:"fields"`
}

type SandboxCredentialHandoffItem struct {
	Key                 string                   `json:"key"`
	Name                string                   `json:"name"`
	Category            string                   `json:"category"`
	Status              string                   `json:"status"`
	RequiredMissing     int                      `json:"required_missing"`
	OptionalMissing     int                      `json:"optional_missing"`
	SensitiveFields     int                      `json:"sensitive_fields"`
	ServerEnvFields     int                      `json:"server_env_fields"`
	AdminConfigFields   int                      `json:"admin_config_fields"`
	MissingRequired     []SandboxCredentialField `json:"missing_required"`
	MissingOptional     []SandboxCredentialField `json:"missing_optional"`
	RequiredFromUser    []string                 `json:"required_from_user"`
	ServerEnvRequired   []string                 `json:"server_env_required"`
	AdminConfigRequired []string                 `json:"admin_config_required"`
	NextAction          string                   `json:"next_action"`
	LocalFallback       string                   `json:"local_fallback"`
}

type SandboxCredentialHandoff struct {
	Ready                  bool                           `json:"ready"`
	Status                 string                         `json:"status"`
	Title                  string                         `json:"title"`
	Message                string                         `json:"message"`
	Services               int                            `json:"services"`
	MissingRequired        int                            `json:"missing_required"`
	MissingOptional        int                            `json:"missing_optional"`
	SensitiveFields        int                            `json:"sensitive_fields"`
	ServerEnvFields        int                            `json:"server_env_fields"`
	AdminConfigFields      int                            `json:"admin_config_fields"`
	Items                  []SandboxCredentialHandoffItem `json:"items"`
	RequiredOperatorChecks []string                       `json:"required_operator_checks"`
	GeneratedAt            time.Time                      `json:"generated_at"`
}

type ExternalServiceTestRecord struct {
	ID        int64                  `json:"id"`
	Service   string                 `json:"service"`
	Action    string                 `json:"action"`
	Status    string                 `json:"status"`
	Mode      string                 `json:"mode"`
	Message   string                 `json:"message"`
	Actor     string                 `json:"actor"`
	IP        string                 `json:"ip"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
}

type ExternalServiceTestRequest struct {
	Service    string `json:"service"`
	Action     string `json:"action"`
	ProviderID string `json:"provider_id"`
	BackendID  string `json:"backend_id"`
}

type ExternalServiceTestResponse struct {
	OK                bool                      `json:"ok"`
	Service           string                    `json:"service"`
	Action            string                    `json:"action"`
	Status            string                    `json:"status"`
	Mode              string                    `json:"mode"`
	Message           string                    `json:"message"`
	ProductionBlocked bool                      `json:"production_blocked"`
	Metadata          map[string]interface{}    `json:"metadata,omitempty"`
	Record            ExternalServiceTestRecord `json:"record"`
}

type SandboxPaymentOrderRequest struct {
	ProviderID string  `json:"provider_id"`
	Amount     float64 `json:"amount"`
}

type SandboxPaymentCallbackRequest struct {
	OrderNo    string  `json:"order_no"`
	ProviderID string  `json:"provider_id"`
	Amount     float64 `json:"amount,omitempty"`
	Timestamp  int64   `json:"timestamp,omitempty"`
	Nonce      string  `json:"nonce,omitempty"`
	Signature  string  `json:"signature,omitempty"`
}

type SandboxPaymentActionResponse struct {
	OK       bool                      `json:"ok"`
	Status   string                    `json:"status"`
	Mode     string                    `json:"mode"`
	Message  string                    `json:"message"`
	Order    *RechargeOrderRecord      `json:"order,omitempty"`
	Record   ExternalServiceTestRecord `json:"record"`
	Callback map[string]interface{}    `json:"callback,omitempty"`
}

func BuildExternalServicesCenterResponse(config PublicSiteConfig, tests []ExternalServiceTestRecord, orders []RechargeOrderRecord) ExternalServicesCenterResponse {
	services := []ExternalServiceStatus{
		buildPaymentServiceStatus(config),
		buildModelServiceStatus(config),
		buildStorageServiceStatus(config),
		buildSMTPServiceStatus(config),
		buildSMSServiceStatus(config),
		buildErrorTrackingServiceStatus(config),
		buildAnalyticsServiceStatus(config),
	}

	for index := range services {
		if services[index].Status == "ready" && missingExternalRequiredRequirementCount(services[index]) > 0 {
			services[index].Status = "warning"
		}
		if record, ok := latestExternalServiceTestByService(tests, services[index].Key); ok {
			testedAt := record.CreatedAt
			services[index].LastTestAt = &testedAt
			services[index].LastResult = record.Message
			if record.Status == "blocked" || record.Status == "warning" {
				services[index].Status = record.Status
			}
			if services[index].Key == "storage" && record.Status == "ready" && !storageTestMatchesConfig(record, config.OperationsSettings.Storage) {
				services[index].Status = "warning"
				services[index].LastResult = "存储配置已变化，请重新执行权限检查。"
			}
		}
	}
	matrix := BuildSandboxCredentialMatrix(config)

	return ExternalServicesCenterResponse{
		Services:                 services,
		SandboxCredentialMatrix:  matrix,
		SandboxCredentialHandoff: BuildSandboxCredentialHandoff(matrix),
		RecentTests:              firstExternalServiceTests(tests, 20),
		SandboxOrders:            firstRechargeOrders(orders, 10),
		UpdatedAt:                time.Now(),
	}
}

func BuildSandboxCredentialMatrix(config PublicSiteConfig) []SandboxCredentialMatrixItem {
	backend, modelConfigured := firstSandboxModelBackend(config)
	paymentProductionOn := config.OperationsSettings.ExternalServices.PaymentServiceEnabled
	modelProductionOn := config.OperationsSettings.ExternalServices.ModelServiceEnabled || EnvBool("MODEL_SERVICE_ENABLED", false)
	storage := config.OperationsSettings.Storage
	notification := config.OperationsSettings.Notification
	external := config.OperationsSettings.ExternalServices

	return []SandboxCredentialMatrixItem{
		buildSandboxCredentialItem("payment", "支付沙箱", "交易", "支付测试 / 沙箱下单 / 模拟回调", "/admin/config-center", "/admin/external-services", []SandboxCredentialField{
			sandboxRequiredField("payment_sandbox_env", "PAYMENT_SANDBOX_ENABLED", PaymentSandboxEnabled(), false, "服务器环境变量", ".env.preprod", "预生产必须为 true，生产另行确认。"),
			sandboxRequiredField("payment_provider_mode", "PAYMENT_PROVIDER_MODE", strings.EqualFold(strings.TrimSpace(os.Getenv("PAYMENT_PROVIDER_MODE")), "sandbox") || strings.TrimSpace(os.Getenv("PAYMENT_PROVIDER_MODE")) == "", false, "服务器环境变量", ".env.preprod", "预生产保持 sandbox 或留空。"),
			sandboxRequiredField("payment_sandbox_admin", "后台支付沙箱", config.OperationsSettings.Payment.SandboxEnabled, false, "后台配置", "配置中心", "支付配置里开启沙箱。"),
			sandboxRequiredField("payment_enabled", "支付开关", config.OperationsSettings.Payment.Enabled, false, "后台配置", "配置中心", "充值页需要开启。"),
			sandboxRequiredField("provider_enabled", "支付渠道", enabledPaymentProviderCount(config) > 0, false, "后台配置", "配置中心", "至少启用一个沙箱渠道。"),
			sandboxRequiredField("provider_app_id", "应用 ID", anyEnabledPaymentProvider(config, func(provider PaymentProviderConfig) bool { return hasTrimmedValue(provider.AppID) }), false, "后台配置", "支付沙箱", "填沙箱应用 ID。"),
			sandboxRequiredField("provider_merchant", "商户号", anyEnabledPaymentProvider(config, func(provider PaymentProviderConfig) bool { return hasTrimmedValue(provider.MerchantID) }), false, "后台配置", "支付沙箱", "填沙箱商户号。"),
			sandboxRequiredField("provider_api_key", "支付密钥", anyEnabledPaymentProvider(config, func(provider PaymentProviderConfig) bool { return hasTrimmedValue(provider.APIKey) }), true, "后台加密", "支付沙箱", "前端只显示脱敏值。"),
			sandboxRequiredField("callback_url", "回调地址", anyEnabledPaymentProvider(config, func(provider PaymentProviderConfig) bool { return hasTrimmedValue(provider.NotifyURL) }), false, "后台配置", "配置中心", "用于回调验签演练。"),
			sandboxRequiredField("production_guard", "真实扣款保护", !paymentProductionOn, false, "后台配置", "配置中心", "未单独确认前保持关闭。"),
		}),
		buildSandboxCredentialItem("model", "模型沙箱", "AI", "模型探测", "/admin/config-center", "/admin/external-services", []SandboxCredentialField{
			sandboxRequiredField("model_service_env_guard", "MODEL_SERVICE_ENABLED", !EnvBool("MODEL_SERVICE_ENABLED", false), false, "服务器环境变量", ".env.preprod", "预生产保持 false。"),
			sandboxRequiredField("sub2api_key_mode_guard", "SUB2API_API_KEY_MODE_ENABLED", !EnvBool("SUB2API_API_KEY_MODE_ENABLED", false), false, "服务器环境变量", ".env.preprod", "未确认前保持 false。"),
			sandboxRequiredField("admin_model_guard", "后台生产模型开关", !config.OperationsSettings.ExternalServices.ModelServiceEnabled, false, "后台配置", "配置中心", "联调只做沙箱探测。"),
			sandboxRequiredField("backend_enabled", "模型节点", enabledModelBackendCount(config) > 0, false, "后台配置", "配置中心", "至少启用一个节点。"),
			sandboxRequiredField("base_url", "沙箱 Base URL", modelConfigured && hasTrimmedValue(backend.BaseURL), false, "后台配置", "模型沙箱", "填测试环境地址。"),
			sandboxRequiredField("model_code", "模型编号", modelConfigured && hasTrimmedValue(backend.ModelCode), false, "后台配置", "模型沙箱", "用于路由探测。"),
			sandboxOptionalField("api_key", "模型密钥", modelConfigured && hasTrimmedValue(backend.APIKey), true, "后台加密", "模型沙箱", "真实沙箱调用前填写。"),
			sandboxRequiredField("production_guard", "生产模型保护", !modelProductionOn, false, "后台配置/服务器", "配置中心/.env.preprod", "不调用生产模型。"),
		}),
		buildSandboxCredentialItem("storage", "对象存储沙箱", "文件", "存储检查", "/admin/config-center", "/admin/external-services", []SandboxCredentialField{
			sandboxRequiredField("object_storage_env", "OBJECT_STORAGE_SANDBOX_ENABLED", EnvBool("OBJECT_STORAGE_SANDBOX_ENABLED", false) || storage.ObjectStorageEnabled, false, "服务器环境变量", ".env.preprod", "预生产建议开启 MinIO/S3 沙箱。"),
			sandboxRequiredField("object_enabled", "对象存储开关", storage.ObjectStorageEnabled, false, "后台配置", "配置中心", "开启后测试写入并删除测试文件。"),
			sandboxRequiredField("provider", "存储供应商", hasTrimmedValue(storage.ObjectStorageProvider) || hasTrimmedValue(envOr("OBJECT_STORAGE_PROVIDER", "")), false, "后台配置/服务器", "配置中心/.env.preprod", "MinIO/S3/OSS。"),
			sandboxRequiredField("endpoint", "Endpoint", hasTrimmedValue(storage.Endpoint), false, "后台配置/服务器", "对象存储沙箱", "如 http://minio:9000。"),
			sandboxRequiredField("bucket", "Bucket", hasTrimmedValue(storage.Bucket), false, "后台配置/服务器", "对象存储沙箱", "测试桶。"),
			sandboxRequiredField("access_key", "AccessKey", hasTrimmedValue(storage.AccessKey), true, "后台加密/服务器", "对象存储沙箱", "前端脱敏。"),
			sandboxRequiredField("secret_key", "SecretKey", hasTrimmedValue(storage.SecretKey), true, "后台加密/服务器", "对象存储沙箱", "前端脱敏。"),
			sandboxOptionalField("cdn_domain", "CDN 域名", hasTrimmedValue(storage.CDNDomain), false, "后台配置", "配置中心", "上线后再填。"),
		}),
		buildSandboxCredentialItem("smtp", "SMTP 沙箱", "通知", "SMTP 测试", "/admin/config-center", "/admin/external-services", []SandboxCredentialField{
			sandboxRequiredField("smtp_sandbox_env", "SMTP_SANDBOX_ENABLED", EnvBool("SMTP_SANDBOX_ENABLED", false), false, "服务器环境变量", ".env.preprod", "预生产投递到 Mailpit。"),
			sandboxRequiredField("smtp_enabled", "SMTP 开关", notification.SMTPEnabled, false, "后台配置", "配置中心", "开启邮件通知。"),
			sandboxRequiredField("smtp_host", "SMTP 主机", hasTrimmedValue(notification.SMTPHost) || hasTrimmedValue(envOr("SMTP_SANDBOX_HOST", "")), false, "后台配置/服务器", "邮件沙箱", "Mailpit 或 SMTP 沙箱地址。"),
			sandboxRequiredField("smtp_port", "SMTP 端口", notification.SMTPPort > 0 || EnvInt("SMTP_SANDBOX_PORT", 0) > 0, false, "后台配置/服务器", "邮件沙箱", "常用 1025/465/587。"),
			sandboxRequiredField("smtp_sender", "发件人", hasTrimmedValue(notification.SMTPSender), false, "后台配置", "配置中心", "通知邮件发件地址。"),
			sandboxOptionalField("smtp_username", "SMTP 账号", hasTrimmedValue(notification.SMTPUsername), true, "后台加密", "邮件沙箱", "Mailpit 可为空。"),
			sandboxOptionalField("smtp_password", "SMTP 密码", hasTrimmedValue(notification.SMTPPassword), true, "后台加密", "邮件沙箱", "前端脱敏。"),
		}),
		buildSandboxCredentialItem("sms", "短信沙箱", "通知", "短信测试", "/admin/config-center", "/admin/external-services", []SandboxCredentialField{
			sandboxOptionalField("sms_enabled", "短信开关", notification.SMSEnabled, false, "后台配置", "配置中心", "联调阶段可关闭。"),
			sandboxField("sms_provider", "短信供应商", hasTrimmedValue(notification.SMSProvider), notification.SMSEnabled, false, "后台配置", "短信沙箱", "如阿里云短信。"),
			sandboxField("sms_sign", "短信签名", hasTrimmedValue(notification.SMSSignName), notification.SMSEnabled, false, "后台配置", "短信沙箱", "只做字段检查。"),
			sandboxField("sms_access_key", "AccessKey", hasTrimmedValue(notification.SMSAccessKey), notification.SMSEnabled, true, "后台加密", "短信沙箱", "不真实发送商业短信。"),
			sandboxField("sms_secret", "SecretKey", hasTrimmedValue(notification.SMSSecret), notification.SMSEnabled, true, "后台加密", "短信沙箱", "前端脱敏。"),
		}),
		buildSandboxCredentialItem("error_tracking", "错误追踪", "监控", "DSN 检查", "/admin/config-center", "/admin/external-services", []SandboxCredentialField{
			sandboxOptionalField("error_tracking_enabled", "错误追踪开关", external.ErrorTrackingEnabled, false, "后台配置", "配置中心", "预生产可先关闭。"),
			sandboxField("dsn", "DSN", hasTrimmedValue(external.ErrorTrackingDSN) || hasTrimmedValue(os.Getenv("APP_ERROR_TRACKING_DSN")), external.ErrorTrackingEnabled, true, "后台加密/服务器", "错误追踪沙箱", "只检查 DSN，不上报真实异常。"),
		}),
		buildSandboxCredentialItem("analytics", "统计分析", "监控", "统计检查", "/admin/config-center", "/admin/external-services", []SandboxCredentialField{
			sandboxOptionalField("analytics_enabled", "统计开关", external.AnalyticsEnabled, false, "后台配置", "配置中心", "预生产可先关闭。"),
			sandboxField("provider", "统计供应商", hasTrimmedValue(external.AnalyticsProvider), external.AnalyticsEnabled, false, "后台配置", "统计沙箱", "如 GA/Matomo。"),
			sandboxField("site_id", "站点 ID", hasTrimmedValue(external.AnalyticsSiteID), external.AnalyticsEnabled, false, "后台配置", "统计沙箱", "只做配置检查。"),
			sandboxOptionalField("token", "统计 Token", hasTrimmedValue(external.AnalyticsToken), true, "后台加密", "统计沙箱", "需要服务端上报时填写。"),
		}),
	}
}

func BuildSandboxCredentialHandoff(matrix []SandboxCredentialMatrixItem) SandboxCredentialHandoff {
	handoff := SandboxCredentialHandoff{
		Ready:       true,
		Status:      "ready",
		Title:       "真实沙箱待提供清单",
		Message:     "必填项已齐，可接入真实沙箱后跑 UAT。",
		Services:    len(matrix),
		Items:       make([]SandboxCredentialHandoffItem, 0, len(matrix)),
		GeneratedAt: time.Now(),
		RequiredOperatorChecks: []string{
			"真实密钥不要写进代码或仓库文档。",
			"服务器变量只放 .env.preprod，并执行 chmod 600。",
			"后台敏感字段通过配置中心保存，前端只看脱敏值。",
			"支付、模型、短信保持沙箱或测试模式。",
			"真实沙箱密钥到位后先测试连接，再跑 UAT 一键演练。",
			"验收包和归档校验通过后再交付管理员复核。",
		},
	}
	for _, item := range matrix {
		handoffItem := SandboxCredentialHandoffItem{
			Key:               item.Key,
			Name:              item.Name,
			Category:          item.Category,
			Status:            item.Status,
			RequiredMissing:   item.RequiredMissing,
			SensitiveFields:   item.SensitiveFields,
			ServerEnvFields:   item.ServerEnvFields,
			AdminConfigFields: item.AdminConfigFields,
			NextAction:        "执行测试连接并归档结果。",
			LocalFallback:     sandboxCredentialLocalFallback(item.Key),
		}
		for _, field := range item.Fields {
			if field.Sensitive {
				handoff.SensitiveFields++
			}
			if strings.Contains(field.Entry, "服务器") {
				handoff.ServerEnvFields++
			}
			if strings.Contains(field.Entry, "后台") {
				handoff.AdminConfigFields++
			}
			if field.Configured {
				continue
			}
			if field.Required {
				handoffItem.MissingRequired = append(handoffItem.MissingRequired, field)
				handoffItem.RequiredFromUser = append(handoffItem.RequiredFromUser, sandboxCredentialFieldSummary(field))
				if strings.Contains(field.Entry, "服务器") {
					handoffItem.ServerEnvRequired = append(handoffItem.ServerEnvRequired, sandboxCredentialFieldSummary(field))
				}
				if strings.Contains(field.Entry, "后台") {
					handoffItem.AdminConfigRequired = append(handoffItem.AdminConfigRequired, sandboxCredentialFieldSummary(field))
				}
				continue
			}
			handoffItem.MissingOptional = append(handoffItem.MissingOptional, field)
		}
		handoffItem.OptionalMissing = len(handoffItem.MissingOptional)
		if len(handoffItem.MissingRequired) > 0 {
			handoffItem.Status = "warning"
			handoffItem.NextAction = "补齐必填沙箱参数后再测试。"
		} else if handoffItem.OptionalMissing > 0 {
			handoffItem.Status = "info"
			handoffItem.NextAction = "可先跑 UAT，交付前补齐可选项。"
		}
		handoff.MissingRequired += len(handoffItem.MissingRequired)
		handoff.MissingOptional += len(handoffItem.MissingOptional)
		handoff.Items = append(handoff.Items, handoffItem)
	}
	if handoff.MissingRequired > 0 {
		handoff.Ready = false
		handoff.Status = "warning"
		handoff.Message = fmt.Sprintf("还有 %d 个真实沙箱必填项待提供，可先用本地沙箱完成等价演练。", handoff.MissingRequired)
	} else if handoff.MissingOptional > 0 {
		handoff.Status = "info"
		handoff.Message = fmt.Sprintf("必填项已齐，另有 %d 个可选项可在交付前补齐。", handoff.MissingOptional)
	}
	return handoff
}

func sandboxCredentialFieldSummary(field SandboxCredentialField) string {
	return fmt.Sprintf("%s（%s / %s）", field.Label, field.Entry, field.Source)
}

func sandboxCredentialLocalFallback(key string) string {
	switch key {
	case "payment":
		return "可继续用本地沙箱支付，不真实扣款。"
	case "model":
		return "可继续做模型路由探测，不调用生产模型。"
	case "storage":
		return "可继续用 MinIO 或本地对象存储沙箱。"
	case "smtp":
		return "可继续用 Mailpit 或 SMTP 沙箱。"
	case "sms":
		return "可保持占位，不发送商业短信。"
	case "error_tracking":
		return "可先关闭错误追踪，不阻塞 UAT。"
	case "analytics":
		return "可先关闭统计分析，不阻塞 UAT。"
	default:
		return "可继续使用本地沙箱占位完成等价演练。"
	}
}

func firstSandboxModelBackend(config PublicSiteConfig) (ModelBackendConfig, bool) {
	backend, err := PickBackend(config.ModelRouting, "image_generate")
	return backend, err == nil
}

func sandboxRequiredField(key string, label string, configured bool, sensitive bool, entry string, source string, hint string) SandboxCredentialField {
	return sandboxField(key, label, configured, true, sensitive, entry, source, hint)
}

func sandboxOptionalField(key string, label string, configured bool, sensitive bool, entry string, source string, hint string) SandboxCredentialField {
	return sandboxField(key, label, configured, false, sensitive, entry, source, hint)
}

func sandboxField(key string, label string, configured bool, required bool, sensitive bool, entry string, source string, hint string) SandboxCredentialField {
	status := "ready"
	if !configured {
		status = "optional"
		if required {
			status = "missing"
		}
	}
	return SandboxCredentialField{
		Key:        key,
		Label:      label,
		Status:     status,
		Configured: configured,
		Required:   required,
		Sensitive:  sensitive,
		Entry:      entry,
		Source:     source,
		Hint:       hint,
	}
}

func buildSandboxCredentialItem(key string, name string, category string, testAction string, configPage string, testPage string, fields []SandboxCredentialField) SandboxCredentialMatrixItem {
	item := SandboxCredentialMatrixItem{
		Key:        key,
		Name:       name,
		Category:   category,
		TestAction: testAction,
		ConfigPage: configPage,
		TestPage:   testPage,
		Fields:     fields,
		Status:     "ready",
		Summary:    "字段已具备，可做沙箱联调。",
		NextAction: "执行测试并归档结果。",
	}
	optionalMissing := 0
	for _, field := range fields {
		if field.Required && field.Status == "missing" {
			item.RequiredMissing++
		}
		if field.Sensitive {
			item.SensitiveFields++
		}
		if strings.Contains(field.Entry, "服务器") {
			item.ServerEnvFields++
		}
		if strings.Contains(field.Entry, "后台") {
			item.AdminConfigFields++
		}
		if !field.Required && field.Status == "optional" {
			optionalMissing++
		}
	}
	if item.RequiredMissing > 0 {
		item.Status = "warning"
		item.Summary = fmt.Sprintf("%d 项必填待补。", item.RequiredMissing)
		item.NextAction = "补齐必填字段后再测试。"
	} else if optionalMissing > 0 {
		item.Status = "info"
		item.Summary = fmt.Sprintf("%d 项可选待补，不阻塞 UAT。", optionalMissing)
	}
	return item
}

func BuildExternalServiceTestResult(config PublicSiteConfig, req ExternalServiceTestRequest, actor string, ip string) ExternalServiceTestRecord {
	service := normalizeExternalServiceKey(req.Service)
	action := strings.TrimSpace(req.Action)
	if action == "" {
		action = "connection"
	}

	record := ExternalServiceTestRecord{
		Service:   service,
		Action:    action,
		Status:    "warning",
		Mode:      "local-check",
		Message:   "暂不支持该联调项。",
		Actor:     fallbackActor(actor),
		IP:        ip,
		Metadata:  map[string]interface{}{},
		CreatedAt: time.Now(),
	}

	switch service {
	case "payment":
		return buildPaymentTestResult(config, req, record)
	case "model":
		return buildModelTestResult(config, req, record)
	case "storage":
		return buildStorageTestResult(config, record)
	case "smtp":
		return buildSMTPTestResult(config, record)
	case "sms":
		return buildSMSTestResult(config, record)
	case "error_tracking":
		return buildErrorTrackingTestResult(config, record)
	case "analytics":
		return buildAnalyticsTestResult(config, record)
	default:
		record.Service = "unknown"
		record.Status = "warning"
		record.Message = "未识别的外部服务。"
		return record
	}
}

func (s *BusinessStateStore) RecordExternalServiceTest(record ExternalServiceTestRecord) ExternalServiceTestRecord {
	if record.CreatedAt.IsZero() {
		record.CreatedAt = time.Now()
	}
	if record.Actor == "" {
		record.Actor = "管理员"
	}
	if record.IP == "" {
		record.IP = "127.0.0.1"
	}
	if record.Status == "" {
		record.Status = "warning"
	}
	if record.Action == "" {
		record.Action = "connection"
	}
	_ = s.stateStore.Update(func(state *RuntimeState) {
		record.ID = state.ExternalServiceTestNextID
		state.ExternalServiceTestNextID++
		state.ExternalServiceTests = append([]ExternalServiceTestRecord{record}, state.ExternalServiceTests...)
		if len(state.ExternalServiceTests) > 160 {
			state.ExternalServiceTests = state.ExternalServiceTests[:160]
		}
		state.OperationLogs = append([]OperationLogRecord{{
			ID:        nextOperationLogID(state.OperationLogs),
			Actor:     record.Actor,
			Action:    "执行" + externalServiceDisplayName(record.Service) + "联调：" + record.Message,
			Module:    "外部服务联调",
			IP:        record.IP,
			CreatedAt: record.CreatedAt,
		}}, state.OperationLogs...)
		if len(state.OperationLogs) > 500 {
			state.OperationLogs = state.OperationLogs[:500]
		}
	})
	return record
}

func (s *BusinessStateStore) ListExternalServiceTests() []ExternalServiceTestRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return []ExternalServiceTestRecord{}
	}
	return state.ExternalServiceTests
}

func (s *BusinessStateStore) ListRecentRechargeOrders(limit int) []RechargeOrderRecord {
	state, err := s.stateStore.Load()
	if err != nil {
		return []RechargeOrderRecord{}
	}
	return firstRechargeOrders(state.RechargeOrders, limit)
}

func nextExternalServiceTestID(items []ExternalServiceTestRecord) int64 {
	var next int64 = 1
	for _, item := range items {
		if item.ID >= next {
			next = item.ID + 1
		}
	}
	return next
}

func maxExternalServiceTestID(items []ExternalServiceTestRecord) int64 {
	return nextExternalServiceTestID(items) - 1
}

func latestExternalServiceTestByService(tests []ExternalServiceTestRecord, service string) (ExternalServiceTestRecord, bool) {
	for _, record := range tests {
		if record.Service == service {
			return record, true
		}
	}
	return ExternalServiceTestRecord{}, false
}

func latestExternalServiceTestReady(tests []ExternalServiceTestRecord, services ...string) bool {
	for _, service := range services {
		if record, ok := latestExternalServiceTestByService(tests, service); ok && record.Status == "ready" {
			return true
		}
	}
	return false
}

func latestStorageTestReadyForConfig(tests []ExternalServiceTestRecord, storage StorageSettingsConfig) bool {
	record, ok := latestExternalServiceTestByService(tests, "storage")
	return ok && record.Status == "ready" && storageTestMatchesConfig(record, storage)
}

func storageTestMatchesConfig(record ExternalServiceTestRecord, storage StorageSettingsConfig) bool {
	metadata := record.Metadata
	if metadata == nil {
		return false
	}
	writeTest := boolFromAny(metadata["write_test"])
	if !writeTest {
		return false
	}
	objectEnabled := boolFromAny(metadata["object_enabled"])
	provider := strings.ToLower(strings.TrimSpace(stringFromAny(metadata["provider"])))
	if storage.ObjectStorageEnabled {
		return objectEnabled && provider != "" && provider != "local" && boolFromAny(metadata["deleted"])
	}
	return !objectEnabled && provider == "local"
}

func firstExternalServiceTests(items []ExternalServiceTestRecord, limit int) []ExternalServiceTestRecord {
	if limit <= 0 || len(items) <= limit {
		return items
	}
	return items[:limit]
}

func missingExternalRequiredRequirementCount(service ExternalServiceStatus) int {
	count := 0
	for _, item := range service.Requirements {
		if item.Required && item.Status == "missing" {
			count++
		}
	}
	return count
}

func externalRequirement(key string, label string, configured bool, required bool, sensitive bool, source string, hint string) ExternalServiceRequirement {
	status := "ready"
	if !configured {
		status = "missing"
		if !required {
			status = "optional"
		}
	}
	return ExternalServiceRequirement{
		Key:        key,
		Label:      label,
		Status:     status,
		Configured: configured,
		Required:   required,
		Sensitive:  sensitive,
		Source:     source,
		Hint:       hint,
	}
}

func externalOptionalRequirement(key string, label string, configured bool, sensitive bool, source string, hint string) ExternalServiceRequirement {
	return externalRequirement(key, label, configured, false, sensitive, source, hint)
}

func externalRequiredRequirement(key string, label string, configured bool, sensitive bool, source string, hint string) ExternalServiceRequirement {
	return externalRequirement(key, label, configured, true, sensitive, source, hint)
}

func hasTrimmedValue(value string) bool {
	return strings.TrimSpace(value) != ""
}

func anyEnabledPaymentProvider(config PublicSiteConfig, match func(PaymentProviderConfig) bool) bool {
	for _, provider := range config.OperationsSettings.Payment.Providers {
		if provider.Enabled && match(provider) {
			return true
		}
	}
	return false
}

func paymentServiceRequirements(config PublicSiteConfig) []ExternalServiceRequirement {
	sandbox := PaymentSandboxRuntimeEnabled(config)
	return []ExternalServiceRequirement{
		externalRequiredRequirement("payment_enabled", "支付开关", config.OperationsSettings.Payment.Enabled, false, "后台配置", "充值页需要开启"),
		externalRequiredRequirement("payment_sandbox", "沙箱模式", sandbox, false, "后台配置/服务器", "联调阶段必须开启"),
		externalRequiredRequirement("provider_enabled", "支付渠道", enabledPaymentProviderCount(config) > 0, false, "后台配置", "至少启用一个渠道"),
		externalRequiredRequirement("provider_app_id", "应用 ID", anyEnabledPaymentProvider(config, func(provider PaymentProviderConfig) bool {
			return hasTrimmedValue(provider.AppID)
		}), false, "支付沙箱", "填入沙箱应用 ID"),
		externalRequiredRequirement("provider_merchant", "商户号", anyEnabledPaymentProvider(config, func(provider PaymentProviderConfig) bool {
			return hasTrimmedValue(provider.MerchantID)
		}), false, "支付沙箱", "填入沙箱商户号"),
		externalRequiredRequirement("provider_api_key", "支付密钥", anyEnabledPaymentProvider(config, func(provider PaymentProviderConfig) bool {
			return hasTrimmedValue(provider.APIKey)
		}), true, "后台加密", "前端只显示脱敏值"),
		externalRequiredRequirement("callback_url", "回调地址", anyEnabledPaymentProvider(config, func(provider PaymentProviderConfig) bool {
			return hasTrimmedValue(provider.NotifyURL)
		}), false, "后台配置", "用于回调验签演练"),
		externalRequiredRequirement("production_guard", "真实扣款保护", !config.OperationsSettings.ExternalServices.PaymentServiceEnabled, false, "后台配置", "未确认前保持关闭"),
	}
}

func modelServiceRequirements(config PublicSiteConfig, backend ModelBackendConfig, configured bool, productionOn bool) []ExternalServiceRequirement {
	return []ExternalServiceRequirement{
		externalRequiredRequirement("backend_enabled", "模型节点", enabledModelBackendCount(config) > 0, false, "后台配置", "至少启用一个节点"),
		externalRequiredRequirement("base_url", "沙箱地址", configured && hasTrimmedValue(backend.BaseURL), false, "模型沙箱", "填写测试环境 Base URL"),
		externalRequiredRequirement("model_code", "模型编号", configured && hasTrimmedValue(backend.ModelCode), false, "后台配置", "用于路由探测"),
		externalOptionalRequirement("api_key", "模型密钥", configured && hasTrimmedValue(backend.APIKey), true, "后台加密", "真实沙箱调用前填写"),
		externalRequiredRequirement("production_guard", "生产模型保护", !productionOn, false, "后台配置/服务器", "联调默认不调用生产模型"),
	}
}

func storageServiceRequirements(storage StorageSettingsConfig) []ExternalServiceRequirement {
	objectOn := storage.ObjectStorageEnabled
	return []ExternalServiceRequirement{
		externalRequiredRequirement("driver", "存储模式", hasTrimmedValue(storage.Driver), false, "后台配置", "本地或对象存储"),
		externalOptionalRequirement("object_enabled", "对象存储开关", objectOn, false, "后台配置", "预生产建议接 MinIO/S3"),
		externalRequirement("endpoint", "Endpoint", hasTrimmedValue(storage.Endpoint), objectOn, false, "对象存储沙箱", "对象存储开启时必填"),
		externalRequirement("bucket", "Bucket", hasTrimmedValue(storage.Bucket), objectOn, false, "对象存储沙箱", "测试桶或预生产桶"),
		externalRequirement("access_key", "AccessKey", hasTrimmedValue(storage.AccessKey), objectOn, true, "后台加密", "前端只显示脱敏值"),
		externalRequirement("secret_key", "SecretKey", hasTrimmedValue(storage.SecretKey), objectOn, true, "后台加密", "前端只显示脱敏值"),
		externalOptionalRequirement("cdn_domain", "CDN 域名", hasTrimmedValue(storage.CDNDomain), false, "后台配置", "上线后用于图片访问"),
	}
}

func smtpServiceRequirements(notification NotificationSettingsConfig) []ExternalServiceRequirement {
	return []ExternalServiceRequirement{
		externalRequiredRequirement("smtp_enabled", "SMTP 开关", notification.SMTPEnabled, false, "后台配置", "订单和任务通知需要"),
		externalRequirement("smtp_host", "SMTP 主机", hasTrimmedValue(notification.SMTPHost), notification.SMTPEnabled, false, "邮件沙箱", "Mailpit 或 SMTP 沙箱地址"),
		externalRequirement("smtp_port", "SMTP 端口", notification.SMTPPort > 0, notification.SMTPEnabled, false, "邮件沙箱", "常用 1025/465/587"),
		externalRequirement("smtp_sender", "发件人", hasTrimmedValue(notification.SMTPSender), notification.SMTPEnabled, false, "后台配置", "通知邮件发件地址"),
		externalOptionalRequirement("smtp_username", "账号", hasTrimmedValue(notification.SMTPUsername), true, "后台加密", "沙箱可为空"),
		externalOptionalRequirement("smtp_password", "密码", hasTrimmedValue(notification.SMTPPassword), true, "后台加密", "前端只显示脱敏值"),
		externalOptionalRequirement("smtp_sandbox_env", "沙箱投递", EnvBool("SMTP_SANDBOX_ENABLED", false), false, "服务器环境", "开启后投递到 Mailpit"),
	}
}

func smsServiceRequirements(notification NotificationSettingsConfig) []ExternalServiceRequirement {
	return []ExternalServiceRequirement{
		externalOptionalRequirement("sms_enabled", "短信开关", notification.SMSEnabled, false, "后台配置", "联调阶段可关闭"),
		externalRequirement("sms_provider", "短信供应商", hasTrimmedValue(notification.SMSProvider), notification.SMSEnabled, false, "后台配置", "如阿里云短信"),
		externalRequirement("sms_sign", "短信签名", hasTrimmedValue(notification.SMSSignName), notification.SMSEnabled, false, "后台配置", "仅做字段检查"),
		externalRequirement("sms_access_key", "AccessKey", hasTrimmedValue(notification.SMSAccessKey), notification.SMSEnabled, true, "后台加密", "不真实发送商业短信"),
		externalRequirement("sms_secret", "SecretKey", hasTrimmedValue(notification.SMSSecret), notification.SMSEnabled, true, "后台加密", "前端只显示脱敏值"),
	}
}

func errorTrackingServiceRequirements(external ExternalServicesSettingsConfig) []ExternalServiceRequirement {
	return []ExternalServiceRequirement{
		externalOptionalRequirement("error_tracking_enabled", "错误追踪开关", external.ErrorTrackingEnabled, false, "后台配置", "预生产可先关闭"),
		externalRequirement("dsn", "DSN", hasTrimmedValue(external.ErrorTrackingDSN), external.ErrorTrackingEnabled, true, "后台加密", "只做 DSN 格式检查"),
	}
}

func analyticsServiceRequirements(external ExternalServicesSettingsConfig) []ExternalServiceRequirement {
	return []ExternalServiceRequirement{
		externalOptionalRequirement("analytics_enabled", "统计开关", external.AnalyticsEnabled, false, "后台配置", "预生产可先关闭"),
		externalRequirement("provider", "统计供应商", hasTrimmedValue(external.AnalyticsProvider), external.AnalyticsEnabled, false, "后台配置", "如 GA/Matomo"),
		externalRequirement("site_id", "站点 ID", hasTrimmedValue(external.AnalyticsSiteID), external.AnalyticsEnabled, false, "后台配置", "只做配置检查"),
		externalOptionalRequirement("token", "统计 Token", hasTrimmedValue(external.AnalyticsToken), true, "后台加密", "需要服务端上报时填写"),
	}
}

func buildPaymentServiceStatus(config PublicSiteConfig) ExternalServiceStatus {
	configured := config.OperationsSettings.Payment.Enabled && enabledPaymentProviderCount(config) > 0
	sandbox := PaymentSandboxRuntimeEnabled(config)
	status := "ready"
	message := "支付沙箱可联调，真实扣款已保护。"
	if !configured {
		status = "warning"
		message = "支付渠道未完整配置。"
	} else if !sandbox {
		status = "blocked"
		message = "沙箱不可用，真实扣款路径已拦截。"
	}
	return ExternalServiceStatus{
		Key:               "payment",
		Name:              "支付服务",
		Category:          "交易",
		Status:            status,
		Mode:              "sandbox-only",
		Message:           message,
		Configured:        configured,
		Sandbox:           sandbox,
		ProductionBlocked: !config.OperationsSettings.ExternalServices.PaymentServiceEnabled || !sandbox,
		Actions: []ExternalServiceAction{
			{Key: "connection", Label: "支付测试"},
			{Key: "sandbox_order", Label: "沙箱下单"},
			{Key: "simulate_callback", Label: "模拟回调", Dangerous: true},
		},
		Requirements: paymentServiceRequirements(config),
		Detail: map[string]interface{}{
			"enabled_providers": enabledPaymentProviderCount(config),
			"order_timeout":     config.OperationsSettings.Payment.OrderTimeoutMinutes,
		},
	}
}

func buildModelServiceStatus(config PublicSiteConfig) ExternalServiceStatus {
	backend, err := PickBackend(config.ModelRouting, "image_generate")
	configured := err == nil
	productionOn := config.OperationsSettings.ExternalServices.ModelServiceEnabled || EnvBool("MODEL_SERVICE_ENABLED", false)
	status := "ready"
	message := "模型路由可探测，本次不会调用真实生产模型。"
	if !configured {
		status = "warning"
		message = "缺少可用生图模型节点。"
	} else if productionOn {
		status = "warning"
		message = "模型生产开关已开启，联调仍只做路由探测。"
	}
	detail := map[string]interface{}{
		"enabled_backends": enabledModelBackendCount(config),
	}
	if configured {
		detail["backend_id"] = backend.ID
		detail["backend_name"] = backend.Name
		detail["model"] = backend.ModelCode
	}
	return ExternalServiceStatus{
		Key:               "model",
		Name:              "模型服务",
		Category:          "AI",
		Status:            status,
		Mode:              "no-production-call",
		Message:           message,
		Configured:        configured,
		Sandbox:           !productionOn,
		ProductionBlocked: !productionOn,
		Actions:           []ExternalServiceAction{{Key: "route_probe", Label: "模型探测"}},
		Requirements:      modelServiceRequirements(config, backend, configured, productionOn),
		Detail:            detail,
	}
}

func buildStorageServiceStatus(config PublicSiteConfig) ExternalServiceStatus {
	storage := config.OperationsSettings.Storage
	configured := true
	status := "ready"
	message := "当前使用本地存储，上传目录会按配置检查。"
	mode := "local-storage"
	if storage.ObjectStorageEnabled {
		mode = "permission-check"
		configured = strings.TrimSpace(storage.Endpoint) != "" && strings.TrimSpace(storage.Bucket) != ""
		message = "对象存储字段已检查，本次不上传真实用户文件。"
		if !configured {
			status = "warning"
			message = "对象存储缺少 Endpoint 或 Bucket。"
		}
	}
	return ExternalServiceStatus{
		Key:          "storage",
		Name:         "对象存储",
		Category:     "文件",
		Status:       status,
		Mode:         mode,
		Message:      message,
		Configured:   configured,
		Sandbox:      true,
		Actions:      []ExternalServiceAction{{Key: "permission_check", Label: "存储检查"}},
		Requirements: storageServiceRequirements(storage),
		Detail: map[string]interface{}{
			"driver":        storage.Driver,
			"object_on":     storage.ObjectStorageEnabled,
			"bucket_set":    strings.TrimSpace(storage.Bucket) != "",
			"endpoint_set":  strings.TrimSpace(storage.Endpoint) != "",
			"cdn_set":       strings.TrimSpace(storage.CDNDomain) != "",
			"max_upload_mb": storage.MaxUploadMB,
		},
	}
}

func buildSMTPServiceStatus(config PublicSiteConfig) ExternalServiceStatus {
	notification := config.OperationsSettings.Notification
	configured := notification.SMTPEnabled && strings.TrimSpace(notification.SMTPHost) != "" && strings.TrimSpace(notification.SMTPSender) != "" && notification.SMTPPort > 0
	status := "ready"
	message := "SMTP 配置字段可检查，本次不会真实发送邮件。"
	if !notification.SMTPEnabled {
		status = "warning"
		message = "SMTP 未开启。"
	} else if !configured {
		status = "warning"
		message = "SMTP 主机、端口或发件人不完整。"
	}
	return ExternalServiceStatus{
		Key:          "smtp",
		Name:         "邮件 SMTP",
		Category:     "通知",
		Status:       status,
		Mode:         "dry-run",
		Message:      message,
		Configured:   configured,
		Sandbox:      true,
		Actions:      []ExternalServiceAction{{Key: "smtp_probe", Label: "SMTP 测试"}},
		Requirements: smtpServiceRequirements(notification),
		Detail: map[string]interface{}{
			"host_set":   strings.TrimSpace(notification.SMTPHost) != "",
			"sender_set": strings.TrimSpace(notification.SMTPSender) != "",
			"port":       notification.SMTPPort,
		},
	}
}

func buildSMSServiceStatus(config PublicSiteConfig) ExternalServiceStatus {
	notification := config.OperationsSettings.Notification
	configured := notification.SMSEnabled && strings.TrimSpace(notification.SMSProvider) != "" && strings.TrimSpace(notification.SMSSignName) != ""
	status := "ready"
	message := "短信配置可检查，本次不会发送商业短信。"
	if !notification.SMSEnabled {
		status = "warning"
		message = "短信服务未开启。"
	} else if !configured {
		status = "warning"
		message = "短信供应商或签名不完整。"
	}
	return ExternalServiceStatus{
		Key:          "sms",
		Name:         "短信服务",
		Category:     "通知",
		Status:       status,
		Mode:         "sandbox-message",
		Message:      message,
		Configured:   configured,
		Sandbox:      true,
		Actions:      []ExternalServiceAction{{Key: "sms_probe", Label: "短信测试"}},
		Requirements: smsServiceRequirements(notification),
		Detail: map[string]interface{}{
			"provider":  notification.SMSProvider,
			"sign_set":  strings.TrimSpace(notification.SMSSignName) != "",
			"access_ok": strings.TrimSpace(notification.SMSAccessKey) != "" && strings.TrimSpace(notification.SMSSecret) != "",
		},
	}
}

func buildErrorTrackingServiceStatus(config PublicSiteConfig) ExternalServiceStatus {
	external := config.OperationsSettings.ExternalServices
	configured := external.ErrorTrackingEnabled && strings.TrimSpace(external.ErrorTrackingDSN) != ""
	status := "ready"
	message := "错误追踪 DSN 可检查，不会上报真实异常。"
	if !external.ErrorTrackingEnabled {
		status = "warning"
		message = "错误追踪未开启。"
	} else if !configured {
		status = "warning"
		message = "错误追踪 DSN 未填写。"
	}
	return ExternalServiceStatus{
		Key:          "error_tracking",
		Name:         "错误追踪",
		Category:     "监控",
		Status:       status,
		Mode:         "dsn-check",
		Message:      message,
		Configured:   configured,
		Sandbox:      true,
		Actions:      []ExternalServiceAction{{Key: "dsn_check", Label: "错误追踪"}},
		Requirements: errorTrackingServiceRequirements(external),
		Detail: map[string]interface{}{
			"dsn_set": strings.TrimSpace(external.ErrorTrackingDSN) != "",
		},
	}
}

func buildAnalyticsServiceStatus(config PublicSiteConfig) ExternalServiceStatus {
	external := config.OperationsSettings.ExternalServices
	configured := external.AnalyticsEnabled && strings.TrimSpace(external.AnalyticsProvider) != "" && strings.TrimSpace(external.AnalyticsSiteID) != ""
	status := "ready"
	message := "统计分析配置可检查，不发送真实事件。"
	if !external.AnalyticsEnabled {
		status = "warning"
		message = "统计分析未开启。"
	} else if !configured {
		status = "warning"
		message = "统计供应商或站点 ID 未填写。"
	}
	return ExternalServiceStatus{
		Key:          "analytics",
		Name:         "统计分析",
		Category:     "监控",
		Status:       status,
		Mode:         "config-check",
		Message:      message,
		Configured:   configured,
		Sandbox:      true,
		Actions:      []ExternalServiceAction{{Key: "analytics_check", Label: "统计检查"}},
		Requirements: analyticsServiceRequirements(external),
		Detail: map[string]interface{}{
			"provider":  external.AnalyticsProvider,
			"site_set":  strings.TrimSpace(external.AnalyticsSiteID) != "",
			"token_set": strings.TrimSpace(external.AnalyticsToken) != "",
		},
	}
}

func buildPaymentTestResult(config PublicSiteConfig, req ExternalServiceTestRequest, record ExternalServiceTestRecord) ExternalServiceTestRecord {
	record.Mode = "sandbox-only"
	record.Metadata = map[string]interface{}{
		"enabled_providers":  enabledPaymentProviderCount(config),
		"sandbox_runtime":    PaymentSandboxRuntimeEnabled(config),
		"production_enabled": config.OperationsSettings.ExternalServices.PaymentServiceEnabled,
	}
	if !config.OperationsSettings.Payment.Enabled {
		record.Message = "支付未开启。"
		return record
	}
	if enabledPaymentProviderCount(config) == 0 {
		record.Message = "没有启用的支付渠道。"
		return record
	}
	if !PaymentSandboxRuntimeEnabled(config) {
		record.Status = "blocked"
		record.Message = "支付沙箱不可用，真实扣款路径已拦截。"
		return record
	}
	provider, ok := firstEnabledPaymentProvider(config, req.ProviderID)
	if !ok {
		record.Message = "未找到可用支付渠道。"
		return record
	}
	record.Status = "ready"
	record.Message = provider.Name + " 沙箱测试通过，未真实扣款。"
	record.Metadata["provider_id"] = provider.ID
	record.Metadata["provider_name"] = provider.Name
	record.Metadata["has_api_key"] = strings.TrimSpace(provider.APIKey) != ""
	record.Metadata["signature_algorithm"] = "HMAC-SHA256"
	return record
}

func buildSandboxPaymentCallbackEvidence(order RechargeOrderRecord, provider PaymentProviderConfig, payload SandboxPaymentCallbackRequest) (SandboxPaymentCallbackRequest, map[string]interface{}, bool, bool) {
	payload.OrderNo = strings.TrimSpace(payload.OrderNo)
	if payload.OrderNo == "" {
		payload.OrderNo = order.OrderNo
	}
	payload.ProviderID = strings.TrimSpace(payload.ProviderID)
	if payload.ProviderID == "" {
		payload.ProviderID = order.ProviderID
	}
	if payload.Amount <= 0 {
		payload.Amount = order.Amount
	}
	if payload.Timestamp <= 0 {
		payload.Timestamp = time.Now().Unix()
	}
	payload.Nonce = strings.TrimSpace(payload.Nonce)
	if payload.Nonce == "" {
		payload.Nonce = fmt.Sprintf("sandbox-%d-%d", order.ID, payload.Timestamp)
	}

	expected := signSandboxPaymentCallback(payload, provider)
	payload.Signature = strings.TrimSpace(payload.Signature)
	autoSigned := false
	if payload.Signature == "" {
		payload.Signature = expected
		autoSigned = true
	}
	verified := hmac.Equal([]byte(strings.ToLower(payload.Signature)), []byte(expected))
	_, secretSource := sandboxPaymentSigningSecret(provider)
	metadata := map[string]interface{}{
		"order_no":                  payload.OrderNo,
		"provider_id":               payload.ProviderID,
		"amount":                    payload.Amount,
		"timestamp":                 payload.Timestamp,
		"nonce":                     payload.Nonce,
		"signature_algorithm":       "HMAC-SHA256",
		"signature_verified":        verified,
		"signature_auto_generated":  autoSigned,
		"signature_masked":          maskSandboxPaymentSignature(payload.Signature),
		"expected_signature_masked": maskSandboxPaymentSignature(expected),
		"signing_secret_source":     secretSource,
		"callback_mode":             "sandbox",
	}
	return payload, metadata, verified, autoSigned
}

func buildInternalSandboxPaymentCallbackMetadata(order RechargeOrderRecord, provider PaymentProviderConfig) map[string]interface{} {
	_, metadata, _, _ := buildSandboxPaymentCallbackEvidence(order, provider, SandboxPaymentCallbackRequest{})
	metadata["internal_sandbox_action"] = true
	return metadata
}

func signSandboxPaymentCallback(payload SandboxPaymentCallbackRequest, provider PaymentProviderConfig) string {
	secret, _ := sandboxPaymentSigningSecret(provider)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(sandboxPaymentSignatureBase(payload)))
	return hex.EncodeToString(mac.Sum(nil))
}

func sandboxPaymentSignatureBase(payload SandboxPaymentCallbackRequest) string {
	return strings.Join([]string{
		strings.TrimSpace(payload.OrderNo),
		strings.TrimSpace(payload.ProviderID),
		fmt.Sprintf("%.2f", payload.Amount),
		fmt.Sprintf("%d", payload.Timestamp),
		strings.TrimSpace(payload.Nonce),
	}, "|")
}

func sandboxPaymentSigningSecret(provider PaymentProviderConfig) (string, string) {
	if secret := strings.TrimSpace(provider.APIKey); secret != "" {
		return secret, "provider_api_key"
	}
	if secret := strings.TrimSpace(envOr("PAYMENT_SANDBOX_CALLBACK_SECRET", "")); secret != "" {
		return secret, "env_sandbox_secret"
	}
	return "image-site-local-sandbox-payment-secret", "local_fallback"
}

func maskSandboxPaymentSignature(signature string) string {
	signature = strings.TrimSpace(signature)
	if signature == "" {
		return ""
	}
	if len(signature) <= 12 {
		return signature[:4] + "****"
	}
	return signature[:8] + "****" + signature[len(signature)-4:]
}

func buildModelTestResult(config PublicSiteConfig, req ExternalServiceTestRequest, record ExternalServiceTestRecord) ExternalServiceTestRecord {
	record.Mode = "no-production-call"
	backend, ok := pickModelBackendForProbe(config, req.BackendID)
	if !ok {
		record.Message = "未找到可用生图模型节点。"
		record.Metadata = map[string]interface{}{"enabled_backends": enabledModelBackendCount(config)}
		return record
	}
	productionOn := config.OperationsSettings.ExternalServices.ModelServiceEnabled || EnvBool("MODEL_SERVICE_ENABLED", false)
	record.Status = "ready"
	record.Message = backend.Name + " 路由探测通过，未调用真实模型。"
	if productionOn {
		record.Status = "warning"
		record.Message = backend.Name + " 路由可用，但生产模型开关已开启。"
	}
	record.Metadata = map[string]interface{}{
		"backend_id":        backend.ID,
		"backend_name":      backend.Name,
		"backend_type":      backend.BackendType,
		"model":             backend.ModelCode,
		"supports_text":     backend.SupportsText,
		"supports_image":    backend.SupportsImage,
		"has_api_key":       strings.TrimSpace(backend.APIKey) != "",
		"production_switch": productionOn,
	}
	return record
}

func buildStorageTestResult(config PublicSiteConfig, record ExternalServiceTestRecord) ExternalServiceTestRecord {
	storage := config.OperationsSettings.Storage
	record.Mode = "permission-check"
	record.Metadata = map[string]interface{}{
		"driver":         storage.Driver,
		"object_enabled": storage.ObjectStorageEnabled,
		"endpoint_set":   strings.TrimSpace(storage.Endpoint) != "",
		"bucket_set":     strings.TrimSpace(storage.Bucket) != "",
		"cdn_set":        strings.TrimSpace(storage.CDNDomain) != "",
		"access_key_set": strings.TrimSpace(storage.AccessKey) != "",
		"secret_key_set": strings.TrimSpace(storage.SecretKey) != "",
		"allowed_types":  storage.AllowedTypes,
		"max_upload_mb":  storage.MaxUploadMB,
	}
	if !storage.ObjectStorageEnabled {
		if metadata, err := runLocalStorageSandbox(storage); err != nil {
			record.Message = "本地存储写入失败：" + sanitizeExternalError(err)
			record.Metadata["write_test"] = false
		} else {
			record.Status = "ready"
			record.Message = "本地存储测试文件写入并删除成功。"
			record.Metadata["write_test"] = true
			record.Metadata["object_enabled"] = false
			for key, value := range metadata {
				record.Metadata[key] = value
			}
		}
		record.Mode = "local-storage"
		return record
	}
	if strings.TrimSpace(storage.Endpoint) == "" || strings.TrimSpace(storage.Bucket) == "" {
		record.Message = "对象存储 Endpoint 或 Bucket 缺失。"
		return record
	}
	if strings.TrimSpace(storage.AccessKey) == "" || strings.TrimSpace(storage.SecretKey) == "" {
		record.Message = "对象存储 AccessKey 或 SecretKey 缺失。"
		return record
	}
	metadata, err := runObjectStorageSandbox(storage)
	if err != nil {
		record.Message = "对象存储沙箱写入失败：" + sanitizeExternalError(err)
		record.Metadata["write_test"] = false
		return record
	}
	record.Status = "ready"
	record.Message = "对象存储沙箱测试文件写入并删除成功。"
	record.Metadata["write_test"] = true
	record.Metadata["object_enabled"] = true
	for key, value := range metadata {
		record.Metadata[key] = value
	}
	return record
}

func runLocalStorageSandbox(storage StorageSettingsConfig) (map[string]interface{}, error) {
	dir := strings.TrimSpace(storage.LocalGeneratedDir)
	if dir == "" {
		dir = localUploadDirPath()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	name := "storage-sandbox-" + time.Now().Format("20060102150405") + ".txt"
	fullPath := filepath.Join(dir, name)
	content := []byte("image-site storage sandbox check\n")
	if err := os.WriteFile(fullPath, content, 0o600); err != nil {
		return nil, err
	}
	if err := os.Remove(fullPath); err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"provider":  "local",
		"test_file": name,
		"bytes":     len(content),
	}, nil
}

func runObjectStorageSandbox(storage StorageSettingsConfig) (map[string]interface{}, error) {
	provider := strings.ToLower(strings.TrimSpace(storage.ObjectStorageProvider))
	if provider == "" {
		provider = strings.ToLower(strings.TrimSpace(storage.Driver))
	}
	key := "image-site-sandbox/storage-check-" + time.Now().Format("20060102150405") + ".txt"
	body := []byte("image-site object storage sandbox check\n")

	switch provider {
	case "minio", "s3", "aws-s3", "aws":
		return runS3CompatibleStorageSandbox(storage, key, body)
	case "oss", "aliyun", "aliyun-oss":
		return runAliyunOSSStorageSandbox(storage, key, body)
	default:
		return nil, fmt.Errorf("暂不支持该对象存储沙箱：%s", provider)
	}
}

func runS3CompatibleStorageSandbox(storage StorageSettingsConfig, key string, body []byte) (map[string]interface{}, error) {
	endpoint := strings.TrimRight(storage.Endpoint, "/")
	region := envOr("OBJECT_STORAGE_REGION", "us-east-1")
	target := endpoint + "/" + url.PathEscape(storage.Bucket) + "/" + escapeObjectKey(key)
	if err := doS3SignedRequest(http.MethodPut, target, region, storage.AccessKey, storage.SecretKey, body, "text/plain"); err != nil {
		return nil, err
	}
	if err := doS3SignedRequest(http.MethodDelete, target, region, storage.AccessKey, storage.SecretKey, nil, ""); err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"provider":   firstNonEmptyExternal(storage.ObjectStorageProvider, "s3"),
		"bucket":     storage.Bucket,
		"test_key":   key,
		"region":     region,
		"bytes":      len(body),
		"deleted":    true,
		"path_style": true,
	}, nil
}

func doS3SignedRequest(method string, target string, region string, accessKey string, secretKey string, body []byte, contentType string) error {
	parsed, err := url.Parse(target)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	amzDate := now.Format("20060102T150405Z")
	shortDate := now.Format("20060102")
	payloadHash := sha256Hex(body)

	req, err := http.NewRequest(method, target, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Host", parsed.Host)
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	canonicalHeaders := "host:" + parsed.Host + "\n" + "x-amz-content-sha256:" + payloadHash + "\n" + "x-amz-date:" + amzDate + "\n"
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"
	canonicalRequest := strings.Join([]string{
		method,
		emptyToSlash(parsed.EscapedPath()),
		parsed.RawQuery,
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")
	scope := shortDate + "/" + region + "/s3/aws4_request"
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		scope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")
	signature := hex.EncodeToString(hmacSHA256(s3SigningKey(secretKey, shortDate, region), []byte(stringToSign)))
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+accessKey+"/"+scope+", SignedHeaders="+signedHeaders+", Signature="+signature)
	return doStorageHTTP(req)
}

func runAliyunOSSStorageSandbox(storage StorageSettingsConfig, key string, body []byte) (map[string]interface{}, error) {
	endpoint := strings.TrimRight(storage.Endpoint, "/")
	bucket := strings.TrimSpace(storage.Bucket)
	objectURL, err := aliyunOSSObjectURL(endpoint, bucket, key)
	if err != nil {
		return nil, err
	}
	if err := doAliyunOSSSignedRequest(http.MethodPut, objectURL, bucket, key, storage.AccessKey, storage.SecretKey, body, "text/plain"); err != nil {
		return nil, err
	}
	if err := doAliyunOSSSignedRequest(http.MethodDelete, objectURL, bucket, key, storage.AccessKey, storage.SecretKey, nil, ""); err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"provider": firstNonEmptyExternal(storage.ObjectStorageProvider, "oss"),
		"bucket":   bucket,
		"test_key": key,
		"bytes":    len(body),
		"deleted":  true,
	}, nil
}

func doAliyunOSSSignedRequest(method string, target string, bucket string, key string, accessKey string, secretKey string, body []byte, contentType string) error {
	date := time.Now().UTC().Format(http.TimeFormat)
	canonicalResource := "/" + bucket + "/" + key
	stringToSign := strings.Join([]string{method, "", contentType, date, canonicalResource}, "\n")
	mac := hmac.New(sha1.New, []byte(secretKey))
	_, _ = mac.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	req, err := http.NewRequest(method, target, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Date", date)
	req.Header.Set("Authorization", "OSS "+accessKey+":"+signature)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	return doStorageHTTP(req)
}

func doStorageHTTP(req *http.Request) error {
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	return fmt.Errorf("HTTP %d", resp.StatusCode)
}

func aliyunOSSObjectURL(endpoint string, bucket string, key string) (string, error) {
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	if parsed.Scheme == "" {
		parsed, err = url.Parse("https://" + endpoint)
		if err != nil {
			return "", err
		}
	}
	host := parsed.Host
	if !strings.HasPrefix(host, bucket+".") {
		host = bucket + "." + host
	}
	parsed.Host = host
	parsed.Path = "/" + escapeObjectKey(key)
	parsed.RawQuery = ""
	return parsed.String(), nil
}

func escapeObjectKey(key string) string {
	parts := strings.Split(key, "/")
	for index, part := range parts {
		parts[index] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

func sha256Hex(input []byte) string {
	sum := sha256.Sum256(input)
	return hex.EncodeToString(sum[:])
}

func hmacSHA256(key []byte, data []byte) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write(data)
	return mac.Sum(nil)
}

func s3SigningKey(secretKey string, date string, region string) []byte {
	kDate := hmacSHA256([]byte("AWS4"+secretKey), []byte(date))
	kRegion := hmacSHA256(kDate, []byte(region))
	kService := hmacSHA256(kRegion, []byte("s3"))
	return hmacSHA256(kService, []byte("aws4_request"))
}

func emptyToSlash(value string) string {
	if value == "" {
		return "/"
	}
	return value
}

func sanitizeExternalError(err error) string {
	message := strings.TrimSpace(err.Error())
	if message == "" {
		return "未知错误"
	}
	if len(message) > 120 {
		message = message[:120]
	}
	for _, token := range []string{"password=", "secret=", "access_key=", "secret_key=", "api_key="} {
		if strings.Contains(strings.ToLower(message), token) {
			return "连接失败，请检查配置"
		}
	}
	return message
}

func buildSMTPTestResult(config PublicSiteConfig, record ExternalServiceTestRecord) ExternalServiceTestRecord {
	notification := config.OperationsSettings.Notification
	record.Mode = "sandbox-send"
	record.Metadata = map[string]interface{}{
		"enabled":         notification.SMTPEnabled,
		"host_set":        strings.TrimSpace(notification.SMTPHost) != "",
		"port":            notification.SMTPPort,
		"user_set":        strings.TrimSpace(notification.SMTPUsername) != "",
		"sender_set":      strings.TrimSpace(notification.SMTPSender) != "",
		"sandbox_enabled": EnvBool("SMTP_SANDBOX_ENABLED", false),
	}
	if !notification.SMTPEnabled {
		record.Message = "SMTP 未开启。"
		return record
	}
	if strings.TrimSpace(notification.SMTPHost) == "" || notification.SMTPPort <= 0 || strings.TrimSpace(notification.SMTPSender) == "" {
		record.Message = "SMTP 主机、端口或发件人不完整。"
		return record
	}
	if !EnvBool("SMTP_SANDBOX_ENABLED", false) {
		record.Status = "ready"
		record.Mode = "dry-run"
		record.Message = "SMTP 字段检查通过，未真实发送邮件。"
		return record
	}
	metadata, err := sendSMTPSandboxMessage(notification)
	if err != nil {
		record.Message = "SMTP 沙箱投递失败：" + sanitizeExternalError(err)
		record.Metadata["send_test"] = false
		return record
	}
	record.Status = "ready"
	record.Message = "SMTP 沙箱邮件已投递。"
	record.Metadata["send_test"] = true
	for key, value := range metadata {
		record.Metadata[key] = value
	}
	return record
}

func sendSMTPSandboxMessage(notification NotificationSettingsConfig) (map[string]interface{}, error) {
	host := strings.TrimSpace(envOr("SMTP_SANDBOX_HOST", notification.SMTPHost))
	port := EnvInt("SMTP_SANDBOX_PORT", notification.SMTPPort)
	if host == "" || port <= 0 {
		host = strings.TrimSpace(notification.SMTPHost)
		port = notification.SMTPPort
	}
	from := strings.TrimSpace(notification.SMTPSender)
	if from == "" {
		from = "noreply@example.test"
	}
	to := strings.TrimSpace(envOr("SMTP_SANDBOX_TO", "uat@example.test"))
	subject := "Image Site SMTP Sandbox"
	body := "SMTP sandbox check: " + time.Now().Format(time.RFC3339)
	message := strings.Join([]string{
		"From: " + from,
		"To: " + to,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=utf-8",
		"",
		body,
	}, "\r\n")
	address := net.JoinHostPort(host, fmt.Sprintf("%d", port))
	if err := smtp.SendMail(address, nil, from, []string{to}, []byte(message)); err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"host":       host,
		"port":       port,
		"recipient":  to,
		"message_id": "smtp-sandbox-" + time.Now().Format("20060102150405"),
	}, nil
}

func buildSMSTestResult(config PublicSiteConfig, record ExternalServiceTestRecord) ExternalServiceTestRecord {
	notification := config.OperationsSettings.Notification
	record.Mode = "sandbox-message"
	record.Metadata = map[string]interface{}{
		"enabled":      notification.SMSEnabled,
		"provider":     notification.SMSProvider,
		"access_set":   strings.TrimSpace(notification.SMSAccessKey) != "",
		"secret_set":   strings.TrimSpace(notification.SMSSecret) != "",
		"sign_name_ok": strings.TrimSpace(notification.SMSSignName) != "",
	}
	if !notification.SMSEnabled {
		record.Message = "短信服务未开启。"
		return record
	}
	if strings.TrimSpace(notification.SMSProvider) == "" || strings.TrimSpace(notification.SMSSignName) == "" {
		record.Message = "短信供应商或签名不完整。"
		return record
	}
	record.Status = "ready"
	record.Message = "短信沙箱检查通过，未发送商业短信。"
	return record
}

func buildErrorTrackingTestResult(config PublicSiteConfig, record ExternalServiceTestRecord) ExternalServiceTestRecord {
	external := config.OperationsSettings.ExternalServices
	record.Mode = "dsn-check"
	record.Metadata = map[string]interface{}{
		"enabled": external.ErrorTrackingEnabled,
		"dsn_set": strings.TrimSpace(external.ErrorTrackingDSN) != "",
	}
	if !external.ErrorTrackingEnabled {
		record.Message = "错误追踪未开启。"
		return record
	}
	if strings.TrimSpace(external.ErrorTrackingDSN) == "" {
		record.Message = "错误追踪 DSN 未填写。"
		return record
	}
	record.Status = "ready"
	record.Message = "错误追踪 DSN 检查通过，未上报真实异常。"
	return record
}

func buildAnalyticsTestResult(config PublicSiteConfig, record ExternalServiceTestRecord) ExternalServiceTestRecord {
	external := config.OperationsSettings.ExternalServices
	record.Mode = "config-check"
	record.Metadata = map[string]interface{}{
		"enabled":   external.AnalyticsEnabled,
		"provider":  external.AnalyticsProvider,
		"site_set":  strings.TrimSpace(external.AnalyticsSiteID) != "",
		"token_set": strings.TrimSpace(external.AnalyticsToken) != "",
	}
	if !external.AnalyticsEnabled {
		record.Message = "统计分析未开启。"
		return record
	}
	if strings.TrimSpace(external.AnalyticsProvider) == "" || strings.TrimSpace(external.AnalyticsSiteID) == "" {
		record.Message = "统计供应商或站点 ID 未填写。"
		return record
	}
	record.Status = "ready"
	record.Message = "统计分析配置检查通过，未发送真实事件。"
	return record
}

func firstEnabledPaymentProvider(config PublicSiteConfig, preferred string) (PaymentProviderConfig, bool) {
	preferred = strings.TrimSpace(preferred)
	if preferred != "" {
		for _, provider := range config.OperationsSettings.Payment.Providers {
			if provider.Enabled && provider.ID == preferred {
				return provider, true
			}
		}
	}
	for _, provider := range config.OperationsSettings.Payment.Providers {
		if provider.Enabled {
			return provider, true
		}
	}
	return PaymentProviderConfig{}, false
}

func pickModelBackendForProbe(config PublicSiteConfig, preferred string) (ModelBackendConfig, bool) {
	preferred = strings.TrimSpace(preferred)
	if preferred != "" {
		for _, backend := range config.ModelRouting.Backends {
			if backend.Enabled && backend.ID == preferred {
				return backend, true
			}
		}
	}
	backend, err := PickBackend(config.ModelRouting, "image_generate")
	if err == nil {
		return backend, true
	}
	for _, backend := range config.ModelRouting.Backends {
		if backend.Enabled {
			return backend, true
		}
	}
	return ModelBackendConfig{}, false
}

func normalizeExternalServiceKey(service string) string {
	key := strings.TrimSpace(strings.ToLower(service))
	key = strings.ReplaceAll(key, "-", "_")
	switch key {
	case "pay", "payments":
		return "payment"
	case "models", "model_service":
		return "model"
	case "object_storage", "oss":
		return "storage"
	case "mail", "email":
		return "smtp"
	case "message":
		return "sms"
	case "sentry", "error":
		return "error_tracking"
	case "stats":
		return "analytics"
	default:
		return key
	}
}

func externalServiceDisplayName(service string) string {
	switch service {
	case "payment":
		return "支付服务"
	case "model":
		return "模型服务"
	case "storage":
		return "对象存储"
	case "smtp":
		return "邮件 SMTP"
	case "sms":
		return "短信服务"
	case "error_tracking":
		return "错误追踪"
	case "analytics":
		return "统计分析"
	default:
		return "外部服务"
	}
}

func fallbackActor(actor string) string {
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return "管理员"
	}
	return actor
}

func firstNonEmptyExternal(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
