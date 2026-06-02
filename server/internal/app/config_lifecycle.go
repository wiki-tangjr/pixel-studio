package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type ConfigLifecycleStatus struct {
	Version         int       `json:"version"`
	HasDraft        bool      `json:"has_draft"`
	DraftVersion    int       `json:"draft_version,omitempty"`
	UpdatedAt       time.Time `json:"updated_at"`
	PublishedAt     time.Time `json:"published_at,omitempty"`
	PublishedBy     string    `json:"published_by,omitempty"`
	LastDraftAt     time.Time `json:"last_draft_at,omitempty"`
	LastDraftBy     string    `json:"last_draft_by,omitempty"`
	LastSummary     string    `json:"last_summary,omitempty"`
	Storage         string    `json:"storage"`
	ProductionReady bool      `json:"production_ready"`
}

type ConfigVersionRecord struct {
	Version     int              `json:"version"`
	Config      PublicSiteConfig `json:"config,omitempty"`
	Summary     string           `json:"summary"`
	Actor       string           `json:"actor"`
	IP          string           `json:"ip"`
	CreatedAt   time.Time        `json:"created_at"`
	PublishedAt time.Time        `json:"published_at"`
}

type ConfigAuditRecord struct {
	ID        int64     `json:"id"`
	Actor     string    `json:"actor"`
	Action    string    `json:"action"`
	Module    string    `json:"module"`
	Summary   string    `json:"summary"`
	IP        string    `json:"ip"`
	Version   int       `json:"version,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type ConfigWriteOptions struct {
	Actor   string
	IP      string
	Module  string
	Action  string
	Summary string
}

type ConfigDraftEnvelope struct {
	Config    PublicSiteConfig `json:"config"`
	Version   int              `json:"version"`
	Actor     string           `json:"actor"`
	Summary   string           `json:"summary"`
	IP        string           `json:"ip"`
	UpdatedAt time.Time        `json:"updated_at"`
}

type localConfigLifecycleDocument struct {
	Active       PublicSiteConfig      `json:"active_config"`
	Draft        *ConfigDraftEnvelope  `json:"draft,omitempty"`
	Versions     []ConfigVersionRecord `json:"versions"`
	AuditLogs    []ConfigAuditRecord   `json:"audit_logs"`
	NextVersion  int                   `json:"next_version"`
	NextAuditID  int64                 `json:"next_audit_id"`
	UpdatedAt    time.Time             `json:"updated_at"`
	PublishedAt  time.Time             `json:"published_at"`
	PublishedBy  string                `json:"published_by"`
	LastSummary  string                `json:"last_summary"`
	MigratedFrom string                `json:"migrated_from,omitempty"`
}

func (s *ConfigStore) LoadConfigCenterState() (PublicSiteConfig, *ConfigDraftEnvelope, ConfigLifecycleStatus, error) {
	active, err := s.LoadPublicSiteConfig()
	if err != nil {
		return active, nil, ConfigLifecycleStatus{}, err
	}
	if s.db != nil {
		draft, status, err := s.loadPostgresConfigState(active)
		return active, draft, status, err
	}
	doc, err := s.loadLocalLifecycleDocument(active)
	if err != nil {
		return active, nil, ConfigLifecycleStatus{}, err
	}
	status := doc.lifecycleStatus()
	return decryptPublicSiteConfigSecrets(doc.Active), doc.publicDraft(), status, nil
}

func (s *ConfigStore) SaveDraftConfig(config PublicSiteConfig, options ConfigWriteOptions) (ConfigDraftEnvelope, ConfigLifecycleStatus, error) {
	config = mergePublicSiteConfigDefaults(config)
	options = normalizeConfigWriteOptions(options, "保存配置草稿")
	if s.db != nil {
		return s.savePostgresDraftConfig(config, options)
	}
	active, err := s.LoadPublicSiteConfig()
	if err != nil {
		return ConfigDraftEnvelope{}, ConfigLifecycleStatus{}, err
	}
	doc, err := s.loadLocalLifecycleDocument(active)
	if err != nil {
		return ConfigDraftEnvelope{}, ConfigLifecycleStatus{}, err
	}
	now := time.Now()
	draft := ConfigDraftEnvelope{
		Config:    encryptPublicSiteConfigSecrets(config),
		Version:   doc.NextVersion,
		Actor:     options.Actor,
		Summary:   safeConfigSummary(options.Summary),
		IP:        options.IP,
		UpdatedAt: now,
	}
	doc.Draft = &draft
	doc.UpdatedAt = now
	doc.appendAudit(options.Actor, options.Action, options.Module, draft.Summary, options.IP, draft.Version, now)
	if err := s.saveLocalLifecycleDocument(doc); err != nil {
		return ConfigDraftEnvelope{}, ConfigLifecycleStatus{}, err
	}
	draft.Config = adminPublicSiteConfigView(decryptPublicSiteConfigSecrets(draft.Config))
	return draft, doc.lifecycleStatus(), nil
}

func (s *ConfigStore) PublishConfig(config PublicSiteConfig, options ConfigWriteOptions) (ConfigVersionRecord, error) {
	config = mergePublicSiteConfigDefaults(config)
	options = normalizeConfigWriteOptions(options, "发布配置")
	if s.db != nil {
		return s.publishPostgresConfig(config, options)
	}

	active, err := s.LoadPublicSiteConfig()
	if err != nil {
		return ConfigVersionRecord{}, err
	}
	doc, err := s.loadLocalLifecycleDocument(active)
	if err != nil {
		return ConfigVersionRecord{}, err
	}
	now := time.Now()
	version := doc.NextVersion
	if version <= 0 {
		version = 1
	}
	record := ConfigVersionRecord{
		Version:     version,
		Config:      encryptPublicSiteConfigSecrets(config),
		Summary:     safeConfigSummary(options.Summary),
		Actor:       options.Actor,
		IP:          options.IP,
		CreatedAt:   now,
		PublishedAt: now,
	}
	doc.Active = record.Config
	doc.Draft = nil
	doc.Versions = append([]ConfigVersionRecord{record}, doc.Versions...)
	if len(doc.Versions) > 30 {
		doc.Versions = doc.Versions[:30]
	}
	doc.NextVersion = version + 1
	doc.UpdatedAt = now
	doc.PublishedAt = now
	doc.PublishedBy = options.Actor
	doc.LastSummary = record.Summary
	doc.appendAudit(options.Actor, options.Action, options.Module, record.Summary, options.IP, version, now)
	if err := s.writeActivePublicSiteConfig(config, version, options.Actor, record.Summary, options.IP); err != nil {
		return ConfigVersionRecord{}, err
	}
	if err := s.saveLocalLifecycleDocument(doc); err != nil {
		return ConfigVersionRecord{}, err
	}
	record.Config = adminPublicSiteConfigView(decryptPublicSiteConfigSecrets(record.Config))
	return record, nil
}

func (s *ConfigStore) PublishDraftConfig(options ConfigWriteOptions) (ConfigVersionRecord, error) {
	options = normalizeConfigWriteOptions(options, "发布配置草稿")
	active, draft, _, err := s.LoadConfigCenterState()
	if err != nil {
		return ConfigVersionRecord{}, err
	}
	if draft == nil {
		return s.PublishConfig(active, options)
	}
	if options.Summary == "" {
		options.Summary = draft.Summary
	}
	return s.PublishConfig(draft.Config, options)
}

func (s *ConfigStore) RollbackConfig(version int, options ConfigWriteOptions) (ConfigVersionRecord, error) {
	options = normalizeConfigWriteOptions(options, "回滚配置")
	item, err := s.loadConfigVersion(version)
	if err != nil {
		return ConfigVersionRecord{}, err
	}
	options.Summary = "回滚到版本 " + strconv.Itoa(version)
	options.Action = "回滚配置"
	return s.PublishConfig(item.Config, options)
}

func (s *ConfigStore) ListConfigVersions(includeConfig bool) ([]ConfigVersionRecord, error) {
	if s.db != nil {
		return s.listPostgresConfigVersions(includeConfig)
	}
	active, err := s.LoadPublicSiteConfig()
	if err != nil {
		return nil, err
	}
	doc, err := s.loadLocalLifecycleDocument(active)
	if err != nil {
		return nil, err
	}
	records := make([]ConfigVersionRecord, 0, len(doc.Versions))
	for _, item := range doc.Versions {
		item.Config = adminPublicSiteConfigView(decryptPublicSiteConfigSecrets(item.Config))
		if !includeConfig {
			item.Config = PublicSiteConfig{}
		}
		records = append(records, item)
	}
	return records, nil
}

func (s *ConfigStore) loadConfigVersion(version int) (ConfigVersionRecord, error) {
	if s.db != nil {
		return s.loadPostgresConfigVersion(version)
	}
	active, err := s.LoadPublicSiteConfig()
	if err != nil {
		return ConfigVersionRecord{}, err
	}
	doc, err := s.loadLocalLifecycleDocument(active)
	if err != nil {
		return ConfigVersionRecord{}, err
	}
	for _, item := range doc.Versions {
		if item.Version == version {
			item.Config = decryptPublicSiteConfigSecrets(item.Config)
			return item, nil
		}
	}
	return ConfigVersionRecord{}, os.ErrNotExist
}

func (s *ConfigStore) ListConfigAuditLogs(limit int) ([]ConfigAuditRecord, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	if s.db != nil {
		return s.listPostgresConfigAuditLogs(limit)
	}
	active, err := s.LoadPublicSiteConfig()
	if err != nil {
		return nil, err
	}
	doc, err := s.loadLocalLifecycleDocument(active)
	if err != nil {
		return nil, err
	}
	if len(doc.AuditLogs) < limit {
		limit = len(doc.AuditLogs)
	}
	return append([]ConfigAuditRecord{}, doc.AuditLogs[:limit]...), nil
}

func (s *ConfigStore) ClearConfigDraft(options ConfigWriteOptions) (ConfigLifecycleStatus, error) {
	options = normalizeConfigWriteOptions(options, "清除配置草稿")
	if s.db != nil {
		return s.clearPostgresConfigDraft(options)
	}
	active, err := s.LoadPublicSiteConfig()
	if err != nil {
		return ConfigLifecycleStatus{}, err
	}
	doc, err := s.loadLocalLifecycleDocument(active)
	if err != nil {
		return ConfigLifecycleStatus{}, err
	}
	doc.Draft = nil
	doc.appendAudit(options.Actor, options.Action, options.Module, safeConfigSummary(options.Summary), options.IP, doc.currentVersion(), time.Now())
	if err := s.saveLocalLifecycleDocument(doc); err != nil {
		return ConfigLifecycleStatus{}, err
	}
	return doc.lifecycleStatus(), nil
}

func (s *ConfigStore) loadLocalLifecycleDocument(active PublicSiteConfig) (localConfigLifecycleDocument, error) {
	lifecycleFile := localConfigLifecycleFilePath()
	doc := defaultLocalConfigLifecycleDocument(active)
	bytes, err := os.ReadFile(lifecycleFile)
	if err != nil {
		if os.IsNotExist(err) {
			return doc, nil
		}
		return doc, err
	}
	if err := json.Unmarshal(bytes, &doc); err != nil {
		return defaultLocalConfigLifecycleDocument(active), err
	}
	doc.normalize(active)
	return doc, nil
}

func (s *ConfigStore) saveLocalLifecycleDocument(doc localConfigLifecycleDocument) error {
	lifecycleFile := localConfigLifecycleFilePath()
	if err := os.MkdirAll(filepath.Dir(lifecycleFile), 0o755); err != nil {
		return err
	}
	doc.normalize(decryptPublicSiteConfigSecrets(doc.Active))
	bytes, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(lifecycleFile, bytes, 0o600)
}

func defaultLocalConfigLifecycleDocument(active PublicSiteConfig) localConfigLifecycleDocument {
	now := time.Now()
	encrypted := encryptPublicSiteConfigSecrets(mergePublicSiteConfigDefaults(active))
	record := ConfigVersionRecord{
		Version:     1,
		Config:      encrypted,
		Summary:     "初始化当前配置",
		Actor:       "system",
		IP:          "",
		CreatedAt:   now,
		PublishedAt: now,
	}
	return localConfigLifecycleDocument{
		Active:       encrypted,
		Versions:     []ConfigVersionRecord{record},
		AuditLogs:    []ConfigAuditRecord{},
		NextVersion:  2,
		NextAuditID:  1,
		UpdatedAt:    now,
		PublishedAt:  now,
		PublishedBy:  "system",
		LastSummary:  record.Summary,
		MigratedFrom: "site_config.local.json",
	}
}

func (d *localConfigLifecycleDocument) normalize(active PublicSiteConfig) {
	if d.Active.AppName == "" {
		d.Active = encryptPublicSiteConfigSecrets(mergePublicSiteConfigDefaults(active))
	}
	if len(d.Versions) == 0 {
		now := time.Now()
		d.Versions = []ConfigVersionRecord{{
			Version:     1,
			Config:      d.Active,
			Summary:     "初始化当前配置",
			Actor:       "system",
			CreatedAt:   now,
			PublishedAt: now,
		}}
	}
	if d.NextVersion <= 0 {
		maxVersion := 0
		for _, item := range d.Versions {
			if item.Version > maxVersion {
				maxVersion = item.Version
			}
		}
		d.NextVersion = maxVersion + 1
	}
	if d.NextAuditID <= 0 {
		d.NextAuditID = int64(len(d.AuditLogs) + 1)
	}
	if d.UpdatedAt.IsZero() {
		d.UpdatedAt = time.Now()
	}
	if d.PublishedAt.IsZero() {
		d.PublishedAt = d.Versions[0].PublishedAt
	}
	if d.PublishedBy == "" {
		d.PublishedBy = d.Versions[0].Actor
	}
	if d.LastSummary == "" {
		d.LastSummary = d.Versions[0].Summary
	}
}

func (d *localConfigLifecycleDocument) publicDraft() *ConfigDraftEnvelope {
	if d.Draft == nil {
		return nil
	}
	draft := *d.Draft
	draft.Config = adminPublicSiteConfigView(decryptPublicSiteConfigSecrets(draft.Config))
	return &draft
}

func (d *localConfigLifecycleDocument) lifecycleStatus() ConfigLifecycleStatus {
	status := ConfigLifecycleStatus{
		Version:         d.currentVersion(),
		UpdatedAt:       d.UpdatedAt,
		PublishedAt:     d.PublishedAt,
		PublishedBy:     d.PublishedBy,
		LastSummary:     d.LastSummary,
		HasDraft:        d.Draft != nil,
		Storage:         "json-lifecycle",
		ProductionReady: !IsProductionEnv(),
	}
	if d.Draft != nil {
		status.DraftVersion = d.Draft.Version
		status.LastDraftAt = d.Draft.UpdatedAt
		status.LastDraftBy = d.Draft.Actor
	}
	return status
}

func (d *localConfigLifecycleDocument) currentVersion() int {
	if len(d.Versions) == 0 {
		return 1
	}
	return d.Versions[0].Version
}

func (d *localConfigLifecycleDocument) appendAudit(actor string, action string, module string, summary string, ip string, version int, now time.Time) {
	if d.NextAuditID <= 0 {
		d.NextAuditID = 1
	}
	record := ConfigAuditRecord{
		ID:        d.NextAuditID,
		Actor:     actor,
		Action:    action,
		Module:    module,
		Summary:   summary,
		IP:        ip,
		Version:   version,
		CreatedAt: now,
	}
	d.NextAuditID++
	d.AuditLogs = append([]ConfigAuditRecord{record}, d.AuditLogs...)
	if len(d.AuditLogs) > 200 {
		d.AuditLogs = d.AuditLogs[:200]
	}
}

func normalizeConfigWriteOptions(options ConfigWriteOptions, fallbackAction string) ConfigWriteOptions {
	options.Actor = strings.TrimSpace(options.Actor)
	if options.Actor == "" {
		options.Actor = "管理员"
	}
	options.Module = strings.TrimSpace(options.Module)
	if options.Module == "" {
		options.Module = "配置中心"
	}
	options.Action = strings.TrimSpace(options.Action)
	if options.Action == "" {
		options.Action = fallbackAction
	}
	options.Summary = safeConfigSummary(options.Summary)
	return options
}

func safeConfigSummary(summary string) string {
	summary = strings.TrimSpace(summary)
	if summary == "" {
		return "调整配置"
	}
	for _, marker := range []string{"sk-", "AKIA", "enc:v1:", "password=", "secret="} {
		summary = strings.ReplaceAll(summary, marker, "[已隐藏]")
	}
	if len([]rune(summary)) > 160 {
		runes := []rune(summary)
		return string(runes[:160])
	}
	return summary
}

func localConfigLifecycleFilePath() string {
	configFile := localConfigFilePath()
	ext := filepath.Ext(configFile)
	if ext == "" {
		return configFile + ".lifecycle.json"
	}
	return strings.TrimSuffix(configFile, ext) + ".lifecycle" + ext
}
