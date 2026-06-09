package app

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

func AppEnv() string {
	return strings.ToLower(strings.TrimSpace(envOr("APP_ENV", "development")))
}

func IsProductionEnv() bool {
	env := AppEnv()
	return env == "production" || env == "prod"
}

func IsReleaseEnv() bool {
	switch AppEnv() {
	case "development", "dev", "local", "test":
		return false
	default:
		return true
	}
}

func EnvBool(key string, fallback bool) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "":
		return fallback
	case "1", "true", "yes", "y", "on":
		return true
	case "0", "false", "no", "n", "off":
		return false
	default:
		return fallback
	}
}

func EnvInt(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}

func EnvList(key string, fallback []string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}

	items := strings.Split(raw, ",")
	result := make([]string, 0, len(items))
	for _, item := range items {
		value := strings.TrimSpace(item)
		if value != "" {
			result = append(result, value)
		}
	}
	if len(result) == 0 {
		return fallback
	}
	return result
}

func LocalDevAuthEnabled() bool {
	// 默认仅在非 release（dev/local/test）放行；staging/preprod/production 默认关闭，必须显式开启。
	return EnvBool("AUTH_LOCAL_DEV_ENABLED", !IsReleaseEnv())
}

func PaymentSandboxEnabled() bool {
	// 默认仅在非 release（dev/local/test）放行；杜绝 staging/preprod 误用 APP_ENV 中间态默认开启沙箱绕过真实验签。
	return EnvBool("PAYMENT_SANDBOX_ENABLED", !IsReleaseEnv())
}

func PaymentSandboxRuntimeEnabled(config PublicSiteConfig) bool {
	// 任何 release 环境一律禁用沙箱回调，强制走真实渠道验签（防白拿积分）。
	return PaymentSandboxEnabled() && config.OperationsSettings.Payment.SandboxEnabled && !IsReleaseEnv()
}

func E2ERateLimitBypassEnabled() bool {
	return !IsReleaseEnv() && EnvBool("APP_E2E_RATE_LIMIT_BYPASS", false)
}

func localConfigFilePath() string {
	return envOr("APP_CONFIG_FILE", "data/site_config.local.json")
}

func localRuntimeStateFilePath() string {
	return envOr("APP_RUNTIME_STATE_FILE", "data/runtime_state.local.json")
}

func localBackupDirPath() string {
	return envOr("APP_BACKUP_DIR", "data/backups")
}

func localUploadDirPath() string {
	return envOr("APP_UPLOAD_DIR", "../web/public/uploads")
}

func ValidateRuntimeConfig() error {
	// fail-closed：postgres 是明确的生产信号；若同时未显式声明 APP_ENV，release 加固会被静默旁路
	// (IsReleaseEnv=false → 强密钥/沙箱闸门不触发、签名密钥回退公开常量→可伪造 admin)。强制显式声明环境。
	if strings.TrimSpace(os.Getenv("APP_ENV")) == "" && CurrentStorageDriver() == "postgres" {
		return errors.New("APP_ENV must be explicitly set (e.g. production) when APP_STORAGE_DRIVER=postgres")
	}
	if IsReleaseEnv() && EnvBool("APP_E2E_RATE_LIMIT_BYPASS", false) {
		return errors.New("APP_E2E_RATE_LIMIT_BYPASS must be false in release environments")
	}
	if IsReleaseEnv() && CurrentStorageDriver() != "postgres" {
		return errors.New("APP_STORAGE_DRIVER must be postgres in release environments")
	}
	// 任何 release 环境（staging/preprod/production）都不得开启支付沙箱或本地模拟登录，
	// 否则可绕过真实支付验签白拿积分 / 绕过真实鉴权（覆盖 APP_ENV 中间态盲区）。
	if IsReleaseEnv() && PaymentSandboxEnabled() {
		return errors.New("PAYMENT_SANDBOX_ENABLED must be false in release environments")
	}
	if IsReleaseEnv() && LocalDevAuthEnabled() {
		return errors.New("AUTH_LOCAL_DEV_ENABLED must be false in release environments")
	}
	// 任何 release 环境（staging/preprod/uat/production）都必须配置强 JWT_SECRET 与加密密钥；
	// 否则签名密钥会静默回退到公开常量，攻击者可自签 admin token（覆盖 APP_ENV 中间态盲区）。
	if IsReleaseEnv() {
		jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
		if jwtSecret == "" || jwtSecret == "replace-with-long-random-secret" || jwtSecret == "change-me" || jwtSecret == "pixel-workshop-dev-signing-secret" || len(jwtSecret) < 16 {
			return errors.New("JWT_SECRET must be set to a strong secret (>=16 chars) in release environments")
		}
		encryptionKey := strings.TrimSpace(os.Getenv("APP_CONFIG_ENCRYPTION_KEY"))
		if len(encryptionKey) < 32 || encryptionKey == "replace-with-long-random-config-key" || encryptionKey == "change-me" {
			return errors.New("APP_CONFIG_ENCRYPTION_KEY must be set to a strong secret (>=32 chars) in release environments")
		}
	}
	if !IsProductionEnv() {
		return nil
	}

	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if jwtSecret == "" || jwtSecret == "replace-with-long-random-secret" || jwtSecret == "change-me" {
		return errors.New("JWT_SECRET must be set to a strong production secret")
	}
	if LocalDevAuthEnabled() {
		return errors.New("AUTH_LOCAL_DEV_ENABLED must be false in production")
	}
	if PaymentSandboxEnabled() {
		return errors.New("PAYMENT_SANDBOX_ENABLED must be false in production")
	}
	encryptionKey := strings.TrimSpace(os.Getenv("APP_CONFIG_ENCRYPTION_KEY"))
	if len(encryptionKey) < 32 || encryptionKey == "replace-with-long-random-config-key" || encryptionKey == "change-me" {
		return errors.New("APP_CONFIG_ENCRYPTION_KEY must be set to a strong production secret")
	}
	dbPassword := strings.TrimSpace(os.Getenv("DB_PASSWORD"))
	if dbPassword == "" || dbPassword == "image_site_dev" || dbPassword == "change-me" {
		return errors.New("DB_PASSWORD must be set to a non-default production value")
	}

	origins := EnvList("APP_CORS_ALLOWED_ORIGINS", nil)
	if len(origins) == 0 {
		// 同根域部署兜底：未显式配置 CORS 时,从站点访问地址(WEB_PUBLIC_BASE_URL,向导会写)推导,
		// 避免 CORS 空值导致重启即 Fatal 砖机(向导不采集 CORS 的场景)。
		if web := strings.TrimSpace(os.Getenv("WEB_PUBLIC_BASE_URL")); web != "" {
			origins = []string{web}
		}
	}
	if len(origins) == 0 {
		return errors.New("APP_CORS_ALLOWED_ORIGINS (or WEB_PUBLIC_BASE_URL) must be set in production")
	}
	for _, origin := range origins {
		if origin == "*" {
			return errors.New("APP_CORS_ALLOWED_ORIGINS cannot contain * in production")
		}
	}
	return nil
}
