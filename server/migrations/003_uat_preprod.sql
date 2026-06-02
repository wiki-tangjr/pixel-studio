-- UAT/preproduction hardening for task persistence, reports and future split tables.

ALTER TABLE app_tasks
  ADD COLUMN IF NOT EXISTS user_id BIGINT NOT NULL DEFAULT 0;

ALTER TABLE app_tasks
  ADD COLUMN IF NOT EXISTS metadata JSONB NOT NULL DEFAULT '{}'::jsonb;

CREATE INDEX IF NOT EXISTS idx_app_tasks_user_id ON app_tasks(user_id);
CREATE INDEX IF NOT EXISTS idx_app_tasks_status_created_at ON app_tasks(status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_app_runtime_documents_updated_at ON app_runtime_documents(updated_at DESC);

ALTER TABLE app_recharge_orders
  ADD COLUMN IF NOT EXISTS metadata JSONB NOT NULL DEFAULT '{}'::jsonb;

CREATE INDEX IF NOT EXISTS idx_app_payment_callbacks_signature_verified
  ON app_payment_callbacks ((metadata->>'signature_verified'))
  WHERE verified = TRUE;

CREATE TABLE IF NOT EXISTS app_uat_runs (
  id BIGSERIAL PRIMARY KEY,
  run_id TEXT UNIQUE NOT NULL,
  status TEXT NOT NULL DEFAULT 'created',
  summary JSONB NOT NULL DEFAULT '{}'::jsonb,
  report JSONB NOT NULL DEFAULT '{}'::jsonb,
  actor TEXT,
  ip TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  cleaned_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_app_uat_runs_created_at ON app_uat_runs(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_app_uat_runs_status_created_at ON app_uat_runs(status, created_at DESC);
