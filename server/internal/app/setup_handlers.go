package app

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// 安装向导 API（仅在未完成安装时可写）。前端 /setup 多步向导消费这些接口。

func randomSecret(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "px-" + strings.Repeat("x", n*2) // 极端兜底（几乎不会发生）
	}
	return hex.EncodeToString(b)
}

// SetupGateMiddleware：处于安装向导态时，除 /api/setup/* 与 /api/health 外的 API 一律返回「需先初始化」。
func SetupGateMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !SetupNeeded() {
			c.Next()
			return
		}
		p := c.Request.URL.Path
		if strings.HasPrefix(p, "/api/setup") || p == "/api/health" || !strings.HasPrefix(p, "/api/") {
			c.Next()
			return
		}
		c.JSON(http.StatusServiceUnavailable, APIResponse{
			Code: 5030, Message: "系统尚未初始化，请先完成安装向导", RequestID: "setup-required",
		})
		c.Abort()
	}
}

func RegisterSetupRoutes(r *gin.Engine, store *ConfigStore, repos *AppRepositories) {
	setup := r.Group("/api/setup")

	// 安装状态（公开，供前端决定是否跳转 /setup）。
	setup.GET("/status", func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("setup-status", gin.H{
			"needs_setup":    SetupNeeded(),
			"completed":      IsSetupComplete(),
			"wizard_enabled": SetupWizardEnabled(),
			"app_env":        AppEnv(),
			// 部署建议默认值（docker-compose 常见服务名），仅作前端预填提示。
			"suggested": gin.H{
				"db_host": "postgres", "db_port": "5432", "db_name": "image_site",
				"db_user": "image_site", "db_sslmode": "disable", "redis_addr": "redis:6379",
				"storage_driver": "postgres",
			},
			"steps": []string{"welcome", "database", "redis", "site", "admin", "done"},
		}))
	})

	// 已完成则后续写操作一律拒绝（防重复初始化篡改）。
	guard := func(c *gin.Context) bool {
		if IsSetupComplete() {
			c.JSON(http.StatusConflict, APIResponse{Code: 4093, Message: "系统已完成初始化，如需修改请在后台配置中心操作", RequestID: "setup-already-completed"})
			return false
		}
		return true
	}

	setup.POST("/test-database", func(c *gin.Context) {
		if !guard(c) {
			return
		}
		var db BootstrapDBConfig
		if err := c.ShouldBindJSON(&db); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4094, Message: err.Error(), RequestID: "setup-db-invalid"})
			return
		}
		if err := testDatabaseConnection(db); err != nil {
			c.JSON(http.StatusOK, SuccessResponse("setup-test-database", gin.H{"ok": false, "message": err.Error()}))
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("setup-test-database", gin.H{"ok": true, "message": "数据库连接成功"}))
	})

	setup.POST("/test-redis", func(c *gin.Context) {
		if !guard(c) {
			return
		}
		var rd BootstrapRedisConfig
		if err := c.ShouldBindJSON(&rd); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4095, Message: err.Error(), RequestID: "setup-redis-invalid"})
			return
		}
		if err := testRedisConnection(rd.Addr, rd.Password); err != nil {
			c.JSON(http.StatusOK, SuccessResponse("setup-test-redis", gin.H{"ok": false, "message": err.Error()}))
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("setup-test-redis", gin.H{"ok": true, "message": "Redis 连接成功"}))
	})

	// 完成安装：校验 → 测库（若用 postgres）→ 写 bootstrap.json（自动生成强密钥）→ 建管理员 → 标记完成。
	setup.POST("/complete", func(c *gin.Context) {
		if !guard(c) {
			return
		}
		var payload struct {
			StorageDriver string               `json:"storage_driver"`
			AppName       string               `json:"app_name"`
			PublicBaseURL string               `json:"public_base_url"`
			WebBaseURL    string               `json:"web_base_url"`
			DB            BootstrapDBConfig    `json:"db"`
			Redis         BootstrapRedisConfig `json:"redis"`
			AdminEmail    string               `json:"admin_email"`
			AdminMobile   string               `json:"admin_mobile"`
			AdminPassword string               `json:"admin_password"`
		}
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4096, Message: err.Error(), RequestID: "setup-complete-invalid"})
			return
		}
		driver := strings.ToLower(strings.TrimSpace(payload.StorageDriver))
		if driver == "" {
			driver = "postgres"
		}
		// release 环境必须用 PostgreSQL（与 ValidateRuntimeConfig 一致），否则重启后会校验失败无法启动。
		if IsReleaseEnv() && driver != "postgres" {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4092, Message: "生产/预发环境必须使用 PostgreSQL 数据库（请在数据库步骤填写连接信息）", RequestID: "setup-driver-must-postgres"})
			return
		}
		if strings.TrimSpace(payload.AdminEmail) == "" && strings.TrimSpace(payload.AdminMobile) == "" {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4097, Message: "请填写管理员邮箱或手机号", RequestID: "setup-admin-required"})
			return
		}
		if len([]rune(payload.AdminPassword)) < 8 {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4098, Message: "管理员密码至少 8 位", RequestID: "setup-admin-password-weak"})
			return
		}
		if driver == "postgres" {
			if err := testDatabaseConnection(payload.DB); err != nil {
				c.JSON(http.StatusBadRequest, APIResponse{Code: 4099, Message: "数据库连接失败：" + err.Error(), RequestID: "setup-db-unreachable"})
				return
			}
		}
		hash, err := hashPassword(payload.AdminPassword)
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5031, Message: "密码处理失败", RequestID: "setup-hash-failed"})
			return
		}
		cfg := BootstrapConfig{
			Completed:     true,
			AppEnv:        firstNonEmptyStr(AppEnv(), "production"),
			StorageDriver: driver,
			AppName:       strings.TrimSpace(payload.AppName),
			PublicBaseURL: strings.TrimSpace(payload.PublicBaseURL),
			WebBaseURL:    strings.TrimSpace(payload.WebBaseURL),
			// 自动生成强密钥（用户无需自己想）；若环境已有则沿用环境的。
			JWTSecret:     firstNonEmptyStr(strings.TrimSpace(getenvSafe("JWT_SECRET")), randomSecret(32)),
			EncryptionKey: firstNonEmptyStr(strings.TrimSpace(getenvSafe("APP_CONFIG_ENCRYPTION_KEY")), randomSecret(32)),
			DB:            payload.DB,
			Redis:         payload.Redis,
			Admin:         BootstrapAdminConfig{Email: strings.ToLower(strings.TrimSpace(payload.AdminEmail)), Mobile: strings.TrimSpace(payload.AdminMobile), PasswordHash: hash},
			CompletedAt:   time.Now().Format(time.RFC3339),
		}
		if err := saveBootstrapConfig(cfg); err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5032, Message: "保存配置失败：" + err.Error(), RequestID: "setup-save-failed"})
			return
		}
		// 立即把当前环境的 env 补齐（使本进程在不重启时也能用新密钥；DB 切换仍需重启）。
		ApplyBootstrapConfig()
		// 在当前库种入管理员（json 模式即时可用；切到 postgres 后重启会再幂等种入真实库）。
		repos.Business.SeedAdminFromBootstrap()

		restartRequired := driver == "postgres" && CurrentStorageDriver() != "postgres"
		c.JSON(http.StatusOK, SuccessResponse("setup-complete", gin.H{
			"completed":        true,
			"restart_required": restartRequired,
			"message":          "初始化完成！" + ternaryStr(restartRequired, "请重启服务以连接数据库后登录管理员账号。", "现在可用管理员账号登录。"),
		}))
	})
}

func getenvSafe(key string) string { return envOr(key, "") }

func ternaryStr(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}
