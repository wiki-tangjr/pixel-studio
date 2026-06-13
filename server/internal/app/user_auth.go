package app

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// 真实鉴权基础设施：密码哈希(bcrypt) + 自包含签名 token(HMAC-SHA256，无需引入外部 JWT 依赖)。
// 设计目标：生产可用、可验证、与现有 dev 静态 token 向后兼容。

// ErrAccountExists 表示邮箱/手机号已被注册。
var ErrAccountExists = errors.New("account already exists")

// releaseFallbackSecret 仅在 release 环境且 JWT_SECRET 异常缺失时使用：进程级随机密钥（每次启动不同），
// 用于 fail-closed —— 绝不回退到公开硬编码常量，使任何用该常量伪造的 token 验签失败。
var (
	relSecretOnce sync.Once
	relSecret     string
)

func releaseFallbackSecret() string {
	relSecretOnce.Do(func() {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err == nil {
			relSecret = "rel-fallback-" + hex.EncodeToString(b)
		}
	})
	return relSecret
}

// authSigningSecret 返回 token 签名密钥。release 环境由 ValidateRuntimeConfig 强制要求强 JWT_SECRET；
// 万一为空，release 下用进程级随机密钥兜底（fail-closed，绝不用公开常量），仅本地开发才回退到固定联调密钥。
func authSigningSecret() string {
	secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if secret != "" {
		return secret
	}
	if IsReleaseEnv() {
		return releaseFallbackSecret()
	}
	return "pixel-workshop-dev-signing-secret"
}

func hashPassword(plain string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func verifyPassword(hash, plain string) bool {
	if strings.TrimSpace(hash) == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

type userTokenClaims struct {
	UserID       int64    `json:"uid"`
	Nickname     string   `json:"nick"`
	Roles        []string `json:"roles"`
	Expires      int64    `json:"exp"`
	TokenVersion int      `json:"ver"`
}

func signSegment(segment string) string {
	mac := hmac.New(sha256.New, []byte(authSigningSecret()))
	mac.Write([]byte(segment))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// issueUserToken 生成 "base64url(payload).base64url(hmac)" 形式的签名 token，返回 token 与有效期秒数。
func issueUserToken(user AuthUserRecord, ttl time.Duration) (string, int) {
	roles := user.Roles
	if len(roles) == 0 {
		roles = []string{"user"}
	}
	claims := userTokenClaims{
		UserID:       user.ID,
		Nickname:     user.Nickname,
		Roles:        roles,
		Expires:      time.Now().Add(ttl).Unix(),
		TokenVersion: user.TokenVersion,
	}
	payload, _ := json.Marshal(claims)
	encoded := base64.RawURLEncoding.EncodeToString(payload)
	return encoded + "." + signSegment(encoded), int(ttl.Seconds())
}

// parseUserToken 校验签名与过期，成功返回 claims。dev 固定 token(无 ".")会在此直接判失败，交由调用方回退。
func parseUserToken(token string) (userTokenClaims, error) {
	parts := strings.SplitN(strings.TrimSpace(token), ".", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return userTokenClaims{}, errors.New("malformed token")
	}
	expected := signSegment(parts[0])
	if subtle.ConstantTimeCompare([]byte(expected), []byte(parts[1])) != 1 {
		return userTokenClaims{}, errors.New("bad signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return userTokenClaims{}, err
	}
	var claims userTokenClaims
	if err := json.Unmarshal(raw, &claims); err != nil {
		return userTokenClaims{}, err
	}
	if claims.UserID <= 0 {
		return userTokenClaims{}, errors.New("invalid subject")
	}
	if claims.Expires > 0 && time.Now().Unix() > claims.Expires {
		return userTokenClaims{}, errors.New("token expired")
	}
	return claims, nil
}

// userLoginResult 把真实用户转成登录响应（带签名 token，有效期 24h）。
func userLoginResult(user AuthUserRecord) LoginResult {
	token, expires := issueUserToken(user, 24*time.Hour)
	roles := user.Roles
	if len(roles) == 0 {
		roles = []string{"user"}
	}
	return LoginResult{
		AccessToken:  token,
		RefreshToken: "",
		ExpiresIn:    expires,
		User: LoginUser{
			ID:       user.ID,
			Nickname: user.Nickname,
			Roles:    roles,
		},
	}
}

func normalizeAccount(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func defaultNicknameFor(email, mobile string) string {
	if email != "" {
		if at := strings.Index(email, "@"); at > 0 {
			return email[:at]
		}
		return email
	}
	if len(mobile) >= 4 {
		return "用户" + mobile[len(mobile)-4:]
	}
	return "创作用户"
}
