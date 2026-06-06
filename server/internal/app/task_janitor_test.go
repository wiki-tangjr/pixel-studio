package app

import (
	"testing"
	"time"
)

func TestHasRealBackendURL(t *testing.T) {
	cases := map[string]bool{
		"":                          false,
		"local-preview://text":      false,
		"local-preview://image":     false,
		"https://api.example.com/v1": true,
		"http://127.0.0.1:18080/v1": true,
	}
	for url, want := range cases {
		if got := hasRealBackendURL(url); got != want {
			t.Errorf("hasRealBackendURL(%q)=%v want %v", url, got, want)
		}
	}
}

func TestMetadataTimeValue(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	if got, ok := metadataTimeValue(now); !ok || !got.Equal(now) {
		t.Errorf("time.Time passthrough failed: %v ok=%v", got, ok)
	}
	if got, ok := metadataTimeValue(now.Format(time.RFC3339)); !ok || !got.Equal(now) {
		t.Errorf("RFC3339 parse failed: %v ok=%v", got, ok)
	}
	if _, ok := metadataTimeValue(""); ok {
		t.Error("empty string should not parse")
	}
	if _, ok := metadataTimeValue("not-a-time"); ok {
		t.Error("garbage should not parse")
	}
	if _, ok := metadataTimeValue(nil); ok {
		t.Error("nil should not parse")
	}
}

func TestTaskProcessingStart(t *testing.T) {
	created := time.Now().Add(-time.Hour).Truncate(time.Second)
	started := time.Now().Add(-10 * time.Minute).Truncate(time.Second)

	// 有 processing_started_at 时优先用它
	task := TaskRecord{CreatedAt: created, Metadata: map[string]interface{}{"processing_started_at": started}}
	if got := taskProcessingStart(task); !got.Equal(started) {
		t.Errorf("expected processing_started_at %v, got %v", started, got)
	}

	// 缺失时回退到 CreatedAt
	task2 := TaskRecord{CreatedAt: created, Metadata: map[string]interface{}{}}
	if got := taskProcessingStart(task2); !got.Equal(created) {
		t.Errorf("expected CreatedAt fallback %v, got %v", created, got)
	}
}

func TestStuckTaskTimeoutDefaults(t *testing.T) {
	t.Setenv("TASK_STUCK_TIMEOUT_SECONDS", "")
	if got := StuckTaskTimeout(); got != 900*time.Second {
		t.Errorf("default stuck timeout = %v, want 900s", got)
	}
	t.Setenv("TASK_STUCK_TIMEOUT_SECONDS", "120")
	if got := StuckTaskTimeout(); got != 120*time.Second {
		t.Errorf("env stuck timeout = %v, want 120s", got)
	}
	t.Setenv("TASK_JANITOR_INTERVAL_SECONDS", "")
	if got := JanitorInterval(); got != 120*time.Second {
		t.Errorf("default janitor interval = %v, want 120s", got)
	}
}

func TestResolveTaskBackendPlaceholderFallback(t *testing.T) {
	t.Setenv("MODEL_SERVICE_ENABLED", "true")
	t.Setenv("SUB2API_TEXT_MODEL", "gpt-5.5")
	config := PublicSiteConfig{
		ModelRouting: ModelRoutingConfig{
			Strategy: "weighted",
			Backends: []ModelBackendConfig{
				{ID: "text-assist-node", Capability: "text_assist", BaseURL: "local-preview://text", ModelCode: "gpt-4.1", Enabled: true, Weight: 100},
				{ID: "image-primary-node", Capability: "image_generate", BaseURL: "local-preview://image", ModelCode: "gpt-image-1", Enabled: true, Weight: 80},
			},
		},
	}
	config.OperationsSettings.Sub2API.TextBaseURL = "https://api.example.com/v1"
	config.OperationsSettings.Sub2API.ImageBaseURL = "https://img.example.com/v1"
	config.OperationsSettings.Sub2API.APIKey = "sk-test"

	backend, realModel, err := resolveTaskBackend(config, "text_generate")
	if err != nil {
		t.Fatalf("resolveTaskBackend text err: %v", err)
	}
	if backend.BaseURL != "https://api.example.com/v1" {
		t.Errorf("text base not normalized: %q", backend.BaseURL)
	}
	if backend.ModelCode != "gpt-5.5" {
		t.Errorf("text model not overridden by env: %q", backend.ModelCode)
	}
	if backend.APIKey != "sk-test" {
		t.Errorf("api key not filled: %q", backend.APIKey)
	}
	if !realModel {
		t.Error("realModel should be true after placeholder fallback to real URL")
	}

	// web_generate 也走 text 节点
	webBackend, _, err := resolveTaskBackend(config, "web_generate")
	if err != nil || webBackend.BaseURL != "https://api.example.com/v1" {
		t.Errorf("web_generate should use text node: url=%q err=%v", webBackend.BaseURL, err)
	}

	// 图像任务走图像节点
	imgBackend, _, err := resolveTaskBackend(config, "image_generate")
	if err != nil {
		t.Fatalf("resolveTaskBackend image err: %v", err)
	}
	if imgBackend.BaseURL != "https://img.example.com/v1" {
		t.Errorf("image base not normalized: %q", imgBackend.BaseURL)
	}
}

func TestResolveTaskBackendRealConfigKept(t *testing.T) {
	t.Setenv("MODEL_SERVICE_ENABLED", "true")
	t.Setenv("SUB2API_TEXT_MODEL", "gpt-5.5")
	config := PublicSiteConfig{
		ModelRouting: ModelRoutingConfig{
			Strategy: "weighted",
			Backends: []ModelBackendConfig{
				// 已在后台配置真实地址与模型，不应被 env 覆盖
				{ID: "text-assist-node", Capability: "text_assist", BaseURL: "https://real.gw/v1", ModelCode: "claude-x", APIKey: "sk-real", Enabled: true, Weight: 100},
			},
		},
	}
	config.OperationsSettings.Sub2API.TextBaseURL = "https://api.example.com/v1"
	config.OperationsSettings.Sub2API.APIKey = "sk-default"

	backend, realModel, err := resolveTaskBackend(config, "text_generate")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if backend.BaseURL != "https://real.gw/v1" {
		t.Errorf("configured URL should be kept, got %q", backend.BaseURL)
	}
	if backend.ModelCode != "claude-x" {
		t.Errorf("configured model should be kept (env must not override real config), got %q", backend.ModelCode)
	}
	if backend.APIKey != "sk-real" {
		t.Errorf("configured key should be kept, got %q", backend.APIKey)
	}
	if !realModel {
		t.Error("realModel should be true for configured real URL")
	}
}

func TestResolveTaskBackendDisabledWhenNoRealURL(t *testing.T) {
	t.Setenv("MODEL_SERVICE_ENABLED", "true")
	t.Setenv("SUB2API_TEXT_MODEL", "")
	config := PublicSiteConfig{
		ModelRouting: ModelRoutingConfig{
			Strategy: "weighted",
			Backends: []ModelBackendConfig{
				{ID: "text-assist-node", Capability: "text_assist", BaseURL: "local-preview://text", ModelCode: "gpt-4.1", Enabled: true, Weight: 100},
			},
		},
	}
	// Sub2API 文本地址也为空 → 无法解析真实地址 → 应回退沙箱（realModel=false）
	config.OperationsSettings.Sub2API.TextBaseURL = ""

	backend, realModel, err := resolveTaskBackend(config, "text_generate")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if realModel {
		t.Errorf("realModel should be false when no real URL resolvable; backend.BaseURL=%q", backend.BaseURL)
	}
}
