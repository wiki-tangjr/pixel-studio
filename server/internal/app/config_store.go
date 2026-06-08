package app

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type ConfigStore struct {
	mu sync.RWMutex
	db *sql.DB
}

func NewConfigStore() *ConfigStore {
	return &ConfigStore{}
}

func NewConfigStoreWithDB(db *sql.DB) *ConfigStore {
	return &ConfigStore{db: db}
}

func (s *ConfigStore) Prepare() error {
	if s.db == nil {
		return nil
	}
	return s.preparePostgresConfigLifecycle()
}

func (s *ConfigStore) LoadPublicSiteConfig() (PublicSiteConfig, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	config := defaultPublicSiteConfigFromEnv()
	if s.db != nil {
		return s.loadPostgresActiveConfig(config)
	}

	configFile := localConfigFilePath()
	bytes, err := os.ReadFile(configFile)
	if err != nil {
		if os.IsNotExist(err) {
			return config, nil
		}
		return config, err
	}

	if err := json.Unmarshal(bytes, &config); err != nil {
		return defaultPublicSiteConfigFromEnv(), err
	}

	return decryptPublicSiteConfigSecrets(mergePublicSiteConfigDefaults(config)), nil
}

func mergePublicSiteConfigDefaults(config PublicSiteConfig) PublicSiteConfig {
	defaults := defaultPublicSiteConfigFromEnv()

	if config.AppName == "" {
		config.AppName = defaults.AppName
	}
	if config.Tagline == "" {
		config.Tagline = defaults.Tagline
	}
	if config.HeroImageURL == "" {
		config.HeroImageURL = defaults.HeroImageURL
	}
	if config.HomeHeadline == "" {
		config.HomeHeadline = defaults.HomeHeadline
	}
	if config.HomeSubheadline == "" {
		config.HomeSubheadline = defaults.HomeSubheadline
	}
	if config.CustomerServiceEmail == "" {
		config.CustomerServiceEmail = defaults.CustomerServiceEmail
	}
	if config.FooterText == "" {
		config.FooterText = defaults.FooterText
	}
	if config.SEOTitle == "" {
		config.SEOTitle = defaults.SEOTitle
	}
	if config.SEODescription == "" {
		config.SEODescription = defaults.SEODescription
	}
	if config.SEOKeywords == "" {
		config.SEOKeywords = defaults.SEOKeywords
	}
	if config.DefaultLocale == "" {
		config.DefaultLocale = defaults.DefaultLocale
	}
	if len(config.Languages) == 0 {
		config.Languages = defaults.Languages
	}
	if len(config.ModelRouting.Backends) == 0 {
		config.ModelRouting = defaults.ModelRouting
	}
	if config.ModelRouting.Strategy == "" {
		config.ModelRouting.Strategy = defaults.ModelRouting.Strategy
	}
	if config.OperationsSettings.Auth == (AuthSettingsConfig{}) {
		config.OperationsSettings = defaults.OperationsSettings
	} else {
		config.OperationsSettings = mergeOperationsSettingsDefaults(config.OperationsSettings, defaults.OperationsSettings)
	}

	return config
}

func mergeOperationsSettingsDefaults(settings OperationsSettingsConfig, defaults OperationsSettingsConfig) OperationsSettingsConfig {
	if settings.Auth.PasswordMinLength == 0 {
		settings.Auth.RegistrationEnabled = defaults.Auth.RegistrationEnabled
		settings.Auth.PasswordMinLength = defaults.Auth.PasswordMinLength
	}
	if settings.Generation.DefaultModel == "" {
		settings.Generation = defaults.Generation
	} else {
		if settings.Generation.DefaultProvider == "" {
			settings.Generation.DefaultProvider = defaults.Generation.DefaultProvider
		}
		if settings.Generation.MaxConcurrentTasks == 0 {
			settings.Generation.MaxConcurrentTasks = defaults.Generation.MaxConcurrentTasks
		}
		if settings.Generation.MaxGenerateCount == 0 {
			settings.Generation.MaxGenerateCount = defaults.Generation.MaxGenerateCount
		}
		if len(settings.Generation.AllowedResolutions) == 0 {
			settings.Generation.AllowedResolutions = defaults.Generation.AllowedResolutions
		}
		if settings.Generation.DefaultResolution == "" {
			settings.Generation.DefaultResolution = defaults.Generation.DefaultResolution
		}
		if settings.Generation.QueueStrategy == "" {
			settings.Generation.QueueStrategy = defaults.Generation.QueueStrategy
		}
	}
	if settings.Payment.Providers == nil {
		settings.Payment.Providers = defaults.Payment.Providers
	}
	if settings.Payment.OrderTimeoutMinutes == 0 {
		settings.Payment.OrderTimeoutMinutes = defaults.Payment.OrderTimeoutMinutes
	}
	if settings.Billing.Currency == "" {
		settings.Billing.Currency = defaults.Billing.Currency
	}
	if settings.Billing.CreditUnitName == "" {
		settings.Billing.CreditUnitName = defaults.Billing.CreditUnitName
	}
	if settings.Billing.CreditRatio == 0 {
		settings.Billing.CreditRatio = defaults.Billing.CreditRatio
	}
	if settings.Billing.MinRechargeAmount == 0 {
		settings.Billing.MinRechargeAmount = defaults.Billing.MinRechargeAmount
	}
	if settings.Billing.FreeTrialCredits == 0 {
		settings.Billing.FreeTrialCredits = defaults.Billing.FreeTrialCredits
	}
	if len(settings.Billing.RechargePlans) == 0 {
		settings.Billing.RechargePlans = defaults.Billing.RechargePlans
	}
	if len(settings.Billing.PricingRules) == 0 {
		settings.Billing.PricingRules = defaults.Billing.PricingRules
	}
	// 会员档位：仅在缺失时回填默认，绝不凭空造档；保证结构存在即可。
	if len(settings.Membership.Tiers) == 0 {
		settings.Membership.Tiers = defaults.Membership.Tiers
	}
	// 水印：法定 AI 标识水印默认必须开，partial PUT 不得静默关闭（合规）。
	settings.Watermark.Enabled = true
	if settings.Watermark.AILabel == "" {
		settings.Watermark.AILabel = defaults.Watermark.AILabel
	}
	if settings.Watermark.BrandText == "" {
		settings.Watermark.BrandText = defaults.Watermark.BrandText
	}
	if settings.Watermark.Position == "" {
		settings.Watermark.Position = defaults.Watermark.Position
	}
	if settings.Watermark.Opacity == 0 {
		settings.Watermark.Opacity = defaults.Watermark.Opacity
	}
	if settings.Watermark.FontSize == 0 {
		settings.Watermark.FontSize = defaults.Watermark.FontSize
	}
	// 审核：Provider 留空表示仅敏感词兜底；Action 缺省回填默认。
	if settings.Moderation.Action == "" {
		settings.Moderation.Action = defaults.Moderation.Action
	}
	// 实名：强制时机缺省回填；不强制改 Enabled（仅在开启时有意义）。
	if settings.RealName.EnforceAt == "" {
		settings.RealName.EnforceAt = defaults.RealName.EnforceAt
	}
	if settings.Agent.SettlementCycle == "" {
		settings.Agent.ApplicationEnabled = defaults.Agent.ApplicationEnabled
		settings.Agent.SettlementCycle = defaults.Agent.SettlementCycle
	}
	if settings.Agent.InviteCodePrefix == "" {
		settings.Agent.InviteCodePrefix = defaults.Agent.InviteCodePrefix
	}
	if settings.Agent.CustomerScope == "" {
		settings.Agent.CustomerScope = defaults.Agent.CustomerScope
	}
	if settings.Storage.Driver == "" {
		settings.Storage = defaults.Storage
	} else {
		if settings.Storage.LocalUploadDir == "" {
			settings.Storage.LocalUploadDir = defaults.Storage.LocalUploadDir
		}
		if settings.Storage.LocalGeneratedDir == "" {
			settings.Storage.LocalGeneratedDir = defaults.Storage.LocalGeneratedDir
		}
		if settings.Storage.ObjectStorageProvider == "" {
			settings.Storage.ObjectStorageProvider = defaults.Storage.ObjectStorageProvider
		}
		if settings.Storage.Endpoint == "" {
			settings.Storage.Endpoint = defaults.Storage.Endpoint
		}
		if settings.Storage.Bucket == "" {
			settings.Storage.Bucket = defaults.Storage.Bucket
		}
		if settings.Storage.AccessKey == "" {
			settings.Storage.AccessKey = defaults.Storage.AccessKey
		}
		if settings.Storage.SecretKey == "" {
			settings.Storage.SecretKey = defaults.Storage.SecretKey
		}
		if settings.Storage.CDNDomain == "" {
			settings.Storage.CDNDomain = defaults.Storage.CDNDomain
		}
		if settings.Storage.MaxUploadMB == 0 {
			settings.Storage.MaxUploadMB = defaults.Storage.MaxUploadMB
		}
		if len(settings.Storage.AllowedTypes) == 0 {
			settings.Storage.AllowedTypes = defaults.Storage.AllowedTypes
		}
	}
	if settings.Security.RateLimitPerMinute == 0 {
		settings.Security.RateLimitPerMinute = defaults.Security.RateLimitPerMinute
	}
	if settings.Security.AbnormalLoginMaxAttempts == 0 {
		settings.Security.AdminAuditEnabled = defaults.Security.AdminAuditEnabled
		settings.Security.AbnormalLoginLockEnabled = defaults.Security.AbnormalLoginLockEnabled
		settings.Security.AbnormalLoginMaxAttempts = defaults.Security.AbnormalLoginMaxAttempts
	}
	if settings.Security.CORSAllowedOrigins == nil {
		settings.Security.CORSAllowedOrigins = defaults.Security.CORSAllowedOrigins
	}
	if settings.Security.SensitiveWords == nil {
		settings.Security.SensitiveWords = defaults.Security.SensitiveWords
	}
	if settings.Security.IPBlocklist == nil {
		settings.Security.IPBlocklist = defaults.Security.IPBlocklist
	}
	if settings.Security.IPAllowlist == nil {
		settings.Security.IPAllowlist = defaults.Security.IPAllowlist
	}
	if settings.Notification.SMSProvider == "" {
		settings.Notification.SMSProvider = defaults.Notification.SMSProvider
	}
	if settings.Notification.SMTPHost == "" {
		settings.Notification.SMTPHost = defaults.Notification.SMTPHost
	}
	if settings.Notification.SMTPPort == 0 {
		settings.Notification.SMTPPort = defaults.Notification.SMTPPort
	}
	if settings.Notification.SMTPSender == "" {
		settings.Notification.SMTPSender = defaults.Notification.SMTPSender
	}
	if settings.Notification.SMSSignName == "" {
		settings.Notification.SMSSignName = defaults.Notification.SMSSignName
	}
	if settings.Compliance.AuditLogRetentionDays == 0 {
		settings.Compliance.AuditLogRetentionDays = defaults.Compliance.AuditLogRetentionDays
	}
	if settings.Sub2API.APIKey == "" {
		settings.Sub2API.APIKey = defaults.Sub2API.APIKey
	}
	if settings.Sub2API.TextBaseURL == "" {
		settings.Sub2API.TextBaseURL = defaults.Sub2API.TextBaseURL
	}
	if settings.Sub2API.ImageBaseURL == "" {
		settings.Sub2API.ImageBaseURL = defaults.Sub2API.ImageBaseURL
	}
	if settings.Sub2API.VideoBaseURL == "" {
		settings.Sub2API.VideoBaseURL = defaults.Sub2API.VideoBaseURL
	}
	if settings.Sub2API.BalanceSyncMode == "" {
		settings.Sub2API.BalanceSyncMode = defaults.Sub2API.BalanceSyncMode
	}
	if settings.VideoModels.Backends == nil {
		settings.VideoModels.Backends = defaults.VideoModels.Backends
	}
	if settings.ExternalServices.AnalyticsProvider == "" {
		settings.ExternalServices.AnalyticsProvider = defaults.ExternalServices.AnalyticsProvider
	}
	return settings
}

func (s *ConfigStore) SavePublicSiteConfig(config PublicSiteConfig) error {
	_, err := s.PublishConfig(config, ConfigWriteOptions{
		Actor:   "system",
		Module:  "配置中心",
		Action:  "兼容保存配置",
		Summary: "兼容接口直接发布",
	})
	return err
}

func (s *ConfigStore) writeActivePublicSiteConfig(config PublicSiteConfig, version int, actor string, summary string, ip string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	config = encryptPublicSiteConfigSecrets(mergePublicSiteConfigDefaults(config))
	if s.db != nil {
		return s.writePostgresActiveConfig(config, version, actor, summary, ip)
	}

	configFile := localConfigFilePath()
	if err := os.MkdirAll(filepath.Dir(configFile), 0o755); err != nil {
		return err
	}

	bytes, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configFile, bytes, 0o600)
}

func (s *ConfigStore) SaveAIStrategyConfig(strategy AIStrategyConfig) (PublicSiteConfig, error) {
	config, err := s.LoadPublicSiteConfig()
	if err != nil {
		return config, err
	}

	config.FeatureAiLabel = strategy.Enabled
	config.AiLabelStrategy = strategy

	if err := s.SavePublicSiteConfig(config); err != nil {
		return config, err
	}

	return config, nil
}

func (s *ConfigStore) SaveModelRoutingConfig(routing ModelRoutingConfig) (PublicSiteConfig, error) {
	config, err := s.LoadPublicSiteConfig()
	if err != nil {
		return config, err
	}

	config.ModelRouting = preserveModelRoutingSecrets(routing, config.ModelRouting)

	if err := s.SavePublicSiteConfig(config); err != nil {
		return config, err
	}

	return config, nil
}

func (s *ConfigStore) SaveOperationsSettingsConfig(settings OperationsSettingsConfig) (PublicSiteConfig, error) {
	config, err := s.LoadPublicSiteConfig()
	if err != nil {
		return config, err
	}

	config.OperationsSettings = preserveOperationsSettingsSecrets(settings, config.OperationsSettings)

	if err := s.SavePublicSiteConfig(config); err != nil {
		return config, err
	}

	return config, nil
}
