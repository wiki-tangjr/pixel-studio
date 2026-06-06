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
	if err := app.ValidateRuntimeConfig(); err != nil {
		log.Fatalf("runtime config invalid: %v", err)
	}

	r := gin.New()
	repos, cleanup, err := app.BuildRepositories()
	if err != nil {
		log.Fatalf("build repositories failed: %v", err)
	}
	defer cleanup()
	store := repos.Config
	r.Use(gin.Logger(), gin.Recovery(), app.DynamicSecurityMiddleware(store))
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
