package app

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func newAuditAuthRouter(t *testing.T) (*gin.Engine, *BusinessStateStore) {
	t.Helper()
	t.Setenv("APP_ENV", "test")
	t.Setenv("APP_STORAGE_DRIVER", "json")
	t.Setenv("APP_RUNTIME_STATE_FILE", filepath.Join(t.TempDir(), "runtime_state.test.json"))
	t.Setenv("AUTH_LOCAL_DEV_ENABLED", "false")
	t.Setenv("APP_CONFIG_FILE", filepath.Join(t.TempDir(), "site_config.test.json"))
	gin.SetMode(gin.TestMode)
	store := NewRuntimeStateStore()
	business := NewBusinessStateStore(store)
	configStore := NewConfigStore()
	// 人机验证默认关闭（开箱即用）；本用例显式开启以校验「开启后必须通过人机验证」这一机制。
	opsSettings := DefaultOperationsSettingsConfig()
	opsSettings.Auth.HumanVerificationEnabled = true
	if _, err := configStore.SaveOperationsSettingsConfig(opsSettings); err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	RegisterAuthRoutes(r, configStore, business)
	return r, business
}

func issueCaptchaForTest(r *gin.Engine, t *testing.T) string {
	t.Helper()
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/auth/captcha/config", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("captcha config failed: %d %s", w.Code, w.Body.String())
	}
	var cfg struct {
		Data struct {
			ChallengeID string `json:"challenge_id"`
			Prompt      string `json:"prompt"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &cfg); err != nil {
		t.Fatal(err)
	}
	answer := solveMathPrompt(cfg.Data.Prompt)
	body, _ := json.Marshal(map[string]string{"challenge_id": cfg.Data.ChallengeID, "answer": answer})
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/auth/captcha/verify", bytes.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("captcha verify failed: %d %s", w.Code, w.Body.String())
	}
	var verified struct {
		Data struct {
			Token string `json:"captcha_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &verified)
	if verified.Data.Token == "" {
		t.Fatal("captcha token missing")
	}
	return verified.Data.Token
}

func solveMathPrompt(prompt string) string {
	parts := strings.Fields(strings.ReplaceAll(prompt, "?", ""))
	if len(parts) >= 3 {
		a, _ := strconv.Atoi(parts[0])
		b, _ := strconv.Atoi(parts[2])
		return strconv.Itoa(a + b)
	}
	return "0"
}

func TestAuthRequiresRealCaptchaAndRejectsDisabledUsers(t *testing.T) {
	r, business := newAuditAuthRouter(t)

	plain := "password123"
	hash, _ := hashPassword(plain)
	user, err := business.CreateAuthUser("audit@example.com", "", hash, "审计用户")
	if err != nil {
		t.Fatal(err)
	}

	loginBody, _ := json.Marshal(map[string]string{"email": user.Email, "password": plain})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/auth/login/email", bytes.NewReader(loginBody)))
	if w.Code != http.StatusForbidden {
		t.Fatalf("login without captcha must be forbidden, got %d %s", w.Code, w.Body.String())
	}

	token := issueCaptchaForTest(r, t)
	loginBody, _ = json.Marshal(map[string]string{"email": user.Email, "password": plain, "captcha_token": token})
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/auth/login/email", bytes.NewReader(loginBody)))
	if w.Code != http.StatusOK {
		t.Fatalf("login with captcha failed: %d %s", w.Code, w.Body.String())
	}

	_ = business.stateStore.Update(func(state *RuntimeState) {
		for i := range state.AuthUsers {
			if state.AuthUsers[i].ID == user.ID {
				state.AuthUsers[i].Status = "disabled"
			}
		}
	})
	token = issueCaptchaForTest(r, t)
	loginBody, _ = json.Marshal(map[string]string{"email": user.Email, "password": plain, "captcha_token": token})
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/auth/login/email", bytes.NewReader(loginBody)))
	if w.Code != http.StatusForbidden {
		t.Fatalf("disabled user login must be forbidden, got %d %s", w.Code, w.Body.String())
	}
}

func TestAuthTokenVersionRevokesExistingToken(t *testing.T) {
	_, business := newAuditAuthRouter(t)
	hash, _ := hashPassword("password123")
	user, _ := business.CreateAuthUser("revoke@example.com", "", hash, "撤销用户")
	result := userLoginResult(user)

	claims, ok := AuthClaimsFromToken(result.AccessToken)
	if !ok || claims.UserID != user.ID {
		t.Fatal("issued token should parse")
	}
	if !business.IncrementAuthTokenVersion(user.ID) {
		t.Fatal("token version should be incremented")
	}
	current, _ := business.FindAuthUserByID(user.ID)
	if current.TokenVersion == claims.TokenVersion {
		t.Fatal("token version did not change")
	}
}

func TestForgotAndResetPasswordChangesPassword(t *testing.T) {
	r, business := newAuditAuthRouter(t)
	hash, _ := hashPassword("old-password")
	user, _ := business.CreateAuthUser("reset@example.com", "", hash, "重置用户")
	token := issueCaptchaForTest(r, t)
	body, _ := json.Marshal(map[string]string{"email": user.Email, "captcha_token": token})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/auth/forgot-password", bytes.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("forgot failed: %d %s", w.Code, w.Body.String())
	}
	var forgot struct {
		Data struct {
			ResetToken string `json:"reset_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &forgot)
	if forgot.Data.ResetToken == "" {
		t.Fatal("test env should expose reset_token")
	}

	token = issueCaptchaForTest(r, t)
	body, _ = json.Marshal(map[string]string{"email": user.Email, "token": forgot.Data.ResetToken, "password": "new-password", "captcha_token": token})
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/auth/reset-password", bytes.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("reset failed: %d %s", w.Code, w.Body.String())
	}
	updated, _ := business.FindAuthUserByID(user.ID)
	if !verifyPassword(updated.PasswordHash, "new-password") {
		t.Fatal("password should be changed")
	}
}

func TestMediaUploadRejectsExtensionSpoofing(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("APP_STORAGE_DRIVER", "json")
	t.Setenv("APP_RUNTIME_STATE_FILE", filepath.Join(t.TempDir(), "runtime_state.test.json"))
	t.Setenv("APP_UPLOAD_DIR", t.TempDir())
	t.Setenv("AUTH_LOCAL_DEV_ENABLED", "false")

	stateStore := NewRuntimeStateStore()
	business := NewBusinessStateStore(stateStore)
	hash, _ := hashPassword("password123")
	user, _ := business.CreateAuthUser("upload@example.com", "", hash, "上传用户")
	login := userLoginResult(user)

	r := gin.New()
	RegisterMediaRoutes(r, NewConfigStore(), business)

	var bad bytes.Buffer
	writer := multipart.NewWriter(&bad)
	part, _ := writer.CreateFormFile("file", "evil.png")
	_, _ = part.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`))
	_ = writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/media/upload", &bad)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+login.AccessToken)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("spoofed svg must be rejected, got %d %s", w.Code, w.Body.String())
	}

	var good bytes.Buffer
	writer = multipart.NewWriter(&good)
	part, _ = writer.CreateFormFile("file", "ok.png")
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	var pngBytes bytes.Buffer
	_ = png.Encode(&pngBytes, img)
	_, _ = part.Write(pngBytes.Bytes())
	_ = writer.Close()
	req = httptest.NewRequest(http.MethodPost, "/api/media/upload", &good)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+login.AccessToken)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("real png should upload, got %d %s", w.Code, w.Body.String())
	}
}

func TestAdminAgentReviewSupportsPUTAndPOST(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("APP_STORAGE_DRIVER", "json")
	t.Setenv("APP_RUNTIME_STATE_FILE", filepath.Join(t.TempDir(), "runtime_state.test.json"))
	t.Setenv("AUTH_LOCAL_DEV_ENABLED", "false")
	stateStore := NewRuntimeStateStore()
	business := NewBusinessStateStore(stateStore)
	hash, _ := hashPassword("password123")
	admin := AuthUserRecord{ID: 88, Email: "admin-review@example.com", PasswordHash: hash, Nickname: "管理员", Roles: []string{"admin"}, Status: "active"}
	_ = stateStore.Update(func(state *RuntimeState) {
		state.AuthUsers = append(state.AuthUsers, admin)
	})
	app := business.CreateAgentApplication(2, CreateAgentApplicationRequest{BrandName: "代理申请", Industry: "ecommerce"})
	login := userLoginResult(admin)

	r := gin.New()
	RegisterAdminOpsRoutes(r, NewConfigStore(), stateStore, NewTaskStore(stateStore))
	body, _ := json.Marshal(map[string]string{"status": "approved", "review_note": "ok"})
	for _, method := range []string{http.MethodPut, http.MethodPost} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/api/admin/agent-applications/"+strconv.FormatInt(app.ID, 10)+"/review", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+login.AccessToken)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("%s review should pass, got %d %s", method, w.Code, w.Body.String())
		}
	}
}
