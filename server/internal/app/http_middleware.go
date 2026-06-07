package app

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateLimitBucket struct {
	Count       int
	WindowStart time.Time
}

var dynamicRateLimitState = struct {
	mu      sync.Mutex
	buckets map[string]rateLimitBucket
}{
	buckets: map[string]rateLimitBucket{},
}

func DynamicSecurityMiddleware(store *ConfigStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			config = defaultPublicSiteConfigFromEnv()
		}

		security := config.OperationsSettings.Security
		clientIP := c.ClientIP()
		if ipListContains(security.IPBlocklist, clientIP) || (len(security.IPAllowlist) > 0 && !ipListContains(security.IPAllowlist, clientIP)) {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4035, Message: "当前访问受限", RequestID: "security-ip-denied"})
			c.Abort()
			return
		}

		origin := c.GetHeader("Origin")
		ok := isAllowedOrigin(origin, security.CORSAllowedOrigins)
		if origin != "" && ok {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Set("Vary", "Origin")
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Requested-With")
			c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		}

		if c.Request.Method == "OPTIONS" {
			if origin != "" && !ok {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
			c.AbortWithStatus(204)
			return
		}

		if !E2ERateLimitBypassEnabled() && enforceDynamicRateLimit(c, security.RateLimitPerMinute) {
			c.JSON(http.StatusTooManyRequests, APIResponse{Code: 4290, Message: "请求过于频繁，请稍后再试", RequestID: "security-rate-limited"})
			c.Abort()
			return
		}

		c.Next()
	}
}

func enforceDynamicRateLimit(c *gin.Context, limit int) bool {
	if limit <= 0 {
		return false
	}
	key := rateLimitKey(c)
	now := time.Now()
	dynamicRateLimitState.mu.Lock()
	defer dynamicRateLimitState.mu.Unlock()

	bucket := dynamicRateLimitState.buckets[key]
	if bucket.WindowStart.IsZero() || now.Sub(bucket.WindowStart) >= time.Minute {
		bucket = rateLimitBucket{Count: 1, WindowStart: now}
		dynamicRateLimitState.buckets[key] = bucket
		return false
	}
	bucket.Count++
	dynamicRateLimitState.buckets[key] = bucket
	return bucket.Count > limit
}

func rateLimitKey(c *gin.Context) string {
	token := strings.TrimSpace(c.GetHeader("Authorization"))
	if token == "" {
		return "ip:" + c.ClientIP()
	}
	sum := sha256.Sum256([]byte(token))
	return fmt.Sprintf("auth:%s:%x", c.ClientIP(), sum[:8])
}

func isAllowedOrigin(origin string, configured []string) bool {
	if origin == "" {
		return false
	}
	allowedOrigins := configured
	if len(allowedOrigins) == 0 {
		allowedOrigins = EnvList("APP_CORS_ALLOWED_ORIGINS", []string{
			"http://127.0.0.1:3000",
			"http://localhost:3000",
		})
	}
	for _, allowed := range allowedOrigins {
		allowed = strings.TrimSpace(allowed)
		// 通配符 * 仅在本地 dev/test 放行；staging/preprod/production 必须配置明确域名，杜绝带凭证跨域。
		if allowed == origin || (!IsReleaseEnv() && allowed == "*") {
			return true
		}
	}
	return false
}

func ipListContains(items []string, ip string) bool {
	ip = strings.TrimSpace(ip)
	for _, item := range items {
		value := strings.TrimSpace(item)
		if value == ip {
			return true
		}
	}
	return false
}
