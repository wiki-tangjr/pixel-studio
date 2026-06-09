package app

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"io"
	"os"
	"strings"
)

const encryptedSecretPrefix = "enc:v1:"

func configSecretAEAD() (cipher.AEAD, error) {
	secret := strings.TrimSpace(os.Getenv("APP_CONFIG_ENCRYPTION_KEY"))
	if secret == "" {
		secret = "local-development-config-secret"
	}
	sum := sha256.Sum256([]byte(secret))
	block, err := aes.NewCipher(sum[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func encryptSecretValue(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || strings.HasPrefix(value, encryptedSecretPrefix) || isMaskedSecretValue(value) {
		return value
	}
	aead, err := configSecretAEAD()
	if err != nil {
		return value
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return value
	}
	sealed := aead.Seal(nonce, nonce, []byte(value), nil)
	return encryptedSecretPrefix + base64.RawURLEncoding.EncodeToString(sealed)
}

func decryptSecretValue(value string) string {
	value = strings.TrimSpace(value)
	if !strings.HasPrefix(value, encryptedSecretPrefix) {
		return value
	}
	aead, err := configSecretAEAD()
	if err != nil {
		return ""
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(value, encryptedSecretPrefix))
	if err != nil || len(raw) < aead.NonceSize() {
		return ""
	}
	nonce := raw[:aead.NonceSize()]
	ciphertext := raw[aead.NonceSize():]
	plain, err := aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return ""
	}
	return string(plain)
}

func isMaskedSecretValue(value string) bool {
	return strings.Contains(value, "****")
}

func maskSecretValue(value string) string {
	value = decryptSecretValue(value)
	if strings.TrimSpace(value) == "" {
		return ""
	}
	if isMaskedSecretValue(value) {
		return value
	}
	return maskAPIKey(value)
}

func preserveSecretValue(next string, current string) string {
	next = strings.TrimSpace(next)
	current = decryptSecretValue(current)
	if next == "" {
		return ""
	}
	if isMaskedSecretValue(next) {
		return current
	}
	return decryptSecretValue(next)
}

func decryptPublicSiteConfigSecrets(config PublicSiteConfig) PublicSiteConfig {
	for index := range config.ModelRouting.Backends {
		config.ModelRouting.Backends[index].APIKey = decryptSecretValue(config.ModelRouting.Backends[index].APIKey)
	}
	config.OperationsSettings = decryptOperationsSettingsSecrets(config.OperationsSettings)
	return config
}

func decryptOperationsSettingsSecrets(settings OperationsSettingsConfig) OperationsSettingsConfig {
	for index := range settings.Payment.Providers {
		settings.Payment.Providers[index].APIKey = decryptSecretValue(settings.Payment.Providers[index].APIKey)
	}
	settings.Notification.SMTPPassword = decryptSecretValue(settings.Notification.SMTPPassword)
	settings.Notification.SMSAccessKey = decryptSecretValue(settings.Notification.SMSAccessKey)
	settings.Notification.SMSSecret = decryptSecretValue(settings.Notification.SMSSecret)
	settings.Sub2API.APIKey = decryptSecretValue(settings.Sub2API.APIKey)
	settings.Moderation.AccessKey = decryptSecretValue(settings.Moderation.AccessKey)
	settings.Moderation.SecretKey = decryptSecretValue(settings.Moderation.SecretKey)
	settings.RealName.AccessKey = decryptSecretValue(settings.RealName.AccessKey)
	settings.RealName.SecretKey = decryptSecretValue(settings.RealName.SecretKey)
	settings.Storage.AccessKey = decryptSecretValue(settings.Storage.AccessKey)
	settings.Storage.SecretKey = decryptSecretValue(settings.Storage.SecretKey)
	settings.ExternalServices.ErrorTrackingDSN = decryptSecretValue(settings.ExternalServices.ErrorTrackingDSN)
	settings.ExternalServices.AnalyticsToken = decryptSecretValue(settings.ExternalServices.AnalyticsToken)
	for index := range settings.VideoModels.Backends {
		settings.VideoModels.Backends[index].APIKey = decryptSecretValue(settings.VideoModels.Backends[index].APIKey)
	}
	return settings
}

func encryptPublicSiteConfigSecrets(config PublicSiteConfig) PublicSiteConfig {
	config = decryptPublicSiteConfigSecrets(config)
	for index := range config.ModelRouting.Backends {
		config.ModelRouting.Backends[index].APIKey = encryptSecretValue(config.ModelRouting.Backends[index].APIKey)
	}
	config.OperationsSettings = encryptOperationsSettingsSecrets(config.OperationsSettings)
	return config
}

func encryptOperationsSettingsSecrets(settings OperationsSettingsConfig) OperationsSettingsConfig {
	for index := range settings.Payment.Providers {
		settings.Payment.Providers[index].APIKey = encryptSecretValue(settings.Payment.Providers[index].APIKey)
	}
	settings.Notification.SMTPPassword = encryptSecretValue(settings.Notification.SMTPPassword)
	settings.Notification.SMSAccessKey = encryptSecretValue(settings.Notification.SMSAccessKey)
	settings.Notification.SMSSecret = encryptSecretValue(settings.Notification.SMSSecret)
	settings.Sub2API.APIKey = encryptSecretValue(settings.Sub2API.APIKey)
	settings.Moderation.AccessKey = encryptSecretValue(settings.Moderation.AccessKey)
	settings.Moderation.SecretKey = encryptSecretValue(settings.Moderation.SecretKey)
	settings.RealName.AccessKey = encryptSecretValue(settings.RealName.AccessKey)
	settings.RealName.SecretKey = encryptSecretValue(settings.RealName.SecretKey)
	settings.Storage.AccessKey = encryptSecretValue(settings.Storage.AccessKey)
	settings.Storage.SecretKey = encryptSecretValue(settings.Storage.SecretKey)
	settings.ExternalServices.ErrorTrackingDSN = encryptSecretValue(settings.ExternalServices.ErrorTrackingDSN)
	settings.ExternalServices.AnalyticsToken = encryptSecretValue(settings.ExternalServices.AnalyticsToken)
	for index := range settings.VideoModels.Backends {
		settings.VideoModels.Backends[index].APIKey = encryptSecretValue(settings.VideoModels.Backends[index].APIKey)
	}
	return settings
}

func adminPublicSiteConfigView(config PublicSiteConfig) PublicSiteConfig {
	config = decryptPublicSiteConfigSecrets(config)
	for index := range config.ModelRouting.Backends {
		config.ModelRouting.Backends[index].APIKey = maskSecretValue(config.ModelRouting.Backends[index].APIKey)
	}
	config.OperationsSettings = adminOperationsSettingsView(config.OperationsSettings)
	return config
}

func adminOperationsSettingsView(settings OperationsSettingsConfig) OperationsSettingsConfig {
	settings = decryptOperationsSettingsSecrets(settings)
	for index := range settings.Payment.Providers {
		settings.Payment.Providers[index].APIKey = maskSecretValue(settings.Payment.Providers[index].APIKey)
	}
	settings.Notification.SMTPPassword = maskSecretValue(settings.Notification.SMTPPassword)
	settings.Notification.SMSAccessKey = maskSecretValue(settings.Notification.SMSAccessKey)
	settings.Notification.SMSSecret = maskSecretValue(settings.Notification.SMSSecret)
	settings.Sub2API.APIKey = maskSecretValue(settings.Sub2API.APIKey)
	settings.Moderation.AccessKey = maskSecretValue(settings.Moderation.AccessKey)
	settings.Moderation.SecretKey = maskSecretValue(settings.Moderation.SecretKey)
	settings.RealName.AccessKey = maskSecretValue(settings.RealName.AccessKey)
	settings.RealName.SecretKey = maskSecretValue(settings.RealName.SecretKey)
	settings.Storage.AccessKey = maskSecretValue(settings.Storage.AccessKey)
	settings.Storage.SecretKey = maskSecretValue(settings.Storage.SecretKey)
	settings.ExternalServices.ErrorTrackingDSN = maskSecretValue(settings.ExternalServices.ErrorTrackingDSN)
	settings.ExternalServices.AnalyticsToken = maskSecretValue(settings.ExternalServices.AnalyticsToken)
	for index := range settings.VideoModels.Backends {
		settings.VideoModels.Backends[index].APIKey = maskSecretValue(settings.VideoModels.Backends[index].APIKey)
	}
	return settings
}

func publicSiteConfigView(config PublicSiteConfig) PublicSiteConfig {
	config = adminPublicSiteConfigView(config)
	// 白标：公开视图绝不暴露后端模型代号、上游网关地址、后端名/类型（防直连与定向攻击）。
	for index := range config.ModelRouting.Backends {
		config.ModelRouting.Backends[index].APIKey = ""
		config.ModelRouting.Backends[index].Name = ""
		config.ModelRouting.Backends[index].BaseURL = ""
		config.ModelRouting.Backends[index].ModelCode = ""
		config.ModelRouting.Backends[index].BackendType = ""
	}
	config.OperationsSettings.Sub2API.TextBaseURL = ""
	config.OperationsSettings.Sub2API.ImageBaseURL = ""
	config.OperationsSettings.Sub2API.VideoBaseURL = ""
	// 白标：默认模型/默认节点是后端模型代号(如 gpt-image-1)与节点 id，仅后台配置中心需要，公开配置不得暴露。
	config.OperationsSettings.Generation.DefaultModel = ""
	config.OperationsSettings.Generation.DefaultProvider = ""
	for index := range config.OperationsSettings.VideoModels.Backends {
		config.OperationsSettings.VideoModels.Backends[index].Name = ""
		config.OperationsSettings.VideoModels.Backends[index].BaseURL = ""
		config.OperationsSettings.VideoModels.Backends[index].ModelCode = ""
		config.OperationsSettings.VideoModels.Backends[index].BackendType = ""
		config.OperationsSettings.VideoModels.Backends[index].APIKey = "" // 图像循环已清,视频循环此前漏清(掩码态密钥仍泄漏)
	}
	for index := range config.OperationsSettings.Payment.Providers {
		config.OperationsSettings.Payment.Providers[index].AppID = ""
		config.OperationsSettings.Payment.Providers[index].MerchantID = ""
		config.OperationsSettings.Payment.Providers[index].APIKey = ""
		config.OperationsSettings.Payment.Providers[index].PublicKey = ""
	}
	config.OperationsSettings.Notification.SMTPUsername = ""
	config.OperationsSettings.Notification.SMTPPassword = ""
	config.OperationsSettings.Notification.SMSAccessKey = ""
	config.OperationsSettings.Notification.SMSSecret = ""
	config.OperationsSettings.Sub2API.APIKey = ""
	config.OperationsSettings.Moderation.AccessKey = ""
	config.OperationsSettings.Moderation.SecretKey = ""
	config.OperationsSettings.Moderation.Endpoint = ""
	config.OperationsSettings.RealName.AccessKey = ""
	config.OperationsSettings.RealName.SecretKey = ""
	config.OperationsSettings.RealName.Endpoint = ""
	config.OperationsSettings.Storage.AccessKey = ""
	config.OperationsSettings.Storage.SecretKey = ""
	// 基础设施细节(端点/桶/CDN/本地目录/SMTP 主机/统计站点 id)前端不消费,匿名公开配置不应暴露(白标+减少侦察面)。
	config.OperationsSettings.Storage.Endpoint = ""
	config.OperationsSettings.Storage.Bucket = ""
	config.OperationsSettings.Storage.CDNDomain = ""
	config.OperationsSettings.Storage.LocalUploadDir = ""
	config.OperationsSettings.Storage.LocalGeneratedDir = ""
	config.OperationsSettings.Notification.SMTPHost = ""
	config.OperationsSettings.Notification.SMTPPort = 0
	config.OperationsSettings.Notification.SMTPSender = ""
	config.OperationsSettings.ExternalServices.AnalyticsSiteID = ""
	config.OperationsSettings.Security.SensitiveWords = []string{}
	config.OperationsSettings.Security.IPBlocklist = []string{}
	config.OperationsSettings.Security.IPAllowlist = []string{}
	config.OperationsSettings.ExternalServices.ErrorTrackingDSN = ""
	config.OperationsSettings.ExternalServices.AnalyticsToken = ""
	return config
}

func preservePublicSiteConfigSecrets(payload PublicSiteConfig, current PublicSiteConfig) PublicSiteConfig {
	payload = decryptPublicSiteConfigSecrets(payload)
	current = decryptPublicSiteConfigSecrets(current)
	currentBackends := modelBackendSecretMap(current.ModelRouting.Backends)
	for index := range payload.ModelRouting.Backends {
		backend := payload.ModelRouting.Backends[index]
		payload.ModelRouting.Backends[index].APIKey = preserveSecretValue(backend.APIKey, currentBackends[backend.ID])
	}
	payload.OperationsSettings = preserveOperationsSettingsSecrets(payload.OperationsSettings, current.OperationsSettings)
	return payload
}

func preserveOperationsSettingsSecrets(payload OperationsSettingsConfig, current OperationsSettingsConfig) OperationsSettingsConfig {
	payload = decryptOperationsSettingsSecrets(payload)
	current = decryptOperationsSettingsSecrets(current)
	currentProviders := paymentProviderSecretMap(current.Payment.Providers)
	for index := range payload.Payment.Providers {
		provider := payload.Payment.Providers[index]
		payload.Payment.Providers[index].APIKey = preserveSecretValue(provider.APIKey, currentProviders[provider.ID])
	}
	payload.Notification.SMTPPassword = preserveSecretValue(payload.Notification.SMTPPassword, current.Notification.SMTPPassword)
	payload.Notification.SMSAccessKey = preserveSecretValue(payload.Notification.SMSAccessKey, current.Notification.SMSAccessKey)
	payload.Notification.SMSSecret = preserveSecretValue(payload.Notification.SMSSecret, current.Notification.SMSSecret)
	payload.Sub2API.APIKey = preserveSecretValue(payload.Sub2API.APIKey, current.Sub2API.APIKey)
	payload.Moderation.AccessKey = preserveSecretValue(payload.Moderation.AccessKey, current.Moderation.AccessKey)
	payload.Moderation.SecretKey = preserveSecretValue(payload.Moderation.SecretKey, current.Moderation.SecretKey)
	payload.RealName.AccessKey = preserveSecretValue(payload.RealName.AccessKey, current.RealName.AccessKey)
	payload.RealName.SecretKey = preserveSecretValue(payload.RealName.SecretKey, current.RealName.SecretKey)
	payload.Storage.AccessKey = preserveSecretValue(payload.Storage.AccessKey, current.Storage.AccessKey)
	payload.Storage.SecretKey = preserveSecretValue(payload.Storage.SecretKey, current.Storage.SecretKey)
	payload.ExternalServices.ErrorTrackingDSN = preserveSecretValue(payload.ExternalServices.ErrorTrackingDSN, current.ExternalServices.ErrorTrackingDSN)
	payload.ExternalServices.AnalyticsToken = preserveSecretValue(payload.ExternalServices.AnalyticsToken, current.ExternalServices.AnalyticsToken)

	currentVideoBackends := modelBackendSecretMap(current.VideoModels.Backends)
	for index := range payload.VideoModels.Backends {
		backend := payload.VideoModels.Backends[index]
		payload.VideoModels.Backends[index].APIKey = preserveSecretValue(backend.APIKey, currentVideoBackends[backend.ID])
	}
	return payload
}

func preserveModelRoutingSecrets(payload ModelRoutingConfig, current ModelRoutingConfig) ModelRoutingConfig {
	currentBackends := modelBackendSecretMap(current.Backends)
	for index := range payload.Backends {
		backend := payload.Backends[index]
		payload.Backends[index].APIKey = preserveSecretValue(backend.APIKey, currentBackends[backend.ID])
	}
	return payload
}

func modelBackendSecretMap(backends []ModelBackendConfig) map[string]string {
	result := map[string]string{}
	for _, backend := range backends {
		result[backend.ID] = backend.APIKey
	}
	return result
}

func paymentProviderSecretMap(providers []PaymentProviderConfig) map[string]string {
	result := map[string]string{}
	for _, provider := range providers {
		result[provider.ID] = provider.APIKey
	}
	return result
}
