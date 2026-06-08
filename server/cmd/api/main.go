package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"image-site/server/internal/app"
)

func main() {
	if app.IsReleaseEnv() {
		gin.SetMode(gin.ReleaseMode)
	}
	// 最早期：把安装向导保存的 bootstrap.json 注入环境变量（env 优先），使重启后 DB/Redis/密钥生效。
	app.ApplyBootstrapConfig()

	if err := app.ValidateRuntimeConfig(); err != nil {
		// 安装向导态（全新部署尚未配置）下放宽校验，让进程能起来serve向导；否则严格失败。
		if app.SetupNeeded() {
			log.Printf("安装向导模式：暂跳过严格配置校验（待向导完成）：%v", err)
		} else {
			log.Fatalf("runtime config invalid: %v", err)
		}
	}

	r := gin.New()
	// 安全：默认不信任任何反向代理，使 c.ClientIP() 采用直连 RemoteAddr 而非客户端可伪造的
	// X-Forwarded-For —— 否则限流/IP 名单可被每请求换 XFF 绕过、支付审计 IP 可被污染。
	// 部署在 Nginx/网关之后时，用 APP_TRUSTED_PROXIES 指定反代内网段（逗号分隔 CIDR/IP）。
	if proxies := app.EnvList("APP_TRUSTED_PROXIES", nil); len(proxies) > 0 {
		if err := r.SetTrustedProxies(proxies); err != nil {
			log.Fatalf("invalid APP_TRUSTED_PROXIES: %v", err)
		}
	} else {
		_ = r.SetTrustedProxies(nil)
	}
	repos, cleanup, err := app.BuildRepositories()
	if err != nil {
		// 鸡蛋问题：全新部署 DB 尚未就绪时，回退 json 让安装向导能先跑起来。
		if app.SetupNeeded() {
			log.Printf("安装向导模式：存储后端不可用，临时回退 json 以serve向导：%v", err)
			os.Setenv("APP_STORAGE_DRIVER", "json")
			repos, cleanup, err = app.BuildRepositories()
		}
		if err != nil {
			log.Fatalf("build repositories failed: %v", err)
		}
	}
	defer cleanup()
	// 启动后若 bootstrap 配了管理员且库内无管理员，幂等种入真实库。
	repos.Business.SeedAdminFromBootstrap()
	store := repos.Config
	r.Use(gin.Logger(), gin.Recovery(), app.SetupGateMiddleware(), app.DynamicSecurityMiddleware(store))
	app.RegisterSetupRoutes(r, store, repos)
	app.RegisterPublicRoutes(r, store, repos)
	app.RegisterCreatorHubRoutes(r, store, repos)
	app.RegisterShowcaseRoutes(r)
	app.RegisterCatalogRoutes(r, repos.Business)
	app.RegisterAuthRoutes(r, store, repos.Business)
	app.RegisterAdminRoutes(r, store, repos.Business)
	app.RegisterAdminOpsRoutes(r, store, repos.StateStore, repos.Task)
	app.RegisterBusinessRoutes(r, store, repos.Business, repos.Task)
	app.RegisterMediaRoutes(r, store, repos.Business)
	app.RegisterImageRoutes(r, store, repos.Task, repos.Business)
	app.RegisterTextRoutes(r, store, repos.Task, repos.Business)
	app.RegisterUserStudioRoutes(r, store, repos.Business, repos.Task)
	app.RegisterEcosystemRoutes(r)
	app.RegisterTaskRoutes(r, store, repos.Task, repos.Business)
	app.RegisterConversationRoutes(r, store, repos.Conversation, repos.Task, repos.Business)

	// 进程内任务巡检：清理超时仍处于「处理中」的任务并按规则退款。
	// 若部署了独立 worker 进程，可设 TASK_JANITOR_ENABLED=false 关闭进程内巡检，避免重复扫描。
	var stopJanitor func()
	if app.EnvBool("TASK_JANITOR_ENABLED", true) {
		stopJanitor = app.StartTaskJanitor(repos.Task, repos.Business, app.JanitorInterval(), app.StuckTaskTimeout())
		defer func() {
			if stopJanitor != nil {
				stopJanitor()
			}
		}()
	}

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8081"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       durationFromEnv("APP_READ_TIMEOUT_SECONDS", 10),
		WriteTimeout:      durationFromEnv("APP_WRITE_TIMEOUT_SECONDS", 20),
		IdleTimeout:       durationFromEnv("APP_IDLE_TIMEOUT_SECONDS", 60),
		MaxHeaderBytes:    1 << 20,
	}

	go func() {
		log.Printf("image-site api listening on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server listen failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("server shutdown failed: %v", err)
	}
}

func durationFromEnv(key string, defaultSeconds int) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return time.Duration(defaultSeconds) * time.Second
	}

	seconds, err := strconv.Atoi(raw)
	if err != nil || seconds <= 0 {
		return time.Duration(defaultSeconds) * time.Second
	}

	return time.Duration(seconds) * time.Second
}
