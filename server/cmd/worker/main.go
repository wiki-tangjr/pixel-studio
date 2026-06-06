package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"image-site/server/internal/app"
)

// 独立任务巡检 worker：周期性清理超时仍处于「处理中」的任务并按规则退款。
// 与 API 进程内置巡检二选一——若运行本 worker，请在 API 侧设 TASK_JANITOR_ENABLED=false，
// 避免对同一存储重复扫描造成重复退款。
func main() {
	log.Println("image-site worker started")

	repos, cleanup, err := app.BuildRepositories()
	if err != nil {
		log.Fatalf("build repositories failed: %v", err)
	}
	defer cleanup()

	stop := app.StartTaskJanitor(repos.Task, repos.Business, app.JanitorInterval(), app.StuckTaskTimeout())
	defer stop()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("image-site worker shutting down")
}
