package app

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCallImageModelSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/images/generations" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("wrong auth header: %s", r.Header.Get("Authorization"))
		}
		var body imageGenRequest
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Prompt == "" {
			t.Errorf("empty prompt forwarded")
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []map[string]string{
				{"url": "https://cdn.example.com/a.png"},
				{"url": "https://cdn.example.com/b.png"},
			},
		})
	}))
	defer srv.Close()

	backend := ModelBackendConfig{BaseURL: srv.URL, APIKey: "test-key", ModelCode: "gpt-image-1"}
	results, err := CallImageModel(backend, "一只柴犬，商业摄影", 2, "1024x1024")
	if err != nil {
		t.Fatalf("expected success, got: %v", err)
	}
	if len(results) != 2 || results[0].URL != "https://cdn.example.com/a.png" {
		t.Fatalf("unexpected results: %+v", results)
	}
}

// 网关 base_url 末尾带 /v1 时，不应拼成 /v1/v1。
func TestCallImageModelStripsDoubleV1(t *testing.T) {
	hit := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit = r.URL.Path
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": []map[string]string{{"url": "https://x/y.png"}}})
	}))
	defer srv.Close()

	backend := ModelBackendConfig{BaseURL: srv.URL + "/v1", APIKey: "k", ModelCode: "gpt-image-1"}
	if _, err := CallImageModel(backend, "p", 1, ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hit != "/v1/images/generations" {
		t.Fatalf("expected /v1/images/generations, hit %s", hit)
	}
}

func TestCallImageModelRequiresConfig(t *testing.T) {
	if _, err := CallImageModel(ModelBackendConfig{APIKey: "k"}, "p", 1, ""); err == nil {
		t.Fatal("expected error when base_url missing")
	}
	if _, err := CallImageModel(ModelBackendConfig{BaseURL: "http://x"}, "p", 1, ""); err == nil {
		t.Fatal("expected error when api_key missing")
	}
}

func TestCallImageModelGatewayError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":{"message":"No available compatible accounts"}}`))
	}))
	defer srv.Close()

	if _, err := CallImageModel(ModelBackendConfig{BaseURL: srv.URL, APIKey: "k"}, "p", 1, ""); err == nil {
		t.Fatal("expected error on gateway 503")
	}
}

func TestCompleteTaskWithModelSetsAssets(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []map[string]string{{"url": "https://cdn.example.com/out.png"}},
		})
	}))
	defer srv.Close()

	task := TaskRecord{ID: 1, TaskType: "image_generate", Prompt: "p", GenerateNum: 1, Resolution: "1024x1024"}
	out, err := CompleteTaskWithModel(task, ModelBackendConfig{BaseURL: srv.URL, APIKey: "k"}, WatermarkSettingsConfig{}, ModerationSettingsConfig{}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Status != "succeeded" {
		t.Fatalf("expected succeeded, got %s", out.Status)
	}
	if out.Metadata["output_asset_url"] != "https://cdn.example.com/out.png" {
		t.Fatalf("output asset not set: %v", out.Metadata["output_asset_url"])
	}
	if out.Metadata["execution_mode"] != "model" {
		t.Fatalf("execution_mode not model: %v", out.Metadata["execution_mode"])
	}
}

// 网关返回 base64（gpt-image 常见）时，应落盘到 APP_GENERATED_DIR 并返回 /generated 路径。
func TestCompleteTaskWithModelHandlesBase64(t *testing.T) {
	b64 := base64.StdEncoding.EncodeToString([]byte("\x89PNG\r\n\x1a\nfake-image-bytes"))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []map[string]string{{"b64_json": b64}},
		})
	}))
	defer srv.Close()

	t.Setenv("APP_GENERATED_DIR", t.TempDir())
	task := TaskRecord{ID: 7, TaskType: "image_generate", Prompt: "p", GenerateNum: 1, Resolution: "1024x1024"}
	out, err := CompleteTaskWithModel(task, ModelBackendConfig{BaseURL: srv.URL, APIKey: "k"}, WatermarkSettingsConfig{}, ModerationSettingsConfig{}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	url, _ := out.Metadata["output_asset_url"].(string)
	if !strings.HasPrefix(url, "/generated/") {
		t.Fatalf("expected saved /generated path, got %q", url)
	}
}

func TestResolveImageURLSavesDataURI(t *testing.T) {
	b64 := base64.StdEncoding.EncodeToString([]byte("\x89PNG\r\n\x1a\nfake"))
	t.Setenv("APP_GENERATED_DIR", t.TempDir())
	url, _, err := resolveImageURL(ImageResult{URL: "data:image/png;base64," + b64}, 5, 1, WatermarkSettingsConfig{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(url, "/generated/") {
		t.Fatalf("expected /generated path for data URI, got %q", url)
	}
}

func TestResolveImageURLKeepsHTTPURL(t *testing.T) {
	url, _, err := resolveImageURL(ImageResult{URL: "https://cdn.example.com/x.png"}, 1, 1, WatermarkSettingsConfig{})
	if err != nil || url != "https://cdn.example.com/x.png" {
		t.Fatalf("expected http passthrough, got %q err=%v", url, err)
	}
}

// 水印开启：生成应「干净原图进私有目录 + 公开目录为水印版」，且 clean_assets 对用户响应被脱敏剔除。
func TestCompleteTaskWithModelWatermarkSplit(t *testing.T) {
	b64 := base64.StdEncoding.EncodeToString(makeTestPNG(512, 512))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": []map[string]string{{"b64_json": b64}}})
	}))
	defer srv.Close()

	pubDir := t.TempDir()
	privDir := t.TempDir()
	t.Setenv("APP_GENERATED_DIR", pubDir)
	t.Setenv("APP_PRIVATE_GENERATED_DIR", privDir)
	wm := WatermarkSettingsConfig{Enabled: true, AILabel: "AI生成", BrandText: "像素工坊", Position: "bottom-right", Opacity: 0.85, FontSize: 28}

	task := TaskRecord{ID: 9, TaskType: "image_generate", Prompt: "p", GenerateNum: 1, Resolution: "1024x1024"}
	out, err := CompleteTaskWithModel(task, ModelBackendConfig{BaseURL: srv.URL, APIKey: "k"}, wm, ModerationSettingsConfig{}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	cleanNames, ok := out.Metadata["clean_assets"].([]string)
	if !ok || len(cleanNames) != 1 || cleanNames[0] == "" {
		t.Fatalf("clean_assets not populated: %v", out.Metadata["clean_assets"])
	}
	cleanBytes, err := os.ReadFile(filepath.Join(privDir, cleanNames[0]))
	if err != nil {
		t.Fatalf("clean original must exist in private dir: %v", err)
	}
	url, _ := out.Metadata["output_asset_url"].(string)
	pubBytes, err := os.ReadFile(filepath.Join(pubDir, strings.TrimPrefix(url, "/generated/")))
	if err != nil {
		t.Fatalf("public watermarked file must exist: %v", err)
	}
	if bytes.Equal(pubBytes, cleanBytes) {
		t.Fatal("public file must be watermarked (differ from clean original)")
	}
	if _, exists := sanitizeTaskForUser(out).Metadata["clean_assets"]; exists {
		t.Fatal("clean_assets must be stripped from user-facing response")
	}
}

func TestCallImageEditSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/images/edits" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			t.Errorf("expected multipart, got %s", r.Header.Get("Content-Type"))
		}
		_ = r.ParseMultipartForm(8 << 20)
		if r.FormValue("prompt") == "" {
			t.Errorf("missing prompt field")
		}
		if _, _, err := r.FormFile("image"); err != nil {
			t.Errorf("missing image file: %v", err)
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []map[string]string{{"b64_json": base64.StdEncoding.EncodeToString([]byte("\x89PNGfake"))}},
		})
	}))
	defer srv.Close()
	res, err := CallImageEdit(ModelBackendConfig{BaseURL: srv.URL, APIKey: "k", ModelCode: "gpt-image-2"}, "换背景", []byte("fakepng"), "in.png", 1, "1024x1024")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 1 || res[0].B64JSON == "" {
		t.Fatalf("unexpected results: %+v", res)
	}
}

func TestCompleteTaskWithModelEditPath(t *testing.T) {
	up := t.TempDir()
	_ = os.WriteFile(filepath.Join(up, "in.png"), []byte("\x89PNGfakeinput"), 0o644)
	t.Setenv("APP_UPLOAD_DIR", up)
	t.Setenv("APP_GENERATED_DIR", t.TempDir())
	editsHit := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/images/edits" {
			editsHit = true
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []map[string]string{{"b64_json": base64.StdEncoding.EncodeToString([]byte("\x89PNGout"))}},
		})
	}))
	defer srv.Close()
	task := TaskRecord{ID: 8, TaskType: "image_to_image", Prompt: "换背景", GenerateNum: 1, Resolution: "1024x1024", Metadata: map[string]interface{}{"input_asset_url": "/uploads/in.png"}}
	out, err := CompleteTaskWithModel(task, ModelBackendConfig{BaseURL: srv.URL, APIKey: "k"}, WatermarkSettingsConfig{}, ModerationSettingsConfig{}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !editsHit {
		t.Fatalf("expected edits endpoint to be used for image_to_image")
	}
	if out.Status != "succeeded" {
		t.Fatalf("expected succeeded")
	}
	if url, _ := out.Metadata["output_asset_url"].(string); !strings.HasPrefix(url, "/generated/") {
		t.Fatalf("expected saved /generated path, got %q", url)
	}
}

func TestCanUseRealModel(t *testing.T) {
	if !canUseRealModel(TaskRecord{TaskType: "image_generate"}) {
		t.Fatal("image_generate should use real model")
	}
	if canUseRealModel(TaskRecord{TaskType: "image_to_image"}) {
		t.Fatal("img2img without input should stay sandbox")
	}
	if !canUseRealModel(TaskRecord{TaskType: "image_to_image", Metadata: map[string]interface{}{"input_asset_url": "/uploads/x.png"}}) {
		t.Fatal("img2img with input should use real model")
	}
	if canUseRealModel(TaskRecord{TaskType: "image_upscale"}) {
		t.Fatal("upscale should stay sandbox (no real endpoint)")
	}
	if !canUseRealModel(TaskRecord{TaskType: "video_generate"}) {
		t.Fatal("video_generate should be able to use real model (gateway gated separately by config)")
	}
}

func TestCallTextModelSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"choices": []map[string]interface{}{{"message": map[string]string{"content": "你好世界"}}},
		})
	}))
	defer srv.Close()
	out, err := CallTextModel(ModelBackendConfig{BaseURL: srv.URL, APIKey: "k", ModelCode: "gpt-5.5"}, "sys", "写句话")
	if err != nil || out != "你好世界" {
		t.Fatalf("got %q err %v", out, err)
	}
}

func TestCompleteTaskWithTextPlain(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"choices": []map[string]interface{}{{"message": map[string]string{"content": "这是生成的文案"}}},
		})
	}))
	defer srv.Close()
	task := TaskRecord{ID: 10, TaskType: "text_generate", Prompt: "写文案", Metadata: map[string]interface{}{}}
	out, err := CompleteTaskWithModel(task, ModelBackendConfig{BaseURL: srv.URL, APIKey: "k"}, WatermarkSettingsConfig{}, ModerationSettingsConfig{}, nil)
	if err != nil {
		t.Fatalf("err %v", err)
	}
	if out.Status != "succeeded" || out.Metadata["result_text"] != "这是生成的文案" {
		t.Fatalf("unexpected: %s %v", out.Status, out.Metadata["result_text"])
	}
}

func TestCompleteTaskWithTextWeb(t *testing.T) {
	t.Setenv("APP_GENERATED_DIR", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"choices": []map[string]interface{}{{"message": map[string]string{"content": "```html\n<html><body>hi</body></html>\n```"}}},
		})
	}))
	defer srv.Close()
	task := TaskRecord{ID: 9, TaskType: "web_generate", Prompt: "做个落地页", Metadata: map[string]interface{}{}}
	out, err := CompleteTaskWithModel(task, ModelBackendConfig{BaseURL: srv.URL, APIKey: "k"}, WatermarkSettingsConfig{}, ModerationSettingsConfig{}, nil)
	if err != nil {
		t.Fatalf("err %v", err)
	}
	url, _ := out.Metadata["output_asset_url"].(string)
	if !strings.HasPrefix(url, "/generated/") || !strings.HasSuffix(url, ".html") {
		t.Fatalf("web url %q", url)
	}
	if html, _ := out.Metadata["result_html"].(string); strings.Contains(html, "```") {
		t.Fatalf("code fence not stripped: %q", html)
	}
}

func TestNormalizeImageSize(t *testing.T) {
	cases := map[string]string{"1K": "1024x1024", "2k": "2048x2048", "4K": "4096x4096", "": "1024x1024", "768x1024": "768x1024"}
	for in, want := range cases {
		if got := normalizeImageSize(in); got != want {
			t.Errorf("normalizeImageSize(%q)=%q want %q", in, got, want)
		}
	}
}
