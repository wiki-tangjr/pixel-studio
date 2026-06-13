package app

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func RegisterTaskRoutes(r *gin.Engine, configStore *ConfigStore, taskRepo TaskRepository, businessStore *BusinessStateStore) {
	tasks := r.Group("/api/tasks")
	tasks.Use(RequireAuthWithStore(businessStore))

	tasks.GET("", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		conversationIDRaw := c.Query("conversation_id")
		if conversationIDRaw != "" {
			conversationID, err := strconv.ParseInt(conversationIDRaw, 10, 64)
			if err != nil {
				c.JSON(http.StatusBadRequest, APIResponse{
					Code:      4015,
					Message:   "invalid conversation_id",
					RequestID: "task-conversation-id-invalid",
				})
				return
			}

			// 仅返回当前用户在该会话下的任务，避免越权读取他人会话任务。
			owned := make([]TaskRecord, 0)
			for _, task := range taskRepo.ListTasksByConversationID(conversationID) {
				if taskOwnedBy(task, auth.UserID) {
					owned = append(owned, task)
				}
			}
			c.JSON(http.StatusOK, SuccessResponse("task-list-by-conversation", sanitizeTasksForUser(owned)))
			return
		}

		// 仅返回当前用户自己的任务，绝不返回全站任务（防数据泄露）；脱敏上游/内部细节。
		c.JSON(http.StatusOK, SuccessResponse("task-list", sanitizeTasksForUser(taskRepo.ListTasksByUserID(auth.UserID))))
	})

	tasks.GET("/:id", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4010,
				Message:   "invalid task id",
				RequestID: "task-id-invalid",
			})
			return
		}

		task, err := taskRepo.FindTask(id)
		if err != nil || !taskOwnedBy(task, auth.UserID) {
			// 非本人任务一律按「不存在」处理，避免泄露他人任务是否存在（防 ID 枚举）。
			c.JSON(http.StatusNotFound, APIResponse{
				Code:      4043,
				Message:   "task not found",
				RequestID: "task-not-found",
			})
			return
		}

		c.JSON(http.StatusOK, SuccessResponse("task-detail", sanitizeTaskForUser(task)))
	})

	tasks.GET("/:id/media", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4058, Message: "invalid task id", RequestID: "task-media-id-invalid"})
			return
		}
		task, err := taskRepo.FindTask(id)
		if err != nil || !taskOwnedBy(task, auth.UserID) {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4059, Message: "task not found", RequestID: "task-media-not-found"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("task-media", gin.H{
			"task_id":       task.ID,
			"result_assets": task.Metadata["result_assets"],
			"compare":       task.Metadata["compare"],
		}))
	})

	// 按会员档下载：从私有目录取干净原图，依会员档动态加水印后返回字节（即梦式：免费=AI标识+品牌，会员可去AI标识仅留品牌）。
	// ?index=1（与 result_assets 对齐，默认 1）；?remove_ai=1 仅当会员档 watermark_removable 时生效。
	// 无干净副本（水印关闭/下载失败）时返回 409，前端回退直接下载预览（公开）URL。
	tasks.GET("/:id/download", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4064, Message: "invalid task id", RequestID: "task-download-id-invalid"})
			return
		}
		task, err := taskRepo.FindTask(id)
		if err != nil || !taskOwnedBy(task, auth.UserID) {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4065, Message: "task not found", RequestID: "task-download-not-found"})
			return
		}
		index := 1
		if v := c.Query("index"); v != "" {
			if n, convErr := strconv.Atoi(v); convErr == nil && n > 0 {
				index = n
			}
		}
		cleanName := cleanAssetName(task.Metadata, index-1)
		if cleanName == "" || !isSafeAssetName(cleanName) {
			c.JSON(http.StatusConflict, APIResponse{Code: 4091, Message: "无干净原图可下载，请从预览图下载", RequestID: "task-download-no-clean"})
			return
		}
		cleanBytes, readErr := os.ReadFile(filepath.Join(privateGeneratedDir(), cleanName))
		if readErr != nil {
			c.JSON(http.StatusConflict, APIResponse{Code: 4092, Message: "原图不可用，请从预览图下载", RequestID: "task-download-read-failed"})
			return
		}
		config, _ := configStore.LoadPublicSiteConfig()
		membership := businessStore.CurrentMembership(auth.UserID, config.OperationsSettings.Membership)
		removeAI := membership.WatermarkRemovable && c.Query("remove_ai") == "1"
		out, wmErr := applyImageWatermark(cleanBytes, config.OperationsSettings.Watermark, removeAI)
		if wmErr != nil {
			out = cleanBytes
		}
		c.Header("Content-Disposition", "attachment; filename=\""+cleanName+"\"")
		c.Data(http.StatusOK, "image/png", out)
	})

	tasks.POST("/:id/retry", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4060, Message: "invalid task id", RequestID: "task-retry-id-invalid"})
			return
		}
		task, err := taskRepo.FindTask(id)
		if err != nil || !taskOwnedBy(task, auth.UserID) {
			// 非本人任务一律按「不存在」处理，防止用他人任务 ID 重试（盗刷对方积分/窃取结果）。
			c.JSON(http.StatusNotFound, APIResponse{Code: 4061, Message: "task not found", RequestID: "task-retry-not-found"})
			return
		}
		// 仅允许重试「已失败」的任务：
		//  - processing/retrying：执行中，拒绝（防并发双扣双跑）
		//  - succeeded：已交付，重试会免费重跑且覆盖已交付结果 → 拒绝，应走新建任务
		//  - 其它（queued/pending 等）：尚未结束，拒绝
		if task.Status != "failed" {
			message, requestID := "任务尚未结束，暂不能重试", "task-retry-not-failed"
			if task.Status == "processing" || task.Status == "retrying" {
				message, requestID = "任务正在执行中，请稍候", "task-retry-in-progress"
			} else if task.Status == "succeeded" {
				message, requestID = "任务已完成，如需重新生成请新建任务", "task-retry-already-succeeded"
			}
			c.JSON(http.StatusConflict, APIResponse{Code: 4090, Message: message, Data: sanitizeTaskForUser(task), RequestID: requestID})
			return
		}
		// 原子抢占重试资格：failed → retrying，确保并发/重复点击重试只有一个赢家，
		// 关闭「两个请求都读到 failed → 都重新计费」的双扣窗口（计费失败下方会回滚为 failed）。
		claimRecord := task
		claimRecord.Status = "retrying"
		claimedTask, won := taskRepo.UpdateTaskIfStatus(claimRecord, "failed")
		if !won {
			c.JSON(http.StatusConflict, APIResponse{Code: 4090, Message: "任务正在执行中，请稍候", Data: sanitizeTaskForUser(claimedTask), RequestID: "task-retry-in-progress"})
			return
		}
		task = claimedTask
		// revertRetryClaim 在抢占后、真正进入执行前的任何失败路径上，把任务从 retrying 退回 failed，避免卡在 retrying。
		revertRetryClaim := func() {
			reverted := task
			reverted.Status = "failed"
			taskRepo.UpdateTask(reverted)
		}
		config, cfgErr := configStore.LoadPublicSiteConfig()
		if cfgErr != nil {
			revertRetryClaim()
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5062, Message: cfgErr.Error(), RequestID: "task-retry-config-load-failed"})
			return
		}
		// 实名强制：重试同样是「生成」，未实名不得绕过（与首次生成一致）。
		if businessStore.RealNameRequired(auth.UserID, config.OperationsSettings.RealName, "first_generate") {
			revertRetryClaim()
			c.JSON(http.StatusForbidden, APIResponse{Code: 4075, Message: "请先完成实名认证后再生成", RequestID: "task-retry-realname-required"})
			return
		}
		backend, realModel, berr := resolveTaskBackend(config, task.TaskType)
		if berr != nil {
			revertRetryClaim()
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5063, Message: berr.Error(), RequestID: "task-retry-backend-not-found"})
			return
		}
		if task.Metadata == nil {
			task.Metadata = map[string]interface{}{}
		}
		userID := task.UserID
		if userID <= 0 {
			userID = auth.UserID
		}
		// 计费：仅当任务当前确实持有有效扣费(billing_status=="charged")时复用原扣费；
		// 其余情况（refunded 已退款 / failed 从未扣费 / pending / 空）一律重新计费，
		// 既防免费重跑，又防对「从未扣费」的任务在再次失败时凭空退款。
		if billingStatus, _ := task.Metadata["billing_status"].(string); billingStatus != "charged" {
			rebilled, ok, billingErr := businessStore.PrepareTaskForBilling(userID, task, config.OperationsSettings.Billing, auth.Nickname, c.ClientIP())
			if !ok {
				// 计费失败：退回 failed，让用户充值后可再次重试（已抢占为 retrying，必须显式回滚）。
				rebilled.Status = "failed"
				rebilled = taskRepo.UpdateTask(rebilled)
				c.JSON(http.StatusPaymentRequired, APIResponse{Code: 4083, Message: billingErr.Error(), Data: sanitizeTaskForUser(rebilled), RequestID: "task-retry-credit-insufficient"})
				return
			}
			task = rebilled
		}
		task.UserID = userID
		task.BackendID = backend.ID
		task.BackendName = backend.Name
		task.BackendType = backend.BackendType
		task.Endpoint = backend.BaseURL
		task.Status = "processing"
		task.Metadata["workflow_status"] = "processing"
		task.Metadata["retry_count"] = metadataInt64(task.Metadata, "retry_count") + 1
		task.Metadata["last_retry_at"] = time.Now()
		task.Metadata["processing_started_at"] = time.Now()
		delete(task.Metadata, "failure_reason")
		// 清理上一轮产物，避免失败重试后残留旧的成功结果（裂图 / 与失败状态矛盾的旧图 / 跨产物类型脏数据）。
		for _, key := range []string{"result_assets", "output_asset_url", "result_text", "result_html", "compare", "finished_at", "duration_ms", "execution_mode", "model_mode", "storage_mode", "storage_status"} {
			delete(task.Metadata, key)
		}
		task = taskRepo.UpdateTask(task)
		retryMem := businessStore.CurrentMembership(userID, config.OperationsSettings.Membership)
		ExecuteTaskAsync(businessStore, taskRepo, task, TaskCompletionOptions{
			UserID:           userID,
			Actor:            auth.Nickname,
			IP:               c.ClientIP(),
			RefundOnFail:     true,
			Notify:           true,
			RecordModel:      true,
			RecordStorage:    true,
			RecordAudit:      true,
			RealModel:        realModel,
			ModelBackend:     backend,
			Watermark:        config.OperationsSettings.Watermark,
			Moderation:       config.OperationsSettings.Moderation,
			SensitiveWords:   config.OperationsSettings.Security.SensitiveWords,
			QueuePriority:    retryMem.QueuePriority,
			ConcurrencyLimit: retryMem.ConcurrencyLimit,
		})
		c.JSON(http.StatusAccepted, SuccessResponse("task-retry-accepted", sanitizeTaskForUser(task)))
	})

	tasks.POST("", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload CreateTaskRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4004,
				Message:   err.Error(),
				RequestID: "task-create-invalid",
			})
			return
		}

		config, err := configStore.LoadPublicSiteConfig()
		if err == nil {
			if err := applyGenerationPolicy(&payload, config.OperationsSettings.Generation); err != nil {
				c.JSON(http.StatusBadRequest, APIResponse{Code: 4072, Message: err.Error(), RequestID: "task-generation-policy-invalid"})
				return
			}
			if config.OperationsSettings.Generation.PromptModerationEnabled && containsSensitiveWord(payload.Prompt, config.OperationsSettings.Security.SensitiveWords) {
				c.JSON(http.StatusBadRequest, APIResponse{Code: 4077, Message: "提示词包含不可用内容", RequestID: "task-prompt-sensitive"})
				return
			}
			payload.Billing = config.OperationsSettings.Billing
		}
		payload.UserID = auth.UserID
		task := taskRepo.CreateTask(payload)
		if err == nil {
			prepared, ok, billingErr := businessStore.PrepareTaskForBilling(auth.UserID, task, config.OperationsSettings.Billing, auth.Nickname, c.ClientIP())
			if !ok {
				task = taskRepo.UpdateTask(prepared)
				c.JSON(http.StatusPaymentRequired, APIResponse{Code: 4074, Message: billingErr.Error(), Data: sanitizeTaskForUser(task), RequestID: "task-credit-insufficient"})
				return
			}
			task = prepared
		}
		task = businessStore.FinalizeTaskExecution(task, TaskCompletionOptions{
			UserID:        auth.UserID,
			Actor:         auth.Nickname,
			IP:            c.ClientIP(),
			RefundOnFail:  true,
			Notify:        true,
			RecordModel:   true,
			RecordStorage:  true,
			RecordAudit:    true,
			Watermark:      config.OperationsSettings.Watermark,
			Moderation:     config.OperationsSettings.Moderation,
			SensitiveWords: config.OperationsSettings.Security.SensitiveWords,
		})
		task = taskRepo.UpdateTask(task)
		c.JSON(http.StatusOK, SuccessResponse("task-created", sanitizeTaskForUser(task)))
	})

	previewGenerationService := func(c *gin.Context) {
		var payload CreateTaskRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4009,
				Message:   err.Error(),
				RequestID: "task-preview-invalid",
			})
			return
		}

		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5008,
				Message:   err.Error(),
				RequestID: "task-preview-config-load-failed",
			})
			return
		}

		payload.Billing = config.OperationsSettings.Billing
		if err := applyGenerationPolicy(&payload, config.OperationsSettings.Generation); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4073, Message: err.Error(), RequestID: "task-preview-generation-policy-invalid"})
			return
		}
		if config.OperationsSettings.Generation.PromptModerationEnabled && containsSensitiveWord(payload.Prompt, config.OperationsSettings.Security.SensitiveWords) {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4076, Message: "提示词包含不可用内容", RequestID: "task-preview-prompt-sensitive"})
			return
		}
		capability := payload.TaskType
		if capability == "" {
			capability = "image_generate"
		}
		if capability == "image_to_image" || capability == "background_replace" {
			capability = "image_generate"
		}
		backend, err := PickBackend(config.ModelRouting, capability)
		if err != nil && capability != "image_generate" {
			backend, err = PickBackend(config.ModelRouting, "image_generate")
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5009,
				Message:   err.Error(),
				RequestID: "task-preview-backend-not-found",
			})
			return
		}

		preview := BuildImageGeneratePayload(payload, backend)
		// 脱敏：preview 仅用于前端展示参数与「将使用的模型名」，不暴露上游 endpoint / model_code / 超时重试等
		// 内部路由细节，避免任何登录用户探测后端供应商/直连上游绕过计费。
		c.JSON(http.StatusOK, SuccessResponse("task-preview-generation-service", gin.H{
			"backend_name":   preview.BackendName,
			"task_type":      preview.TaskType,
			"scene_code":     preview.SceneCode,
			"prompt":         preview.Prompt,
			"generate_count": preview.GenerateCount,
			"resolution":     preview.Resolution,
			"reference_urls": preview.ReferenceURLs,
		}))
	}

	tasks.POST("/preview-generation-service", previewGenerationService)
	tasks.POST("/preview-sub2api", previewGenerationService)
}

// taskOwnedBy 判断任务是否归属当前登录用户。userID<=0（未登录/游客）一律视为无权访问。
func taskOwnedBy(task TaskRecord, userID int64) bool {
	return userID > 0 && task.UserID == userID
}
