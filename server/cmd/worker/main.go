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

	// 与 API 对齐：先把安装向导写入的 bootstrap.json 注入环境变量(APP_STORAGE_DRIVER/DB_* 等)，
	// 否则向导式部署里 worker 的 env 为空→CurrentStorageDriver() 误判 json→直接 Fatalf crashloop。
	app.ApplyBootstrapConfig()

	// 独立 worker 与 API 进程是两个无关进程，json/本地文件驱动下各持一把无关的进程内锁，
	// 同时扫描同一存储会造成双重退款/丢更新。仅 postgres 驱动具备跨进程事务保证，故拒绝其它驱动启动。
	if driver := app.CurrentStorageDriver(); driver != "postgres" {
		log.Fatalf("独立 worker 仅支持 postgres 驱动（当前 APP_STORAGE_DRIVER=%q）；非 postgres 请改用 API 内置巡检（TASK_JANITOR_ENABLED=true）", driver)
	}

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
