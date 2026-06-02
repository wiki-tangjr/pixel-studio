-- Preproduction state guards for UAT-ready core business flows.
-- These constraints keep orders, tasks, callbacks and UAT archives inside
-- the V1 state machines while remaining safe for existing rows via NOT VALID.

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'app_tasks_status_check') THEN
    ALTER TABLE app_tasks
      ADD CONSTRAINT app_tasks_status_check
      CHECK (status IN ('pending', 'queued', 'processing', 'retrying', 'succeeded', 'failed', 'canceled'))
      NOT VALID;
  END IF;
END $$;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'app_wallets_balance_nonnegative_check') THEN
    ALTER TABLE app_wallets
      ADD CONSTRAINT app_wallets_balance_nonnegative_check
      CHECK (balance >= 0 AND frozen_balance >= 0)
      NOT VALID;
  END IF;
END $$;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'app_recharge_orders_amount_positive_check') THEN
    ALTER TABLE app_recharge_orders
      ADD CONSTRAINT app_recharge_orders_amount_positive_check
      CHECK (amount > 0 AND credits >= 0)
      NOT VALID;
  END IF;
END $$;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'app_payment_callbacks_status_check') THEN
    ALTER TABLE app_payment_callbacks
      ADD CONSTRAINT app_payment_callbacks_status_check
      CHECK (status IN ('verified', 'blocked', 'failed', 'invalid', 'pending'))
      NOT VALID;
  END IF;
END $$;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'app_payment_callbacks_mode_check') THEN
    ALTER TABLE app_payment_callbacks
      ADD CONSTRAINT app_payment_callbacks_mode_check
      CHECK (mode IN ('sandbox', 'sandbox-only', 'test', 'production'))
      NOT VALID;
  END IF;
END $$;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'app_external_service_tests_status_check') THEN
    ALTER TABLE app_external_service_tests
      ADD CONSTRAINT app_external_service_tests_status_check
      CHECK (status IN ('ready', 'warning', 'blocked', 'missing', 'optional', 'failed'))
      NOT VALID;
  END IF;
END $$;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'app_model_calls_status_check') THEN
    ALTER TABLE app_model_calls
      ADD CONSTRAINT app_model_calls_status_check
      CHECK (status IN ('succeeded', 'failed', 'warning', 'blocked'))
      NOT VALID;
  END IF;
END $$;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'app_model_calls_mode_check') THEN
    ALTER TABLE app_model_calls
      ADD CONSTRAINT app_model_calls_mode_check
      CHECK (mode IN ('sandbox', 'test', 'production', 'no-production-call'))
      NOT VALID;
  END IF;
END $$;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'app_notifications_status_check') THEN
    ALTER TABLE app_notifications
      ADD CONSTRAINT app_notifications_status_check
      CHECK (status IN ('queued', 'sent', 'warning', 'failed', 'read', 'unread'))
      NOT VALID;
  END IF;
END $$;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'app_uat_runs_status_check') THEN
    ALTER TABLE app_uat_runs
      ADD CONSTRAINT app_uat_runs_status_check
      CHECK (status IN ('created', 'queued', 'processing', 'retrying', 'succeeded', 'failed', 'canceled', 'cleaned', 'ready'))
      NOT VALID;
  END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_app_model_calls_status_created_at
  ON app_model_calls(status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_app_notifications_status_created_at
  ON app_notifications(status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_app_uat_runs_actor_created_at
  ON app_uat_runs(actor, created_at DESC);
