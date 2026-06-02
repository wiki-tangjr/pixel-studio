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
	return EnvBool("AUTH_LOCAL_DEV_ENABLED", !IsProductionEnv())
}

func PaymentSandboxEnabled() bool {
	return EnvBool("PAYMENT_SANDBOX_ENABLED", !IsProductionEnv())
}

func PaymentSandboxRuntimeEnabled(config PublicSiteConfig) bool {
	return PaymentSandboxEnabled() && config.OperationsSettings.Payment.SandboxEnabled && !IsProductionEnv()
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
	if IsReleaseEnv() && EnvBool("APP_E2E_RATE_LIMIT_BYPASS", false) {
		return errors.New("APP_E2E_RATE_LIMIT_BYPASS must be false in release environments")
	}
	if IsReleaseEnv() && CurrentStorageDriver() != "postgres" {
		return errors.New("APP_STORAGE_DRIVER must be postgres in release environments")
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
		return errors.New("APP_CORS_ALLOWED_ORIGINS must be set in production")
	}
	for _, origin := range origins {
		if origin == "*" {
			return errors.New("APP_CORS_ALLOWED_ORIGINS cannot contain * in production")
		}
	}
	return nil
}
