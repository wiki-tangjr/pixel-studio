-- 生图网站数据库结构草案
-- PostgreSQL 15+

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE tenants (
  id                BIGSERIAL PRIMARY KEY,
  tenant_code       VARCHAR(64) NOT NULL UNIQUE,
  tenant_type       VARCHAR(32) NOT NULL DEFAULT 'platform',
  tenant_name       VARCHAR(255) NOT NULL,
  parent_tenant_id  BIGINT REFERENCES tenants(id),
  status            VARCHAR(32) NOT NULL DEFAULT 'active',
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE tenant_brandings (
  id                BIGSERIAL PRIMARY KEY,
  tenant_id         BIGINT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  site_name         VARCHAR(255) NOT NULL,
  logo_path         TEXT,
  favicon_path      TEXT,
  banner_path       TEXT,
  primary_color     VARCHAR(32),
  support_contact   VARCHAR(255),
  footer_text       TEXT,
  hide_master_brand BOOLEAN NOT NULL DEFAULT FALSE,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id)
);

CREATE TABLE tenant_domains (
  id                BIGSERIAL PRIMARY KEY,
  tenant_id         BIGINT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  domain            VARCHAR(255) NOT NULL UNIQUE,
  domain_type       VARCHAR(32) NOT NULL DEFAULT 'custom',
  ssl_status        VARCHAR(32) NOT NULL DEFAULT 'pending',
  dns_status        VARCHAR(32) NOT NULL DEFAULT 'pending',
  is_primary        BOOLEAN NOT NULL DEFAULT FALSE,
  verified_at       TIMESTAMPTZ,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE users (
  id                BIGSERIAL PRIMARY KEY,
  tenant_id         BIGINT NOT NULL REFERENCES tenants(id),
  user_no           VARCHAR(64) NOT NULL UNIQUE,
  nickname          VARCHAR(100) NOT NULL,
  avatar_url        TEXT,
  email             VARCHAR(255),
  mobile            VARCHAR(32),
  password_hash     TEXT,
  status            VARCHAR(32) NOT NULL DEFAULT 'active',
  register_source   VARCHAR(32) NOT NULL DEFAULT 'web',
  last_login_at     TIMESTAMPTZ,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_tenant_id ON users(tenant_id);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_mobile ON users(mobile);

CREATE TABLE user_auth_methods (
  id                BIGSERIAL PRIMARY KEY,
  user_id           BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  auth_type         VARCHAR(32) NOT NULL,
  auth_identifier   VARCHAR(255) NOT NULL,
  auth_secret       TEXT,
  is_verified       BOOLEAN NOT NULL DEFAULT FALSE,
  verified_at       TIMESTAMPTZ,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (auth_type, auth_identifier)
);

CREATE TABLE user_profiles (
  id                        BIGSERIAL PRIMARY KEY,
  user_id                   BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  bio                       TEXT,
  locale                    VARCHAR(16) NOT NULL DEFAULT 'zh-CN',
  theme_mode                VARCHAR(16) NOT NULL DEFAULT 'system',
  default_generate_count    INTEGER NOT NULL DEFAULT 1,
  default_ratio             VARCHAR(16) NOT NULL DEFAULT '1:1',
  default_resolution        VARCHAR(32) NOT NULL DEFAULT '1024x1024',
  created_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (user_id)
);

CREATE TABLE external_api_keys (
  id                BIGSERIAL PRIMARY KEY,
  user_id           BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  provider_type     VARCHAR(64) NOT NULL,
  binding_name      VARCHAR(255) NOT NULL,
  masked_key        VARCHAR(255) NOT NULL,
  encrypted_key     TEXT NOT NULL,
  status            VARCHAR(32) NOT NULL DEFAULT 'active',
  last_check_at     TIMESTAMPTZ,
  last_check_result JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_external_api_keys_user_id ON external_api_keys(user_id);

CREATE TABLE providers (
  id                BIGSERIAL PRIMARY KEY,
  provider_code     VARCHAR(64) NOT NULL UNIQUE,
  provider_name     VARCHAR(255) NOT NULL,
  base_url          TEXT NOT NULL,
  auth_type         VARCHAR(32) NOT NULL DEFAULT 'api_key',
  encrypted_secret  TEXT,
  status            VARCHAR(32) NOT NULL DEFAULT 'active',
  extra_config      JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE models (
  id                BIGSERIAL PRIMARY KEY,
  provider_id       BIGINT NOT NULL REFERENCES providers(id),
  model_code        VARCHAR(128) NOT NULL UNIQUE,
  model_name        VARCHAR(255) NOT NULL,
  media_type        VARCHAR(32) NOT NULL DEFAULT 'image',
  capabilities      JSONB NOT NULL DEFAULT '[]'::jsonb,
  pricing_mode      VARCHAR(32) NOT NULL DEFAULT 'per_image',
  price_value       NUMERIC(18,6) NOT NULL DEFAULT 0,
  status            VARCHAR(32) NOT NULL DEFAULT 'active',
  sort_order        INTEGER NOT NULL DEFAULT 0,
  config_json       JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE scene_categories (
  id                BIGSERIAL PRIMARY KEY,
  code              VARCHAR(64) NOT NULL UNIQUE,
  name_zh           VARCHAR(100) NOT NULL,
  name_en           VARCHAR(100),
  description       TEXT,
  sort_order        INTEGER NOT NULL DEFAULT 0,
  status            VARCHAR(32) NOT NULL DEFAULT 'active',
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE scene_templates (
  id                        BIGSERIAL PRIMARY KEY,
  tenant_id                 BIGINT NOT NULL REFERENCES tenants(id),
  scene_category_id         BIGINT NOT NULL REFERENCES scene_categories(id),
  template_name             VARCHAR(255) NOT NULL,
  template_type             VARCHAR(32) NOT NULL DEFAULT 'basic',
  description               TEXT,
  prompt_template           TEXT NOT NULL,
  negative_prompt_template  TEXT,
  default_params_json       JSONB NOT NULL DEFAULT '{}'::jsonb,
  form_schema_json          JSONB NOT NULL DEFAULT '{}'::jsonb,
  example_media_id          BIGINT,
  status                    VARCHAR(32) NOT NULL DEFAULT 'active',
  created_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at                TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_scene_templates_tenant_id ON scene_templates(tenant_id);
CREATE INDEX idx_scene_templates_scene_category_id ON scene_templates(scene_category_id);

CREATE TABLE conversations (
  id                BIGSERIAL PRIMARY KEY,
  tenant_id         BIGINT NOT NULL REFERENCES tenants(id),
  user_id           BIGINT NOT NULL REFERENCES users(id),
  scene_category_id BIGINT REFERENCES scene_categories(id),
  title             VARCHAR(255) NOT NULL,
  status            VARCHAR(32) NOT NULL DEFAULT 'active',
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_conversations_tenant_user ON conversations(tenant_id, user_id);

CREATE TABLE conversation_messages (
  id                BIGSERIAL PRIMARY KEY,
  conversation_id   BIGINT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
  role              VARCHAR(32) NOT NULL,
  message_type      VARCHAR(32) NOT NULL DEFAULT 'text',
  content           TEXT NOT NULL,
  structured_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_conversation_messages_conversation_id ON conversation_messages(conversation_id);

CREATE TABLE generation_tasks (
  id                BIGSERIAL PRIMARY KEY,
  tenant_id         BIGINT NOT NULL REFERENCES tenants(id),
  user_id           BIGINT NOT NULL REFERENCES users(id),
  conversation_id   BIGINT REFERENCES conversations(id),
  task_type         VARCHAR(32) NOT NULL,
  source_mode       VARCHAR(32) NOT NULL DEFAULT 'platform_wallet',
  external_key_id   BIGINT REFERENCES external_api_keys(id),
  model_id          BIGINT NOT NULL REFERENCES models(id),
  template_id       BIGINT REFERENCES scene_templates(id),
  resolved_prompt   TEXT NOT NULL,
  input_payload     JSONB NOT NULL DEFAULT '{}'::jsonb,
  generate_count    INTEGER NOT NULL DEFAULT 1,
  resolution        VARCHAR(32) NOT NULL DEFAULT '1024x1024',
  status            VARCHAR(32) NOT NULL DEFAULT 'queued',
  queue_name        VARCHAR(64) NOT NULL DEFAULT 'image',
  cost_amount       NUMERIC(18,6) NOT NULL DEFAULT 0,
  cost_currency     VARCHAR(16) NOT NULL DEFAULT 'CNY',
  cost_source       VARCHAR(32) NOT NULL DEFAULT 'wallet',
  provider_task_id  VARCHAR(255),
  error_code        VARCHAR(64),
  error_message     TEXT,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  started_at        TIMESTAMPTZ,
  finished_at       TIMESTAMPTZ
);

CREATE INDEX idx_generation_tasks_tenant_user ON generation_tasks(tenant_id, user_id);
CREATE INDEX idx_generation_tasks_status ON generation_tasks(status);

CREATE TABLE media_files (
  id                BIGSERIAL PRIMARY KEY,
  tenant_id         BIGINT NOT NULL REFERENCES tenants(id),
  user_id           BIGINT REFERENCES users(id),
  file_type         VARCHAR(32) NOT NULL DEFAULT 'image',
  storage_type      VARCHAR(32) NOT NULL DEFAULT 's3',
  storage_path      TEXT NOT NULL,
  mime_type         VARCHAR(128) NOT NULL,
  width             INTEGER,
  height            INTEGER,
  size_bytes        BIGINT,
  sha256            VARCHAR(128),
  metadata_json     JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_media_files_tenant_id ON media_files(tenant_id);

CREATE TABLE task_media_relations (
  id                BIGSERIAL PRIMARY KEY,
  task_id           BIGINT NOT NULL REFERENCES generation_tasks(id) ON DELETE CASCADE,
  media_id          BIGINT NOT NULL REFERENCES media_files(id) ON DELETE CASCADE,
  relation_type     VARCHAR(32) NOT NULL,
  sort_order        INTEGER NOT NULL DEFAULT 0,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_task_media_relations_task_id ON task_media_relations(task_id);

CREATE TABLE works (
  id                BIGSERIAL PRIMARY KEY,
  tenant_id         BIGINT NOT NULL REFERENCES tenants(id),
  user_id           BIGINT NOT NULL REFERENCES users(id),
  task_id           BIGINT NOT NULL REFERENCES generation_tasks(id),
  cover_media_id    BIGINT REFERENCES media_files(id),
  title             VARCHAR(255),
  is_public         BOOLEAN NOT NULL DEFAULT FALSE,
  status            VARCHAR(32) NOT NULL DEFAULT 'active',
  published_at      TIMESTAMPTZ,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE showcases (
  id                BIGSERIAL PRIMARY KEY,
  tenant_id         BIGINT NOT NULL REFERENCES tenants(id),
  work_id           BIGINT REFERENCES works(id),
  author_user_id    BIGINT REFERENCES users(id),
  cover_media_id    BIGINT NOT NULL REFERENCES media_files(id),
  title             VARCHAR(255) NOT NULL,
  prompt_excerpt    TEXT,
  resolution        VARCHAR(32),
  model_code        VARCHAR(128),
  tags_json         JSONB NOT NULL DEFAULT '[]'::jsonb,
  status            VARCHAR(32) NOT NULL DEFAULT 'draft',
  sort_order        INTEGER NOT NULL DEFAULT 0,
  published_at      TIMESTAMPTZ,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE wallets (
  id                BIGSERIAL PRIMARY KEY,
  tenant_id         BIGINT NOT NULL REFERENCES tenants(id),
  user_id           BIGINT NOT NULL REFERENCES users(id),
  balance_amount    NUMERIC(18,6) NOT NULL DEFAULT 0,
  frozen_amount     NUMERIC(18,6) NOT NULL DEFAULT 0,
  status            VARCHAR(32) NOT NULL DEFAULT 'active',
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (user_id)
);

CREATE TABLE wallet_transactions (
  id                BIGSERIAL PRIMARY KEY,
  wallet_id         BIGINT NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
  transaction_type  VARCHAR(32) NOT NULL,
  amount            NUMERIC(18,6) NOT NULL,
  balance_before    NUMERIC(18,6) NOT NULL,
  balance_after     NUMERIC(18,6) NOT NULL,
  biz_type          VARCHAR(32) NOT NULL,
  biz_id            BIGINT,
  remark            TEXT,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_wallet_transactions_wallet_id ON wallet_transactions(wallet_id);

CREATE TABLE payment_channels (
  id                BIGSERIAL PRIMARY KEY,
  channel_code      VARCHAR(64) NOT NULL UNIQUE,
  channel_name      VARCHAR(100) NOT NULL,
  config_json       JSONB NOT NULL DEFAULT '{}'::jsonb,
  enabled           BOOLEAN NOT NULL DEFAULT TRUE,
  sort_order        INTEGER NOT NULL DEFAULT 0,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE orders (
  id                BIGSERIAL PRIMARY KEY,
  tenant_id         BIGINT NOT NULL REFERENCES tenants(id),
  user_id           BIGINT NOT NULL REFERENCES users(id),
  order_no          VARCHAR(64) NOT NULL UNIQUE,
  order_type        VARCHAR(32) NOT NULL,
  amount            NUMERIC(18,6) NOT NULL,
  currency          VARCHAR(16) NOT NULL DEFAULT 'CNY',
  payment_channel   VARCHAR(64) NOT NULL,
  status            VARCHAR(32) NOT NULL DEFAULT 'pending',
  ext_order_no      VARCHAR(255),
  paid_at           TIMESTAMPTZ,
  extra_json        JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_orders_tenant_user ON orders(tenant_id, user_id);

CREATE TABLE affiliate_rules (
  id                  BIGSERIAL PRIMARY KEY,
  tenant_id           BIGINT NOT NULL REFERENCES tenants(id),
  rule_name           VARCHAR(255) NOT NULL,
  commission_basis    VARCHAR(32) NOT NULL DEFAULT 'recharge',
  level_one_rate      NUMERIC(8,4) NOT NULL DEFAULT 0,
  level_two_rate      NUMERIC(8,4) NOT NULL DEFAULT 0,
  freeze_days         INTEGER NOT NULL DEFAULT 0,
  enabled             BOOLEAN NOT NULL DEFAULT TRUE,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE invite_relations (
  id                BIGSERIAL PRIMARY KEY,
  tenant_id         BIGINT NOT NULL REFERENCES tenants(id),
  inviter_user_id   BIGINT NOT NULL REFERENCES users(id),
  invitee_user_id   BIGINT NOT NULL REFERENCES users(id),
  level             INTEGER NOT NULL,
  bound_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (invitee_user_id)
);

CREATE TABLE commission_records (
  id                BIGSERIAL PRIMARY KEY,
  tenant_id         BIGINT NOT NULL REFERENCES tenants(id),
  user_id           BIGINT NOT NULL REFERENCES users(id),
  source_user_id    BIGINT NOT NULL REFERENCES users(id),
  source_order_id   BIGINT REFERENCES orders(id),
  commission_basis  VARCHAR(32) NOT NULL,
  commission_amount NUMERIC(18,6) NOT NULL,
  status            VARCHAR(32) NOT NULL DEFAULT 'pending',
  settled_at        TIMESTAMPTZ,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE withdraw_requests (
  id                BIGSERIAL PRIMARY KEY,
  tenant_id         BIGINT NOT NULL REFERENCES tenants(id),
  user_id           BIGINT NOT NULL REFERENCES users(id),
  amount            NUMERIC(18,6) NOT NULL,
  withdraw_channel  VARCHAR(32) NOT NULL,
  account_info      JSONB NOT NULL DEFAULT '{}'::jsonb,
  status            VARCHAR(32) NOT NULL DEFAULT 'pending',
  reviewed_at       TIMESTAMPTZ,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE agents (
  id                        BIGSERIAL PRIMARY KEY,
  tenant_id                 BIGINT NOT NULL UNIQUE REFERENCES tenants(id),
  agent_level               VARCHAR(32) NOT NULL DEFAULT 'standard',
  commission_rate           NUMERIC(8,4) NOT NULL DEFAULT 0,
  white_label_enabled       BOOLEAN NOT NULL DEFAULT FALSE,
  custom_domain_enabled     BOOLEAN NOT NULL DEFAULT FALSE,
  can_set_retail_price      BOOLEAN NOT NULL DEFAULT TRUE,
  can_view_customer_works   BOOLEAN NOT NULL DEFAULT FALSE,
  price_floor_enabled       BOOLEAN NOT NULL DEFAULT TRUE,
  status                    VARCHAR(32) NOT NULL DEFAULT 'active',
  created_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at                TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE system_configs (
  id                BIGSERIAL PRIMARY KEY,
  tenant_id         BIGINT REFERENCES tenants(id),
  config_group      VARCHAR(64) NOT NULL,
  config_key        VARCHAR(128) NOT NULL,
  config_value      JSONB NOT NULL DEFAULT '{}'::jsonb,
  is_public         BOOLEAN NOT NULL DEFAULT FALSE,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, config_group, config_key)
);

CREATE TABLE ai_label_policies (
  id                        BIGSERIAL PRIMARY KEY,
  tenant_id                 BIGINT NOT NULL REFERENCES tenants(id),
  policy_name               VARCHAR(255) NOT NULL,
  applies_to_user_type      VARCHAR(32) NOT NULL DEFAULT 'all',
  applies_to_payment_type   VARCHAR(32) NOT NULL DEFAULT 'all',
  applies_to_task_type      VARCHAR(32) NOT NULL DEFAULT 'all',
  applies_to_model_code     VARCHAR(128),
  visible_label_enabled     BOOLEAN NOT NULL DEFAULT TRUE,
  metadata_label_enabled    BOOLEAN NOT NULL DEFAULT TRUE,
  download_clean_allowed    BOOLEAN NOT NULL DEFAULT FALSE,
  extra_config              JSONB NOT NULL DEFAULT '{}'::jsonb,
  status                    VARCHAR(32) NOT NULL DEFAULT 'active',
  created_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at                TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_ai_label_policies_tenant_id ON ai_label_policies(tenant_id);

CREATE TABLE audit_logs (
  id                BIGSERIAL PRIMARY KEY,
  tenant_id         BIGINT REFERENCES tenants(id),
  operator_id       BIGINT REFERENCES users(id),
  operator_role     VARCHAR(32) NOT NULL,
  action            VARCHAR(128) NOT NULL,
  target_type       VARCHAR(64) NOT NULL,
  target_id         BIGINT,
  detail_json       JSONB NOT NULL DEFAULT '{}'::jsonb,
  ip                INET,
  user_agent        TEXT,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_logs_tenant_id ON audit_logs(tenant_id);
CREATE INDEX idx_audit_logs_operator_id ON audit_logs(operator_id);
