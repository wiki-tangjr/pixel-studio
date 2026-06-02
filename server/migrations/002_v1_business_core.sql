-- 生图网站 V1 业务核心表
-- 当前后端在 postgres 模式下仍以 app_runtime_documents(JSONB) 承载部分业务状态，
-- 本迁移提供上线前应保留的规范化表结构，便于后续把 BusinessStateStore 拆成正式仓储。

CREATE TABLE IF NOT EXISTS app_users (
  id BIGSERIAL PRIMARY KEY,
  email TEXT,
  mobile TEXT,
  nickname TEXT NOT NULL,
  avatar_url TEXT,
  bio TEXT,
  locale TEXT NOT NULL DEFAULT 'zh-CN',
  theme TEXT NOT NULL DEFAULT 'light',
  status TEXT NOT NULL DEFAULT 'active',
  roles JSONB NOT NULL DEFAULT '["user"]'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_app_users_email_unique
  ON app_users(email)
  WHERE email IS NOT NULL AND email <> '';

CREATE UNIQUE INDEX IF NOT EXISTS idx_app_users_mobile_unique
  ON app_users(mobile)
  WHERE mobile IS NOT NULL AND mobile <> '';

CREATE TABLE IF NOT EXISTS app_wallets (
  user_id BIGINT PRIMARY KEY REFERENCES app_users(id) ON DELETE CASCADE,
  balance NUMERIC(18, 6) NOT NULL DEFAULT 0,
  frozen_balance NUMERIC(18, 6) NOT NULL DEFAULT 0,
  currency TEXT NOT NULL DEFAULT 'CREDITS',
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS app_wallet_transactions (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES app_users(id) ON DELETE CASCADE,
  transaction_type TEXT NOT NULL,
  ref_type TEXT,
  ref_id TEXT,
  amount NUMERIC(18, 6) NOT NULL,
  balance NUMERIC(18, 6) NOT NULL,
  remark TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_app_wallet_transactions_user_id
  ON app_wallet_transactions(user_id);

CREATE INDEX IF NOT EXISTS idx_app_wallet_transactions_ref
  ON app_wallet_transactions(ref_type, ref_id);

CREATE TABLE IF NOT EXISTS app_recharge_orders (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES app_users(id) ON DELETE CASCADE,
  order_no TEXT NOT NULL UNIQUE,
  provider_id TEXT NOT NULL,
  amount NUMERIC(18, 6) NOT NULL,
  credits NUMERIC(18, 6) NOT NULL,
  status TEXT NOT NULL DEFAULT 'pending',
  pay_url TEXT,
  fail_reason TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  paid_at TIMESTAMPTZ,
  closed_at TIMESTAMPTZ,
  refunded_at TIMESTAMPTZ
);

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_constraint
    WHERE conname = 'app_recharge_orders_status_check'
  ) THEN
    ALTER TABLE app_recharge_orders
      ADD CONSTRAINT app_recharge_orders_status_check
      CHECK (status IN ('pending', 'paid', 'failed', 'closed', 'canceled', 'refunded', 'exception'))
      NOT VALID;
  END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_app_recharge_orders_user_id
  ON app_recharge_orders(user_id);

CREATE INDEX IF NOT EXISTS idx_app_recharge_orders_status_created_at
  ON app_recharge_orders(status, created_at DESC);

CREATE TABLE IF NOT EXISTS app_agent_profiles (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL UNIQUE REFERENCES app_users(id) ON DELETE CASCADE,
  brand_name TEXT NOT NULL,
  subdomain TEXT,
  custom_domain TEXT,
  whitelabel_enabled BOOLEAN NOT NULL DEFAULT FALSE,
  can_view_customer_images BOOLEAN NOT NULL DEFAULT FALSE,
  can_view_customer_prompts BOOLEAN NOT NULL DEFAULT FALSE,
  retail_markup_rate NUMERIC(8, 4) NOT NULL DEFAULT 0,
  monthly_agency_fee NUMERIC(18, 6) NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'pending',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS app_agent_applications (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES app_users(id) ON DELETE CASCADE,
  brand_name TEXT NOT NULL,
  industry TEXT,
  contact TEXT,
  plan TEXT,
  status TEXT NOT NULL DEFAULT 'pending',
  review_note TEXT,
  reviewer TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS app_agent_domains (
  id BIGSERIAL PRIMARY KEY,
  agent_id BIGINT NOT NULL,
  domain TEXT NOT NULL,
  domain_type TEXT NOT NULL DEFAULT 'custom',
  status TEXT NOT NULL DEFAULT 'pending',
  verify_txt TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS app_external_keys (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES app_users(id) ON DELETE CASCADE,
  provider TEXT NOT NULL,
  name TEXT NOT NULL,
  masked_key TEXT NOT NULL,
  encrypted_key TEXT,
  base_url TEXT,
  status TEXT NOT NULL DEFAULT 'active',
  last_checked_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_app_external_keys_user_id
  ON app_external_keys(user_id);

CREATE TABLE IF NOT EXISTS app_media_assets (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT REFERENCES app_users(id) ON DELETE SET NULL,
  name TEXT NOT NULL,
  url TEXT NOT NULL,
  content_type TEXT,
  size_bytes BIGINT NOT NULL DEFAULT 0,
  scene_code TEXT,
  purpose TEXT,
  width INTEGER,
  height INTEGER,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS app_works (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES app_users(id) ON DELETE CASCADE,
  task_id BIGINT,
  title TEXT NOT NULL,
  scene_code TEXT,
  image_url TEXT,
  prompt TEXT,
  resolution TEXT,
  model_name TEXT,
  favorited BOOLEAN NOT NULL DEFAULT FALSE,
  published BOOLEAN NOT NULL DEFAULT FALSE,
  metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_app_works_user_id
  ON app_works(user_id);

CREATE TABLE IF NOT EXISTS app_payment_callbacks (
  id BIGSERIAL PRIMARY KEY,
  order_no TEXT NOT NULL,
  provider_id TEXT NOT NULL,
  mode TEXT NOT NULL DEFAULT 'sandbox',
  status TEXT NOT NULL,
  message TEXT,
  verified BOOLEAN NOT NULL DEFAULT FALSE,
  metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_app_payment_callbacks_order_no
  ON app_payment_callbacks(order_no);

CREATE INDEX IF NOT EXISTS idx_app_payment_callbacks_status_created_at
  ON app_payment_callbacks(status, created_at DESC);

CREATE TABLE IF NOT EXISTS app_external_service_tests (
  id BIGSERIAL PRIMARY KEY,
  service TEXT NOT NULL,
  action TEXT NOT NULL,
  status TEXT NOT NULL,
  mode TEXT NOT NULL DEFAULT 'local-check',
  message TEXT,
  actor TEXT,
  ip TEXT,
  metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_app_external_service_tests_service_created_at
  ON app_external_service_tests(service, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_app_external_service_tests_status_created_at
  ON app_external_service_tests(status, created_at DESC);

CREATE TABLE IF NOT EXISTS app_model_calls (
  id BIGSERIAL PRIMARY KEY,
  task_id BIGINT,
  user_id BIGINT,
  backend_id TEXT,
  backend_name TEXT,
  mode TEXT NOT NULL DEFAULT 'sandbox',
  status TEXT NOT NULL,
  message TEXT,
  latency_ms INTEGER NOT NULL DEFAULT 0,
  metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_app_model_calls_task_id
  ON app_model_calls(task_id);

CREATE TABLE IF NOT EXISTS app_notifications (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT,
  channel TEXT NOT NULL,
  scene TEXT NOT NULL,
  status TEXT NOT NULL,
  message TEXT,
  metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_app_notifications_user_id
  ON app_notifications(user_id);

CREATE TABLE IF NOT EXISTS app_commission_records (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES app_users(id) ON DELETE CASCADE,
  from_user TEXT NOT NULL,
  level INTEGER NOT NULL DEFAULT 1,
  basis TEXT NOT NULL,
  amount NUMERIC(18, 6) NOT NULL,
  commission NUMERIC(18, 6) NOT NULL,
  status TEXT NOT NULL DEFAULT 'pending',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS app_withdraws (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES app_users(id) ON DELETE CASCADE,
  amount NUMERIC(18, 6) NOT NULL,
  account TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'pending',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS app_agent_promo_assets (
  id BIGSERIAL PRIMARY KEY,
  agent_id BIGINT NOT NULL,
  eyebrow TEXT,
  title TEXT NOT NULL,
  text TEXT,
  asset_type TEXT NOT NULL DEFAULT 'poster',
  image_url TEXT,
  download_url TEXT,
  clicks INTEGER NOT NULL DEFAULT 0,
  downloads INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS app_agent_invite_channels (
  id BIGSERIAL PRIMARY KEY,
  agent_id BIGINT NOT NULL,
  name TEXT NOT NULL,
  source TEXT NOT NULL,
  invite_url TEXT NOT NULL,
  qr_code_url TEXT,
  clicks INTEGER NOT NULL DEFAULT 0,
  registered INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS app_mfa_settings (
  user_id BIGINT PRIMARY KEY REFERENCES app_users(id) ON DELETE CASCADE,
  enabled BOOLEAN NOT NULL DEFAULT FALSE,
  method TEXT NOT NULL DEFAULT 'totp',
  status TEXT NOT NULL DEFAULT 'inactive',
  secret_masked TEXT,
  backup_codes_created BOOLEAN NOT NULL DEFAULT FALSE,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS app_roles (
  id BIGSERIAL PRIMARY KEY,
  role_key TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  description TEXT,
  permissions JSONB NOT NULL DEFAULT '[]'::jsonb,
  editable BOOLEAN NOT NULL DEFAULT TRUE,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS app_operation_logs (
  id BIGSERIAL PRIMARY KEY,
  actor TEXT,
  action TEXT NOT NULL,
  module TEXT NOT NULL,
  ip TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_app_operation_logs_created_at
  ON app_operation_logs(created_at DESC);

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

CREATE TABLE IF NOT EXISTS app_prompt_templates (
  id BIGSERIAL PRIMARY KEY,
  title TEXT NOT NULL,
  scene_code TEXT,
  category TEXT,
  prompt TEXT NOT NULL,
  tags JSONB NOT NULL DEFAULT '[]'::jsonb,
  enabled BOOLEAN NOT NULL DEFAULT TRUE,
  version TEXT NOT NULL DEFAULT 'v1',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
