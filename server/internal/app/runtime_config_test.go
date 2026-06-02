package app

import (
	"strings"
	"testing"
)

func TestValidateRuntimeConfigBlocksJSONStorageInRelease(t *testing.T) {
	t.Setenv("APP_ENV", "staging")
	t.Setenv("APP_STORAGE_DRIVER", "json")
	t.Setenv("APP_E2E_RATE_LIMIT_BYPASS", "false")

	err := ValidateRuntimeConfig()
	if err == nil || !strings.Contains(err.Error(), "APP_STORAGE_DRIVER") {
		t.Fatalf("expected APP_STORAGE_DRIVER release error, got %v", err)
	}
}

func TestValidateRuntimeConfigBlocksE2EBypassInRelease(t *testing.T) {
	t.Setenv("APP_ENV", "staging")
	t.Setenv("APP_STORAGE_DRIVER", "postgres")
	t.Setenv("APP_E2E_RATE_LIMIT_BYPASS", "true")

	err := ValidateRuntimeConfig()
	if err == nil || !strings.Contains(err.Error(), "APP_E2E_RATE_LIMIT_BYPASS") {
		t.Fatalf("expected APP_E2E_RATE_LIMIT_BYPASS release error, got %v", err)
	}
}

func TestValidateRuntimeConfigAllowsLocalJSONWithE2EBypass(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("APP_STORAGE_DRIVER", "json")
	t.Setenv("APP_E2E_RATE_LIMIT_BYPASS", "true")

	if err := ValidateRuntimeConfig(); err != nil {
		t.Fatalf("expected local json/e2e config to pass, got %v", err)
	}
}
