package app

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func RegisterTaskRoutes(r *gin.Engine, configStore *ConfigStore, taskRepo TaskRepository, businessStore *BusinessStateStore) {
	tasks := r.Group("/api/tasks")
	tasks.Use(RequireAuth())

	tasks.GET("", func(c *gin.Context) {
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

			c.JSON(http.StatusOK, SuccessResponse("task-list-by-conversation", taskRepo.ListTasksByConversationID(conversationID)))
			return
		}

		c.JSON(http.StatusOK, SuccessResponse("task-list", taskRepo.ListTasks()))
	})

	tasks.GET("/:id", func(c *gin.Context) {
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
		if err != nil {
			c.JSON(http.StatusNotFound, APIResponse{
				Code:      4043,
				Message:   err.Error(),
				RequestID: "task-not-found",
			})
			return
		}

		c.JSON(http.StatusOK, SuccessResponse("task-detail", task))
	})

	tasks.GET("/:id/media", func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4058, Message: "invalid task id", RequestID: "task-media-id-invalid"})
			return
		}
		task, err := taskRepo.FindTask(id)
		if err != nil {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4059, Message: err.Error(), RequestID: "task-media-not-found"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("task-media", gin.H{
			"task_id":       task.ID,
			"result_assets": task.Metadata["result_assets"],
			"compare":       task.Metadata["compare"],
		}))
	})

	tasks.POST("/:id/retry", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4060, Message: "invalid task id", RequestID: "task-retry-id-invalid"})
			return
		}
		task, err := taskRepo.FindTask(id)
		if err != nil {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4061, Message: err.Error(), RequestID: "task-retry-not-found"})
			return
		}
		// 正在执行中的任务不重复触发，避免并发双扣/双跑
		if task.Status == "processing" || task.Status == "retrying" {
			c.JSON(http.StatusConflict, APIResponse{Code: 4090, Message: "任务正在执行中，请稍候", Data: task, RequestID: "task-retry-in-progress"})
			return
		}
		config, cfgErr := configStore.LoadPublicSiteConfig()
		if cfgErr != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5062, Message: cfgErr.Error(), RequestID: "task-retry-config-load-failed"})
			return
		}
		backend, realModel, berr := resolveTaskBackend(config, task.TaskType)
		if berr != nil {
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
		// 失败任务此前已退款，重试需重新计费扣减
		if billingStatus, _ := task.Metadata["billing_status"].(string); billingStatus == "refunded" {
			rebilled, ok, billingErr := businessStore.PrepareTaskForBilling(userID, task, config.OperationsSettings.Billing, auth.Nickname, c.ClientIP())
			if !ok {
				rebilled = taskRepo.UpdateTask(rebilled)
				c.JSON(http.StatusPaymentRequired, APIResponse{Code: 4083, Message: billingErr.Error(), Data: rebilled, RequestID: "task-retry-credit-insufficient"})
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
		task = taskRepo.UpdateTask(task)
		ExecuteTaskAsync(businessStore, taskRepo, task, TaskCompletionOptions{
			UserID:        userID,
			Actor:         auth.Nickname,
			IP:            c.ClientIP(),
			RefundOnFail:  true,
			Notify:        true,
			RecordModel:   true,
			RecordStorage: true,
			RecordAudit:   true,
			RealModel:     realModel,
			ModelBackend:  backend,
		})
		c.JSON(http.StatusAccepted, SuccessResponse("task-retry-accepted", task))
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
				c.JSON(http.StatusPaymentRequired, APIResponse{Code: 4074, Message: billingErr.Error(), Data: task, RequestID: "task-credit-insufficient"})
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
			RecordStorage: true,
			RecordAudit:   true,
		})
		task = taskRepo.UpdateTask(task)
		c.JSON(http.StatusOK, SuccessResponse("task-created", task))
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
		c.JSON(http.StatusOK, SuccessResponse("task-preview-generation-service", preview))
	}

	tasks.POST("/preview-generation-service", previewGenerationService)
	tasks.POST("/preview-sub2api", previewGenerationService)
}
