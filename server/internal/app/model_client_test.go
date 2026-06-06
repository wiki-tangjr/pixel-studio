package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

	backend := ModelBackendConfig{BaseURL: srv.URL, APIKey: "test-key", ModelCode: "test-model"}
	urls, err := CallImageModel(backend, "一只柴犬，商业摄影", 2, "1024x1024")
	if err != nil {
		t.Fatalf("expected success, got: %v", err)
	}
	if len(urls) != 2 || urls[0] != "https://cdn.example.com/a.png" {
		t.Fatalf("unexpected urls: %v", urls)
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
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"message":"quota exceeded"}}`))
	}))
	defer srv.Close()

	if _, err := CallImageModel(ModelBackendConfig{BaseURL: srv.URL, APIKey: "k"}, "p", 1, ""); err == nil {
		t.Fatal("expected error on gateway 500")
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
	out, err := CompleteTaskWithModel(task, ModelBackendConfig{BaseURL: srv.URL, APIKey: "k"})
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

func TestNormalizeImageSize(t *testing.T) {
	cases := map[string]string{"1K": "1024x1024", "2k": "2048x2048", "4K": "4096x4096", "": "1024x1024", "768x1024": "768x1024"}
	for in, want := range cases {
		if got := normalizeImageSize(in); got != want {
			t.Errorf("normalizeImageSize(%q)=%q want %q", in, got, want)
		}
	}
}
