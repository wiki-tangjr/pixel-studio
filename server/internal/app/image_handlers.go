package app

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func RegisterImageRoutes(r *gin.Engine, configStore *ConfigStore, taskRepo TaskRepository, businessStore *BusinessStateStore) {
	image := r.Group("/api/image")
	image.Use(RequireAuthWithStore(businessStore))

	create := func(taskType string) gin.HandlerFunc {
		return func(c *gin.Context) {
			auth, _ := GetAuthContext(c)
			var payload CreateTaskRequest
			if err := c.ShouldBindJSON(&payload); err != nil {
				c.JSON(http.StatusBadRequest, APIResponse{Code: 4057, Message: err.Error(), RequestID: "image-task-invalid"})
				return
			}

			config, err := configStore.LoadPublicSiteConfig()
			if err != nil {
				c.JSON(http.StatusInternalServerError, APIResponse{Code: 5057, Message: err.Error(), RequestID: "image-task-config-load-failed"})
				return
			}

			payload.TaskType = taskType
			payload.Billing = config.OperationsSettings.Billing
			if err := applyGenerationPolicy(&payload, config.OperationsSettings.Generation); err != nil {
				c.JSON(http.StatusBadRequest, APIResponse{Code: 4074, Message: err.Error(), RequestID: "image-generation-policy-invalid"})
				return
			}
			if config.OperationsSettings.Generation.PromptModerationEnabled && containsSensitiveWord(payload.Prompt, config.OperationsSettings.Security.SensitiveWords) {
				c.JSON(http.StatusBadRequest, APIResponse{Code: 4075, Message: "提示词包含不可用内容", RequestID: "image-prompt-sensitive"})
				return
			}
			backend, realModel, err := resolveTaskBackend(config, taskType)
			if err != nil {
				c.JSON(http.StatusInternalServerError, APIResponse{Code: 5058, Message: err.Error(), RequestID: "image-task-backend-not-found"})
				return
			}
			payload.BackendID = backend.ID
			payload.BackendName = backend.Name
			payload.BackendType = backend.BackendType
			payload.Endpoint = backend.BaseURL
			payload.UserID = auth.UserID

			if businessStore.RealNameRequired(auth.UserID, config.OperationsSettings.RealName, "first_generate") {
				c.JSON(http.StatusForbidden, APIResponse{Code: 4075, Message: "请先完成实名认证后再生成", RequestID: "realname-required-generate"})
				return
			}
			task := taskRepo.CreateTask(payload)
			prepared, ok, billingErr := businessStore.PrepareTaskForBilling(auth.UserID, task, config.OperationsSettings.Billing, auth.Nickname, c.ClientIP())
			if !ok {
				task = taskRepo.UpdateTask(prepared)
				c.JSON(http.StatusPaymentRequired, APIResponse{Code: 4081, Message: billingErr.Error(), Data: sanitizeTaskForUser(task), RequestID: "image-credit-insufficient"})
				return
			}
			effectiveBackend := backend
			membership := businessStore.CurrentMembership(auth.UserID, config.OperationsSettings.Membership)
			opts := TaskCompletionOptions{
				UserID:           auth.UserID,
				Actor:            auth.Nickname,
				IP:               c.ClientIP(),
				RefundOnFail:     true,
				Notify:           true,
				RecordModel:      true,
				RecordStorage:    true,
				RecordAudit:      true,
				RealModel:        realModel,
				ModelBackend:     effectiveBackend,
				Watermark:        config.OperationsSettings.Watermark,
				Moderation:       config.OperationsSettings.Moderation,
				SensitiveWords:   config.OperationsSettings.Security.SensitiveWords,
				QueuePriority:    membership.QueuePriority,
				ConcurrencyLimit: membership.ConcurrencyLimit,
			}
			// 异步：先置「生成中」立即返回，后台执行，前端轮询 /api/tasks/:id
			if prepared.Metadata == nil {
				prepared.Metadata = map[string]interface{}{}
			}
			prepared.Status = "processing"
			prepared.Metadata["workflow_status"] = "processing"
			prepared.Metadata["processing_started_at"] = time.Now()
			prepared = taskRepo.UpdateTask(prepared)
			ExecuteTaskAsync(businessStore, taskRepo, prepared, opts)
			c.JSON(http.StatusAccepted, SuccessResponse("image-task-accepted", sanitizeTaskForUser(prepared)))
		}
	}

	image.POST("/generate", create("image_generate"))
	image.POST("/image-to-image", create("image_to_image"))
	image.POST("/ecommerce", create("ecommerce_image"))
	image.POST("/edit", create("image_edit"))
	image.POST("/inpaint", create("inpaint"))
	image.POST("/upscale", create("image_upscale"))
	image.POST("/repair", create("image_edit"))
	image.POST("/restore", create("image_edit"))
	image.POST("/remove-background", create("background_replace"))
	image.POST("/background-replace", create("background_replace"))
}
