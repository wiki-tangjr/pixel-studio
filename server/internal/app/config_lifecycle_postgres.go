package app

import (
	"database/sql"
	"encoding/json"
	"time"
)

func (s *ConfigStore) preparePostgresConfigLifecycle() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS app_site_config_active (
			id INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1),
			config JSONB NOT NULL,
			version INTEGER NOT NULL DEFAULT 1,
			summary TEXT NOT NULL DEFAULT '',
			actor TEXT NOT NULL DEFAULT '',
			ip TEXT NOT NULL DEFAULT '',
			published_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS app_site_config_drafts (
			id INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1),
			config JSONB NOT NULL,
			version INTEGER NOT NULL DEFAULT 1,
			summary TEXT NOT NULL DEFAULT '',
			actor TEXT NOT NULL DEFAULT '',
			ip TEXT NOT NULL DEFAULT '',
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS app_site_config_versions (
			version INTEGER PRIMARY KEY,
			config JSONB NOT NULL,
			summary TEXT NOT NULL DEFAULT '',
			actor TEXT NOT NULL DEFAULT '',
			ip TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			published_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS app_site_config_audit_logs (
			id BIGSERIAL PRIMARY KEY,
			actor TEXT NOT NULL DEFAULT '',
			action TEXT NOT NULL,
			module TEXT NOT NULL,
			summary TEXT NOT NULL DEFAULT '',
			ip TEXT NOT NULL DEFAULT '',
			version INTEGER NOT NULL DEFAULT 0,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_app_site_config_audit_created_at
			ON app_site_config_audit_logs(created_at DESC);
	`)
	return err
}

func (s *ConfigStore) loadPostgresActiveConfig(defaults PublicSiteConfig) (PublicSiteConfig, error) {
	var payload []byte
	err := s.db.QueryRow(`SELECT config FROM app_site_config_active WHERE id = 1`).Scan(&payload)
	if err != nil {
		if err == sql.ErrNoRows {
			return defaults, nil
		}
		return defaults, err
	}
	if len(payload) == 0 {
		return defaults, nil
	}
	if err := json.Unmarshal(payload, &defaults); err != nil {
		return defaultPublicSiteConfigFromEnv(), err
	}
	return decryptPublicSiteConfigSecrets(mergePublicSiteConfigDefaults(defaults)), nil
}

func (s *ConfigStore) writePostgresActiveConfig(config PublicSiteConfig, version int, actor string, summary string, ip string) error {
	bytes, err := json.Marshal(config)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`
		INSERT INTO app_site_config_active (id, config, version, summary, actor, ip, published_at, updated_at)
		VALUES (1, $1::jsonb, $2, $3, $4, $5, NOW(), NOW())
		ON CONFLICT (id)
		DO UPDATE SET config = EXCLUDED.config,
		              version = EXCLUDED.version,
		              summary = EXCLUDED.summary,
		              actor = EXCLUDED.actor,
		              ip = EXCLUDED.ip,
		              published_at = EXCLUDED.published_at,
		              updated_at = NOW()
	`, string(bytes), version, summary, actor, ip)
	return err
}

func (s *ConfigStore) loadPostgresConfigState(active PublicSiteConfig) (*ConfigDraftEnvelope, ConfigLifecycleStatus, error) {
	status := ConfigLifecycleStatus{
		Version:         1,
		UpdatedAt:       time.Now(),
		Storage:         "postgres",
		ProductionReady: true,
	}
	var summary, actor, ip string
	err := s.db.QueryRow(`
		SELECT version, summary, actor, ip, published_at, updated_at
		FROM app_site_config_active
		WHERE id = 1
	`).Scan(&status.Version, &summary, &actor, &ip, &status.PublishedAt, &status.UpdatedAt)
	if err != nil && err != sql.ErrNoRows {
		return nil, status, err
	}
	if err == sql.ErrNoRows {
		status.LastSummary = "默认配置"
		status.PublishedBy = "system"
	} else {
		status.LastSummary = summary
		status.PublishedBy = actor
	}

	var draftPayload []byte
	var draft ConfigDraftEnvelope
	err = s.db.QueryRow(`
		SELECT config, version, actor, summary, ip, updated_at
		FROM app_site_config_drafts
		WHERE id = 1
	`).Scan(&draftPayload, &draft.Version, &draft.Actor, &draft.Summary, &draft.IP, &draft.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, status, nil
		}
		return nil, status, err
	}
	draft.Config = active
	if len(draftPayload) > 0 {
		if err := json.Unmarshal(draftPayload, &draft.Config); err != nil {
			return nil, status, err
		}
		draft.Config = adminPublicSiteConfigView(decryptPublicSiteConfigSecrets(draft.Config))
	}
	status.HasDraft = true
	status.DraftVersion = draft.Version
	status.LastDraftAt = draft.UpdatedAt
	status.LastDraftBy = draft.Actor
	return &draft, status, nil
}

func (s *ConfigStore) savePostgresDraftConfig(config PublicSiteConfig, options ConfigWriteOptions) (ConfigDraftEnvelope, ConfigLifecycleStatus, error) {
	active, _, status, err := s.LoadConfigCenterState()
	if err != nil {
		return ConfigDraftEnvelope{}, status, err
	}
	version := status.Version + 1
	if status.HasDraft && status.DraftVersion > 0 {
		version = status.DraftVersion
	}
	config = encryptPublicSiteConfigSecrets(mergePublicSiteConfigDefaults(preservePublicSiteConfigSecrets(config, active)))
	bytes, err := json.Marshal(config)
	if err != nil {
		return ConfigDraftEnvelope{}, status, err
	}
	now := time.Now()
	_, err = s.db.Exec(`
		INSERT INTO app_site_config_drafts (id, config, version, summary, actor, ip, updated_at)
		VALUES (1, $1::jsonb, $2, $3, $4, $5, NOW())
		ON CONFLICT (id)
		DO UPDATE SET config = EXCLUDED.config,
		              version = EXCLUDED.version,
		              summary = EXCLUDED.summary,
		              actor = EXCLUDED.actor,
		              ip = EXCLUDED.ip,
		              updated_at = NOW()
	`, string(bytes), version, options.Summary, options.Actor, options.IP)
	if err != nil {
		return ConfigDraftEnvelope{}, status, err
	}
	_ = s.insertPostgresAudit(options.Actor, options.Action, options.Module, options.Summary, options.IP, version)
	draft := ConfigDraftEnvelope{
		Config:    adminPublicSiteConfigView(decryptPublicSiteConfigSecrets(config)),
		Version:   version,
		Actor:     options.Actor,
		Summary:   options.Summary,
		IP:        options.IP,
		UpdatedAt: now,
	}
	status.HasDraft = true
	status.DraftVersion = version
	status.LastDraftAt = now
	status.LastDraftBy = options.Actor
	return draft, status, nil
}

func (s *ConfigStore) publishPostgresConfig(config PublicSiteConfig, options ConfigWriteOptions) (ConfigVersionRecord, error) {
	active, _, status, err := s.LoadConfigCenterState()
	if err != nil {
		return ConfigVersionRecord{}, err
	}
	version := status.Version + 1
	if version <= 0 {
		version = 1
	}
	config = encryptPublicSiteConfigSecrets(mergePublicSiteConfigDefaults(preservePublicSiteConfigSecrets(config, active)))
	bytes, err := json.Marshal(config)
	if err != nil {
		return ConfigVersionRecord{}, err
	}
	now := time.Now()
	if err := s.writePostgresActiveConfig(config, version, options.Actor, options.Summary, options.IP); err != nil {
		return ConfigVersionRecord{}, err
	}
	_, err = s.db.Exec(`
		INSERT INTO app_site_config_versions (version, config, summary, actor, ip, created_at, published_at)
		VALUES ($1, $2::jsonb, $3, $4, $5, NOW(), NOW())
		ON CONFLICT (version)
		DO UPDATE SET config = EXCLUDED.config,
		              summary = EXCLUDED.summary,
		              actor = EXCLUDED.actor,
		              ip = EXCLUDED.ip,
		              published_at = EXCLUDED.published_at
	`, version, string(bytes), options.Summary, options.Actor, options.IP)
	if err != nil {
		return ConfigVersionRecord{}, err
	}
	_, _ = s.db.Exec(`DELETE FROM app_site_config_drafts WHERE id = 1`)
	_ = s.insertPostgresAudit(options.Actor, options.Action, options.Module, options.Summary, options.IP, version)
	return ConfigVersionRecord{
		Version:     version,
		Config:      adminPublicSiteConfigView(decryptPublicSiteConfigSecrets(config)),
		Summary:     options.Summary,
		Actor:       options.Actor,
		IP:          options.IP,
		CreatedAt:   now,
		PublishedAt: now,
	}, nil
}

func (s *ConfigStore) listPostgresConfigVersions(includeConfig bool) ([]ConfigVersionRecord, error) {
	rows, err := s.db.Query(`
		SELECT version, config, summary, actor, ip, created_at, published_at
		FROM app_site_config_versions
		ORDER BY version DESC
		LIMIT 50
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]ConfigVersionRecord, 0)
	for rows.Next() {
		var item ConfigVersionRecord
		var payload []byte
		if err := rows.Scan(&item.Version, &payload, &item.Summary, &item.Actor, &item.IP, &item.CreatedAt, &item.PublishedAt); err != nil {
			continue
		}
		if includeConfig && len(payload) > 0 {
			_ = json.Unmarshal(payload, &item.Config)
			item.Config = adminPublicSiteConfigView(decryptPublicSiteConfigSecrets(item.Config))
		}
		records = append(records, item)
	}
	return records, nil
}

func (s *ConfigStore) loadPostgresConfigVersion(version int) (ConfigVersionRecord, error) {
	var item ConfigVersionRecord
	var payload []byte
	err := s.db.QueryRow(`
		SELECT version, config, summary, actor, ip, created_at, published_at
		FROM app_site_config_versions
		WHERE version = $1
	`, version).Scan(&item.Version, &payload, &item.Summary, &item.Actor, &item.IP, &item.CreatedAt, &item.PublishedAt)
	if err != nil {
		return ConfigVersionRecord{}, err
	}
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &item.Config); err != nil {
			return ConfigVersionRecord{}, err
		}
		item.Config = decryptPublicSiteConfigSecrets(item.Config)
	}
	return item, nil
}

func (s *ConfigStore) listPostgresConfigAuditLogs(limit int) ([]ConfigAuditRecord, error) {
	rows, err := s.db.Query(`
		SELECT id, actor, action, module, summary, ip, version, created_at
		FROM app_site_config_audit_logs
		ORDER BY id DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]ConfigAuditRecord, 0)
	for rows.Next() {
		var item ConfigAuditRecord
		if err := rows.Scan(&item.ID, &item.Actor, &item.Action, &item.Module, &item.Summary, &item.IP, &item.Version, &item.CreatedAt); err != nil {
			continue
		}
		records = append(records, item)
	}
	return records, nil
}

func (s *ConfigStore) clearPostgresConfigDraft(options ConfigWriteOptions) (ConfigLifecycleStatus, error) {
	_, err := s.db.Exec(`DELETE FROM app_site_config_drafts WHERE id = 1`)
	if err != nil {
		return ConfigLifecycleStatus{}, err
	}
	_ = s.insertPostgresAudit(options.Actor, options.Action, options.Module, options.Summary, options.IP, 0)
	active, _, status, err := s.LoadConfigCenterState()
	if err != nil {
		return status, err
	}
	_ = active
	status.HasDraft = false
	return status, nil
}

func (s *ConfigStore) insertPostgresAudit(actor string, action string, module string, summary string, ip string, version int) error {
	_, err := s.db.Exec(`
		INSERT INTO app_site_config_audit_logs (actor, action, module, summary, ip, version, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
	`, actor, action, module, summary, ip, version)
	return err
}
