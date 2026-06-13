package app

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type captchaChallenge struct {
	Answer    int
	ExpiresAt time.Time
	Attempts  int
}

var captchaState = struct {
	sync.Mutex
	challenges map[string]captchaChallenge
	verified   map[string]time.Time
}{
	challenges: map[string]captchaChallenge{},
	verified:   map[string]time.Time{},
}

func newRandomToken(prefix string) string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
	}
	return prefix + "-" + hex.EncodeToString(b)
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(token)))
	return hex.EncodeToString(sum[:])
}

func newCaptchaChallenge() (string, string) {
	var buf [2]byte
	_, _ = rand.Read(buf[:])
	a := int(buf[0]%8) + 2
	b := int(buf[1]%8) + 2
	id := newRandomToken("cap")
	captchaState.Lock()
	captchaState.challenges[id] = captchaChallenge{
		Answer:    a + b,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}
	cleanupCaptchaLocked(time.Now())
	captchaState.Unlock()
	return id, fmt.Sprintf("%d + %d = ?", a, b)
}

func verifyCaptchaAnswer(challengeID, answer string) (string, bool) {
	challengeID = strings.TrimSpace(challengeID)
	answer = strings.TrimSpace(answer)
	value, err := strconv.Atoi(answer)
	if err != nil {
		return "", false
	}
	now := time.Now()
	captchaState.Lock()
	defer captchaState.Unlock()
	cleanupCaptchaLocked(now)
	challenge, ok := captchaState.challenges[challengeID]
	if !ok || now.After(challenge.ExpiresAt) {
		delete(captchaState.challenges, challengeID)
		return "", false
	}
	challenge.Attempts++
	if challenge.Attempts > 5 {
		delete(captchaState.challenges, challengeID)
		return "", false
	}
	if value != challenge.Answer {
		captchaState.challenges[challengeID] = challenge
		return "", false
	}
	delete(captchaState.challenges, challengeID)
	token := newRandomToken("human")
	captchaState.verified[token] = now.Add(10 * time.Minute)
	return token, true
}

func validateCaptchaToken(required bool, token string) bool {
	if !required {
		return true
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return false
	}
	now := time.Now()
	captchaState.Lock()
	defer captchaState.Unlock()
	cleanupCaptchaLocked(now)
	expires, ok := captchaState.verified[token]
	if !ok || now.After(expires) {
		delete(captchaState.verified, token)
		return false
	}
	delete(captchaState.verified, token)
	return true
}

func cleanupCaptchaLocked(now time.Time) {
	for id, item := range captchaState.challenges {
		if now.After(item.ExpiresAt) {
			delete(captchaState.challenges, id)
		}
	}
	for token, expires := range captchaState.verified {
		if now.After(expires) {
			delete(captchaState.verified, token)
		}
	}
}

func captchaRequired(config PublicSiteConfig) bool {
	return config.OperationsSettings.Auth.HumanVerificationEnabled
}

func rejectInvalidCaptcha(c *gin.Context) {
	c.JSON(http.StatusForbidden, APIResponse{
		Code:      4032,
		Message:   "请先完成人机校验",
		RequestID: "auth-captcha-required",
	})
}

func passwordResetAccount(req PasswordResetRequest) (email string, mobile string, account string) {
	email = normalizeAccount(req.Email)
	mobile = strings.TrimSpace(req.Mobile)
	account = strings.ToLower(strings.TrimSpace(req.Account))
	if account != "" {
		if strings.Contains(account, "@") {
			email = account
			mobile = ""
		} else {
			mobile = account
			email = ""
		}
	}
	if email != "" {
		account = email
	} else {
		account = mobile
	}
	return email, mobile, account
}
