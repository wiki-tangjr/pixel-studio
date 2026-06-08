package app

import (
	"path/filepath"
	"testing"
)

func TestBootstrapSaveLoadRoundTrip(t *testing.T) {
	t.Setenv("APP_BOOTSTRAP_FILE", filepath.Join(t.TempDir(), "bootstrap.json"))
	cfg := BootstrapConfig{
		Completed: true, StorageDriver: "postgres", AppName: "像素工坊",
		JWTSecret: "secret", EncryptionKey: "key",
		DB:    BootstrapDBConfig{Host: "db", Port: "5432", Name: "n", User: "u", Password: "p", SSLMode: "disable"},
		Admin: BootstrapAdminConfig{Email: "a@b.c", PasswordHash: "hash"},
	}
	if err := saveBootstrapConfig(cfg); err != nil {
		t.Fatalf("save failed: %v", err)
	}
	got, ok := LoadBootstrapConfig()
	if !ok || !got.Completed || got.StorageDriver != "postgres" || got.DB.Host != "db" || got.Admin.Email != "a@b.c" {
		t.Fatalf("round-trip mismatch: %+v", got)
	}
}

func TestIsSetupCompleteFromBootstrap(t *testing.T) {
	t.Setenv("APP_BOOTSTRAP_FILE", filepath.Join(t.TempDir(), "bootstrap.json"))
	// 未写 bootstrap 且无强 env → 未完成
	t.Setenv("JWT_SECRET", "")
	t.Setenv("DB_PASSWORD", "")
	if IsSetupComplete() {
		t.Fatal("fresh env without bootstrap must NOT be complete")
	}
	// 写完成的 bootstrap → 完成
	_ = saveBootstrapConfig(BootstrapConfig{Completed: true, StorageDriver: "json"})
	if !IsSetupComplete() {
		t.Fatal("completed bootstrap must be complete")
	}
}

func TestTestRedisConnectionEmpty(t *testing.T) {
	if err := testRedisConnection("", ""); err == nil {
		t.Fatal("empty redis addr must error")
	}
	if err := testRedisConnection("127.0.0.1:1", ""); err == nil {
		t.Fatal("unreachable redis must error")
	}
}
