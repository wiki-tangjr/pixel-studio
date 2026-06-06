package app

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 文字工作台 + 一句话建站：均走文本/代码模型(text_assist 节点 + /v1/chat/completions)，异步执行。
func RegisterTextRoutes(r *gin.Engine, configStore *ConfigStore, taskRepo TaskRepository, businessStore *BusinessStateStore) {
	grp := r.Group("/api")
	grp.Use(RequireAuth())

	create := func(taskType string) gin.HandlerFunc {
		return func(c *gin.Context) {
			auth, _ := GetAuthContext(c)
			var payload CreateTaskRequest
			if err := c.ShouldBindJSON(&payload); err != nil {
				c.JSON(http.StatusBadRequest, APIResponse{Code: 4091, Message: err.Error(), RequestID: "text-task-invalid"})
				return
			}
			config, err := configStore.LoadPublicSiteConfig()
			if err != nil {
				c.JSON(http.StatusInternalServerError, APIResponse{Code: 5091, Message: err.Error(), RequestID: "text-task-config-load-failed"})
				return
			}
			payload.TaskType = taskType
			payload.UserID = auth.UserID
			payload.Billing = config.OperationsSettings.Billing
			if config.OperationsSettings.Generation.PromptModerationEnabled && containsSensitiveWord(payload.Prompt, config.OperationsSettings.Security.SensitiveWords) {
				c.JSON(http.StatusBadRequest, APIResponse{Code: 4092, Message: "提示词包含不可用内容", RequestID: "text-prompt-sensitive"})
				return
			}
			backend, err := PickBackend(config.ModelRouting, "text_assist")
			if err != nil {
				c.JSON(http.StatusInternalServerError, APIResponse{Code: 5092, Message: err.Error(), RequestID: "text-backend-not-found"})
				return
			}
			payload.BackendID = backend.ID
			payload.BackendName = backend.Name
			payload.BackendType = backend.BackendType
			payload.Endpoint = backend.BaseURL

			task := taskRepo.CreateTask(payload)
			prepared, ok, billingErr := businessStore.PrepareTaskForBilling(auth.UserID, task, config.OperationsSettings.Billing, auth.Nickname, c.ClientIP())
			if !ok {
				prepared = taskRepo.UpdateTask(prepared)
				c.JSON(http.StatusPaymentRequired, APIResponse{Code: 4082, Message: billingErr.Error(), Data: prepared, RequestID: "text-credit-insufficient"})
				return
			}
			effectiveBackend := backend
			if effectiveBackend.APIKey == "" {
				effectiveBackend.APIKey = config.OperationsSettings.Sub2API.APIKey
			}
			if effectiveBackend.BaseURL == "" {
				effectiveBackend.BaseURL = config.OperationsSettings.Sub2API.TextBaseURL
			}
			realModel := config.OperationsSettings.ExternalServices.ModelServiceEnabled || EnvBool("MODEL_SERVICE_ENABLED", false)
			opts := TaskCompletionOptions{
				UserID:        auth.UserID,
				Actor:         auth.Nickname,
				IP:            c.ClientIP(),
				RefundOnFail:  true,
				Notify:        true,
				RecordModel:   true,
				RecordStorage: true,
				RecordAudit:   true,
				RealModel:     realModel,
				ModelBackend:  effectiveBackend,
			}
			if prepared.Metadata == nil {
				prepared.Metadata = map[string]interface{}{}
			}
			prepared.Status = "processing"
			prepared.Metadata["workflow_status"] = "processing"
			prepared = taskRepo.UpdateTask(prepared)
			ExecuteTaskAsync(businessStore, taskRepo, prepared, opts)
			c.JSON(http.StatusAccepted, SuccessResponse(taskType+"-accepted", prepared))
		}
	}

	grp.POST("/text/generate", create("text_generate")) // 文字工作台
	grp.POST("/web/generate", create("web_generate"))    // 一句话建站
}
