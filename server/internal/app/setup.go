package app

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

// 首次部署安装向导（开箱即用引导）：全新服务器首次启动时，引导用户在 Web 端逐步配置
// 数据库 / Redis / 站点 / 管理员，写入运行态 bootstrap.json（不入库、0600、data/ 已 gitignore），
// 重启后由 ApplyBootstrapConfig 注入环境变量生效。
//
// 检测原则（既能自动识别新环境，又绝不破坏现有/dev 部署）：
//   - dev（APP_ENV=development）默认不启用向导；
//   - 已用环境变量配置好（强 JWT_SECRET + 非默认 DB_PASSWORD）的部署判定为「已就绪」，不进向导；
//   - 仅「release 环境 + 未完成 bootstrap + 未用 env 配好」的全新部署才进向导。

type BootstrapDBConfig struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	Name     string `json:"name"`
	User     string `json:"user"`
	Password string `json:"password"`
	SSLMode  string `json:"ssl_mode"`
}

type BootstrapRedisConfig struct {
	Addr     string `json:"addr"`
	Password string `json:"password"`
	DB       string `json:"db"`
}

type BootstrapAdminConfig struct {
	Email        string `json:"email"`
	Mobile       string `json:"mobile"`
	PasswordHash string `json:"password_hash"`
}

type BootstrapConfig struct {
	Completed     bool                 `json:"completed"`
	AppEnv        string               `json:"app_env"`
	StorageDriver string               `json:"storage_driver"`
	AppName       string               `json:"app_name"`
	PublicBaseURL string               `json:"public_base_url"`
	WebBaseURL    string               `json:"web_base_url"`
	JWTSecret     string               `json:"jwt_secret"`
	EncryptionKey string               `json:"encryption_key"`
	DB            BootstrapDBConfig    `json:"db"`
	Redis         BootstrapRedisConfig `json:"redis"`
	Admin         BootstrapAdminConfig `json:"admin"`
	CompletedAt   string               `json:"completed_at,omitempty"`
}

func bootstrapFilePath() string {
	return envOr("APP_BOOTSTRAP_FILE", "data/bootstrap.json")
}

// LoadBootstrapConfig 读取 bootstrap.json；不存在返回零值 + false。
func LoadBootstrapConfig() (BootstrapConfig, bool) {
	var cfg BootstrapConfig
	data, err := os.ReadFile(bootstrapFilePath())
	if err != nil {
		return cfg, false
	}
	if json.Unmarshal(data, &cfg) != nil {
		return BootstrapConfig{}, false
	}
	return cfg, true
}

func saveBootstrapConfig(cfg BootstrapConfig) error {
	path := bootstrapFilePath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	// 0600：含密钥，仅属主可读。
	return os.WriteFile(path, out, 0o600)
}

// ApplyBootstrapConfig 在进程启动最早期调用：把 bootstrap.json 的配置注入环境变量（仅当对应 env 为空，env 优先）。
// 使向导保存的 DB/Redis/密钥在重启后生效，且不覆盖运维显式设置的 env。
func ApplyBootstrapConfig() {
	cfg, ok := LoadBootstrapConfig()
	if !ok || !cfg.Completed {
		return
	}
	setIfEmpty := func(key, val string) {
		if strings.TrimSpace(val) != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
	setIfEmpty("APP_ENV", cfg.AppEnv)
	setIfEmpty("APP_STORAGE_DRIVER", cfg.StorageDriver)
	setIfEmpty("APP_PUBLIC_BASE_URL", cfg.PublicBaseURL)
	setIfEmpty("WEB_PUBLIC_BASE_URL", cfg.WebBaseURL)
	// 向导不单独采集 CORS：同根域部署用站点访问地址兜底,避免 production 下 CORS 空值 Fatal 砖机。
	setIfEmpty("APP_CORS_ALLOWED_ORIGINS", cfg.WebBaseURL)
	setIfEmpty("JWT_SECRET", cfg.JWTSecret)
	setIfEmpty("APP_CONFIG_ENCRYPTION_KEY", cfg.EncryptionKey)
	setIfEmpty("DB_HOST", cfg.DB.Host)
	setIfEmpty("DB_PORT", cfg.DB.Port)
	setIfEmpty("DB_NAME", cfg.DB.Name)
	setIfEmpty("DB_USER", cfg.DB.User)
	setIfEmpty("DB_PASSWORD", cfg.DB.Password)
	setIfEmpty("DB_SSLMODE", cfg.DB.SSLMode)
	setIfEmpty("REDIS_ADDR", cfg.Redis.Addr)
	setIfEmpty("REDIS_PASSWORD", cfg.Redis.Password)
	setIfEmpty("REDIS_DB", cfg.Redis.DB)
}

// SetupWizardEnabled：是否启用安装向导。默认 release 开、dev 关；可用 SETUP_WIZARD_ENABLED 覆盖。
func SetupWizardEnabled() bool {
	return EnvBool("SETUP_WIZARD_ENABLED", IsReleaseEnv())
}

// envIndicatesConfigured：是否已通过环境变量配置就绪（保护用 env/compose 配好的现有部署，不再弹向导）。
func envIndicatesConfigured() bool {
	if !strongRuntimeSecret("JWT_SECRET") {
		return false
	}
	dbPassword := strings.TrimSpace(os.Getenv("DB_PASSWORD"))
	return dbPassword != "" && dbPassword != "image_site_dev" && dbPassword != "change-me"
}

// IsSetupComplete：bootstrap 已完成 或 已用 env 配好。
func IsSetupComplete() bool {
	if cfg, ok := LoadBootstrapConfig(); ok && cfg.Completed {
		return true
	}
	return envIndicatesConfigured()
}

// SetupNeeded：需要进入安装向导（启用向导 且 未完成）。
func SetupNeeded() bool {
	return SetupWizardEnabled() && !IsSetupComplete()
}

// testDatabaseConnection 用给定参数尝试连接 Postgres 并 Ping，返回错误（nil=成功）。供向导「测试连接」用。
func testDatabaseConnection(db BootstrapDBConfig) error {
	host := firstNonEmptyStr(db.Host, "127.0.0.1")
	port := firstNonEmptyStr(db.Port, "5432")
	name := firstNonEmptyStr(db.Name, "image_site")
	user := firstNonEmptyStr(db.User, "image_site")
	sslmode := firstNonEmptyStr(db.SSLMode, "disable")
	dsn := fmt.Sprintf("host=%s port=%s dbname=%s user=%s password=%s sslmode=%s connect_timeout=5",
		host, port, name, user, db.Password, sslmode)
	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		return err
	}
	defer conn.Close()
	done := make(chan error, 1)
	go func() { done <- conn.Ping() }()
	select {
	case err := <-done:
		return err
	case <-time.After(6 * time.Second):
		return fmt.Errorf("连接超时")
	}
}

// testRedisConnection 用裸 TCP + RESP PING 测试 Redis 可达性（无需引入 redis 客户端依赖）。
func testRedisConnection(addr, password string) error {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return fmt.Errorf("Redis 地址为空")
	}
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	cmd := "PING\r\n"
	if strings.TrimSpace(password) != "" {
		cmd = fmt.Sprintf("AUTH %s\r\nPING\r\n", password)
	}
	if _, err := conn.Write([]byte(cmd)); err != nil {
		return err
	}
	buf := make([]byte, 64)
	n, err := conn.Read(buf)
	if err != nil {
		return err
	}
	resp := string(buf[:n])
	if strings.Contains(resp, "PONG") || strings.Contains(resp, "+OK") {
		return nil
	}
	if strings.Contains(resp, "NOAUTH") || strings.Contains(strings.ToUpper(resp), "AUTH") {
		return fmt.Errorf("Redis 需要密码或密码错误")
	}
	return fmt.Errorf("Redis 响应异常: %s", strings.TrimSpace(resp))
}

// SeedAdminFromBootstrap：启动后若 bootstrap 配了管理员且当前库尚无任何管理员，则建入真实库（幂等）。
func (s *BusinessStateStore) SeedAdminFromBootstrap() {
	cfg, ok := LoadBootstrapConfig()
	if !ok || !cfg.Completed || strings.TrimSpace(cfg.Admin.PasswordHash) == "" {
		return
	}
	email := strings.ToLower(strings.TrimSpace(cfg.Admin.Email))
	mobile := strings.TrimSpace(cfg.Admin.Mobile)
	if email == "" && mobile == "" {
		return
	}
	_ = s.stateStore.Update(func(state *RuntimeState) {
		for _, u := range state.AuthUsers {
			if hasRole(u.Roles, "admin") {
				return // 已有管理员，幂等跳过
			}
		}
		now := time.Now()
		nextID := int64(100)
		for _, u := range state.AuthUsers {
			if u.ID >= nextID {
				nextID = u.ID + 1
			}
		}
		nick := defaultNicknameFor(email, mobile)
		state.AuthUsers = append(state.AuthUsers, AuthUserRecord{
			ID: nextID, Email: email, Mobile: mobile, PasswordHash: cfg.Admin.PasswordHash,
			Nickname: nick, Roles: []string{"admin", "user"}, Status: "active", CreatedAt: now, UpdatedAt: now,
		})
		state.UserProfiles = append(state.UserProfiles, UserProfileRecord{
			ID: nextID, Email: email, Mobile: mobile, Nickname: nick,
			Locale: "zh-CN", Theme: "light", CreatedAt: now, UpdatedAt: now,
		})
		state.Wallets = append(state.Wallets, WalletRecord{UserID: nextID, Balance: 0, Currency: "CNY", UpdatedAt: now})
	})
}
