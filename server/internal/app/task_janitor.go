package app

import (
	"log"
	"time"
)

// 处理中任务的超时阈值。真实模型最慢约 2-3 分钟，默认 15 分钟，
// 远高于正常耗时，避免把仍在执行的任务误判为卡死。
func StuckTaskTimeout() time.Duration {
	secs := EnvInt("TASK_STUCK_TIMEOUT_SECONDS", 900)
	if secs <= 0 {
		secs = 900
	}
	return time.Duration(secs) * time.Second
}

// JanitorInterval 巡检间隔。
func JanitorInterval() time.Duration {
	secs := EnvInt("TASK_JANITOR_INTERVAL_SECONDS", 120)
	if secs <= 0 {
		secs = 120
	}
	return time.Duration(secs) * time.Second
}

// metadataTimeValue 从任务元数据里解析时间值（支持 time.Time 或 RFC3339 字符串）。
func metadataTimeValue(v interface{}) (time.Time, bool) {
	switch val := v.(type) {
	case time.Time:
		return val, !val.IsZero()
	case *time.Time:
		if val == nil {
			return time.Time{}, false
		}
		return *val, !val.IsZero()
	case string:
		if val == "" {
			return time.Time{}, false
		}
		if t, err := time.Parse(time.RFC3339Nano, val); err == nil {
			return t, true
		}
		if t, err := time.Parse(time.RFC3339, val); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// taskProcessingStart 返回任务进入「处理中」的时间，优先用 processing_started_at，
// 缺失时回退到任务创建时间。
func taskProcessingStart(task TaskRecord) time.Time {
	if task.Metadata != nil {
		if t, ok := metadataTimeValue(task.Metadata["processing_started_at"]); ok {
			return t
		}
	}
	return task.CreatedAt
}

// SweepStuckTasks 把超过阈值仍停留在 processing/retrying 的任务标记为失败，
// 并按 RefundOnFail 规则退回积分。返回本次处理的任务数。
func SweepStuckTasks(taskRepo TaskRepository, businessStore *BusinessStateStore, olderThan time.Duration) int {
	if taskRepo == nil || businessStore == nil {
		return 0
	}
	now := time.Now()
	swept := 0
	const reason = "任务执行超时，已自动结束并退回积分"
	for _, task := range taskRepo.ListTasks() {
		if task.Status != "processing" && task.Status != "retrying" {
			continue
		}
		// 已退款的不再重复退款（快速跳过，真正的幂等由下面的原子抢占兜底）。
		if billingStatus, _ := task.Metadata["billing_status"].(string); billingStatus == "refunded" {
			continue
		}
		start := taskProcessingStart(task)
		if start.IsZero() || now.Sub(start) < olderThan {
			continue
		}
		// 原子抢占：仅当任务此刻仍在执行（processing/retrying）时才置失败。
		// 若任务已被在飞 goroutine 并发判成功/失败，或被另一个巡检进程抢先（Postgres 跨进程原子），
		// 则 ok=false，跳过——避免把成功结果覆盖回失败、或对已完成任务错误退款。
		claimed, ok := taskRepo.MarkTaskFailedIfRunning(task.ID, reason)
		if !ok {
			continue
		}
		failed := businessStore.FinalizeTaskExecution(claimed, TaskCompletionOptions{
			UserID:         claimed.UserID,
			Actor:          "system-janitor",
			IP:             "127.0.0.1",
			ForceFail:      true,
			FailureMessage: reason,
			RefundOnFail:   true,
			Notify:         true,
			RecordModel:    true,
			RecordAudit:    true,
			// 退款也走原子单赢家抢占：即便抢占失败任务的 goroutine 同时在退款，也只退一次。
			RefundClaim: func() bool { return taskRepo.ClaimTaskRefund(claimed.ID) },
		})
		failed = taskRepo.UpdateTask(failed)
		swept++
		log.Printf("[janitor] task #%d 超时清理（卡住 %s）", failed.ID, now.Sub(start).Round(time.Second))
	}
	return swept
}

// StartTaskJanitor 启动后台巡检 goroutine，周期性清理超时任务；返回停止函数。
// 进程启动时先扫一次，清理上一次进程遗留的 processing 任务。
func StartTaskJanitor(taskRepo TaskRepository, businessStore *BusinessStateStore, interval, olderThan time.Duration) func() {
	if interval <= 0 {
		interval = 2 * time.Minute
	}
	stop := make(chan struct{})
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		if n := SweepStuckTasks(taskRepo, businessStore, olderThan); n > 0 {
			log.Printf("[janitor] 启动巡检清理了 %d 个卡住任务", n)
		}
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				func() {
					defer func() {
						if r := recover(); r != nil {
							log.Printf("[janitor] 巡检 panic 已恢复: %v", r)
						}
					}()
					SweepStuckTasks(taskRepo, businessStore, olderThan)
				}()
			}
		}
	}()
	return func() { close(stop) }
}
