package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestIsVideoTaskType(t *testing.T) {
	if !isVideoTaskType("video_generate") {
		t.Fatal("video_generate should be a video task type")
	}
	if isVideoTaskType("image_generate") {
		t.Fatal("image_generate is not a video task type")
	}
}

// 网关在提交响应里同步直出 URL（不需要轮询）。
func TestCallVideoModelDirectURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/videos" || r.Method != http.MethodPost {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"url": "https://cdn.example.com/v.mp4"})
	}))
	defer srv.Close()

	url, err := CallVideoModel(ModelBackendConfig{BaseURL: srv.URL, APIKey: "k", ModelCode: "sora-2", TimeoutSeconds: 30}, TaskRecord{ID: 1, Prompt: "一只猫在跑", Resolution: "1k"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if url != "https://cdn.example.com/v.mp4" {
		t.Fatalf("expected direct url, got %q", url)
	}
}

// 异步任务：提交返回 id，轮询到 completed 带 url。
func TestCallVideoModelPollThenURL(t *testing.T) {
	t.Setenv("VIDEO_POLL_INTERVAL_SECONDS", "1")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/v1/videos" && r.Method == http.MethodPost:
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"id": "vid_1", "status": "queued"})
		case r.URL.Path == "/v1/videos/vid_1" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"id": "vid_1", "status": "completed", "url": "https://cdn.example.com/done.mp4"})
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	url, err := CallVideoModel(ModelBackendConfig{BaseURL: srv.URL, APIKey: "k", ModelCode: "sora-2", TimeoutSeconds: 30}, TaskRecord{ID: 2, Prompt: "海边日落"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if url != "https://cdn.example.com/done.mp4" {
		t.Fatalf("expected polled url, got %q", url)
	}
}

// 异步任务：完成态不带 url，需下载 /content 落盘。
func TestCallVideoModelPollThenContent(t *testing.T) {
	t.Setenv("VIDEO_POLL_INTERVAL_SECONDS", "1")
	t.Setenv("APP_GENERATED_DIR", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/v1/videos" && r.Method == http.MethodPost:
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"id": "vid_2", "status": "in_progress"})
		case r.URL.Path == "/v1/videos/vid_2" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"id": "vid_2", "status": "completed"})
		case r.URL.Path == "/v1/videos/vid_2/content" && r.Method == http.MethodGet:
			w.Header().Set("Content-Type", "video/mp4")
			_, _ = w.Write([]byte("FAKE-MP4-BYTES"))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	url, err := CallVideoModel(ModelBackendConfig{BaseURL: srv.URL, APIKey: "k", ModelCode: "sora-2", TimeoutSeconds: 30}, TaskRecord{ID: 3, Prompt: "城市夜景"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !strings.HasPrefix(url, "/generated/video-") || !strings.HasSuffix(url, ".mp4") {
		t.Fatalf("expected saved /generated mp4, got %q", url)
	}
}

func TestCallVideoModelFailure(t *testing.T) {
	t.Setenv("VIDEO_POLL_INTERVAL_SECONDS", "1")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/v1/videos" && r.Method == http.MethodPost:
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"id": "vid_3", "status": "queued"})
		case r.URL.Path == "/v1/videos/vid_3":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"id": "vid_3", "status": "failed", "error": map[string]string{"message": "内容违规"}})
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	_, err := CallVideoModel(ModelBackendConfig{BaseURL: srv.URL, APIKey: "k", ModelCode: "sora-2", TimeoutSeconds: 30}, TaskRecord{ID: 4, Prompt: "x"})
	if err == nil || !strings.Contains(err.Error(), "内容违规") {
		t.Fatalf("expected failure error with gateway message, got %v", err)
	}
}

// 轮询遇到持续永久错误（如 404/401）时应快速失败并透出原因，而非空转到超时。
func TestCallVideoModelPollFailFast(t *testing.T) {
	t.Setenv("VIDEO_POLL_INTERVAL_SECONDS", "1")
	t.Setenv("VIDEO_POLL_MAX_FAILURES", "3")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/videos" && r.Method == http.MethodPost {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"id": "vid_x", "status": "queued"})
			return
		}
		w.WriteHeader(http.StatusNotFound) // 状态轮询一直 404（任务不存在/协议不兼容）
		_, _ = w.Write([]byte(`{"error":"not found"}`))
	}))
	defer srv.Close()

	start := time.Now()
	_, err := CallVideoModel(ModelBackendConfig{BaseURL: srv.URL, APIKey: "k", ModelCode: "sora-2", TimeoutSeconds: 600}, TaskRecord{ID: 9, Prompt: "x"})
	if err == nil || !strings.Contains(err.Error(), "连续") {
		t.Fatalf("expected fail-fast error mentioning consecutive failures, got %v", err)
	}
	if elapsed := time.Since(start); elapsed > 30*time.Second {
		t.Fatalf("should fail fast (~3s), took %v", elapsed)
	}
}

// 视频路由：占位时回退 Sub2API.VideoBaseURL；配置 VideoModels 后端时优先使用。
func TestResolveTaskBackendVideo(t *testing.T) {
	t.Setenv("MODEL_SERVICE_ENABLED", "true")
	t.Setenv("SUB2API_VIDEO_MODEL", "sora-2")
	config := PublicSiteConfig{
		ModelRouting: ModelRoutingConfig{
			Strategy: "weighted",
			Backends: []ModelBackendConfig{
				{ID: "video-primary-node", Capability: "video_generate", BaseURL: "local-preview://video", ModelCode: "placeholder", Enabled: true, Weight: 60},
			},
		},
	}
	config.OperationsSettings.Sub2API.VideoBaseURL = "https://video.example.com/v1"
	config.OperationsSettings.Sub2API.APIKey = "sk-test"

	backend, realModel, err := resolveTaskBackend(config, "video_generate")
	if err != nil {
		t.Fatalf("resolve video err: %v", err)
	}
	if backend.BaseURL != "https://video.example.com/v1" {
		t.Errorf("video base not fell back: %q", backend.BaseURL)
	}
	if backend.ModelCode != "sora-2" {
		t.Errorf("video model not overridden by env: %q", backend.ModelCode)
	}
	if backend.APIKey != "sk-test" {
		t.Errorf("api key not filled: %q", backend.APIKey)
	}
	if !realModel {
		t.Error("realModel should be true after fallback to real video URL")
	}

	// 配置中心 VideoModels 后端优先于路由节点。
	config.OperationsSettings.VideoModels = VideoModelSettingsConfig{
		Enabled: true,
		Backends: []ModelBackendConfig{
			{ID: "ops-video", Capability: "video_generate", BaseURL: "https://ops-video.example.com/v1", ModelCode: "kling", APIKey: "sk-ops", Enabled: true, Weight: 99},
		},
	}
	opsBackend, opsReal, err := resolveTaskBackend(config, "video_generate")
	if err != nil {
		t.Fatalf("resolve ops video err: %v", err)
	}
	if opsBackend.BaseURL != "https://ops-video.example.com/v1" || opsBackend.ModelCode != "kling" {
		t.Errorf("VideoModels backend should be preferred, got url=%q model=%q", opsBackend.BaseURL, opsBackend.ModelCode)
	}
	if !opsReal {
		t.Error("ops video backend should enable real model")
	}
}

// 未配置真实视频网关时应回退沙箱（realModel=false）。
func TestResolveTaskBackendVideoSandboxFallback(t *testing.T) {
	t.Setenv("MODEL_SERVICE_ENABLED", "true")
	t.Setenv("SUB2API_VIDEO_MODEL", "")
	config := PublicSiteConfig{
		ModelRouting: ModelRoutingConfig{
			Strategy: "weighted",
			Backends: []ModelBackendConfig{
				{ID: "video-primary-node", Capability: "video_generate", BaseURL: "local-preview://video", ModelCode: "placeholder", Enabled: true, Weight: 60},
			},
		},
	}
	// Sub2API.VideoBaseURL 为空 → 仍是占位 → 不启用真实模型。
	_, realModel, err := resolveTaskBackend(config, "video_generate")
	if err != nil {
		t.Fatalf("resolve video err: %v", err)
	}
	if realModel {
		t.Error("video should fall back to sandbox when no real gateway is configured")
	}
}
