package app

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func RegisterConversationRoutes(r *gin.Engine, configStore *ConfigStore, conversationRepo ConversationRepository, taskRepo TaskRepository, businessStore *BusinessStateStore) {
	conversations := r.Group("/api/conversations")
	conversations.Use(RequireAuthWithStore(businessStore))

	conversations.GET("", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		// 仅返回当前用户自己的会话，绝不返回全站会话（防跨租户数据泄露）。
		c.JSON(http.StatusOK, SuccessResponse("conversation-list", conversationRepo.ListConversationsByUserID(auth.UserID)))
	})

	conversations.POST("", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload CreateConversationRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4005,
				Message:   err.Error(),
				RequestID: "conversation-create-invalid",
			})
			return
		}

		// 归属由登录态注入，client 无法伪造。
		payload.UserID = auth.UserID
		record := conversationRepo.CreateConversation(payload)
		c.JSON(http.StatusOK, SuccessResponse("conversation-created", record))
	})

	conversations.GET("/:id", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4006,
				Message:   "invalid conversation id",
				RequestID: "conversation-id-invalid",
			})
			return
		}

		record, found := conversationRepo.FindConversation(id)
		if !found || !conversationOwnedBy(record, auth.UserID) {
			// 非本人会话一律按「不存在」处理，避免泄露他人会话是否存在（防 ID 枚举）。
			c.JSON(http.StatusNotFound, APIResponse{
				Code:      4041,
				Message:   "conversation not found",
				RequestID: "conversation-not-found",
			})
			return
		}

		c.JSON(http.StatusOK, SuccessResponse("conversation-detail", gin.H{
			"conversation": record,
			"messages":     conversationRepo.ListMessages(id),
			"tasks":        sanitizeTasksForUser(taskRepo.ListTasksByConversationID(id)),
		}))
	})

	conversations.GET("/:id/messages", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4011,
				Message:   "invalid conversation id",
				RequestID: "conversation-messages-id-invalid",
			})
			return
		}

		record, found := conversationRepo.FindConversation(id)
		if !found || !conversationOwnedBy(record, auth.UserID) {
			c.JSON(http.StatusNotFound, APIResponse{
				Code:      4044,
				Message:   "conversation not found",
				RequestID: "conversation-messages-not-found",
			})
			return
		}

		c.JSON(http.StatusOK, SuccessResponse("conversation-messages", conversationRepo.ListMessages(id)))
	})

	conversations.POST("/:id/messages", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4012,
				Message:   "invalid conversation id",
				RequestID: "conversation-message-create-id-invalid",
			})
			return
		}

		record, found := conversationRepo.FindConversation(id)
		if !found || !conversationOwnedBy(record, auth.UserID) {
			c.JSON(http.StatusNotFound, APIResponse{
				Code:      4045,
				Message:   "conversation not found",
				RequestID: "conversation-message-create-not-found",
			})
			return
		}

		var payload AddConversationMessageRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4013,
				Message:   err.Error(),
				RequestID: "conversation-message-create-invalid",
			})
			return
		}

		message := conversationRepo.AddMessage(id, payload)
		c.JSON(http.StatusOK, SuccessResponse("conversation-message-created", message))
	})

	conversations.POST("/:id/generate", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4007,
				Message:   "invalid conversation id",
				RequestID: "conversation-generate-id-invalid",
			})
			return
		}

		record, found := conversationRepo.FindConversation(id)
		if !found || !conversationOwnedBy(record, auth.UserID) {
			c.JSON(http.StatusNotFound, APIResponse{
				Code:      4042,
				Message:   "conversation not found",
				RequestID: "conversation-generate-not-found",
			})
			return
		}

		var payload CreateTaskRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4008,
				Message:   err.Error(),
				RequestID: "conversation-generate-invalid",
			})
			return
		}

		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5012,
				Message:   err.Error(),
				RequestID: "conversation-generate-config-load-failed",
			})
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
				Code:      5013,
				Message:   err.Error(),
				RequestID: "conversation-generate-backend-not-found",
			})
			return
		}

		payload.ConversationID = id
		payload.Billing = config.OperationsSettings.Billing
		if err := applyGenerationPolicy(&payload, config.OperationsSettings.Generation); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4078, Message: err.Error(), RequestID: "conversation-generation-policy-invalid"})
			return
		}
		if config.OperationsSettings.Generation.PromptModerationEnabled && containsSensitiveWord(payload.Prompt, config.OperationsSettings.Security.SensitiveWords) {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4079, Message: "提示词包含不可用内容", RequestID: "conversation-prompt-sensitive"})
			return
		}
		payload.BackendID = backend.ID
		payload.BackendName = backend.Name
		payload.BackendType = backend.BackendType
		payload.Endpoint = backend.BaseURL
		payload.UserID = auth.UserID
		task := taskRepo.CreateTask(payload)
		prepared, ok, billingErr := businessStore.PrepareTaskForBilling(auth.UserID, task, config.OperationsSettings.Billing, auth.Nickname, c.ClientIP())
		if !ok {
			task = taskRepo.UpdateTask(prepared)
			c.JSON(http.StatusPaymentRequired, APIResponse{Code: 4080, Message: billingErr.Error(), Data: sanitizeTaskForUser(task), RequestID: "conversation-credit-insufficient"})
			return
		}
		task = businessStore.FinalizeTaskExecution(prepared, TaskCompletionOptions{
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
		c.JSON(http.StatusOK, SuccessResponse("conversation-generate-created", sanitizeTaskForUser(task)))
	})

	conversations.POST("/:id/refine", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4014,
				Message:   "invalid conversation id",
				RequestID: "conversation-refine-id-invalid",
			})
			return
		}

		record, found := conversationRepo.FindConversation(id)
		if !found || !conversationOwnedBy(record, auth.UserID) {
			c.JSON(http.StatusNotFound, APIResponse{
				Code:      4046,
				Message:   "conversation not found",
				RequestID: "conversation-refine-not-found",
			})
			return
		}

		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5010,
				Message:   err.Error(),
				RequestID: "conversation-refine-config-load-failed",
			})
			return
		}

		backend, err := PickBackend(config.ModelRouting, "text_assist")
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5011,
				Message:   err.Error(),
				RequestID: "conversation-refine-backend-not-found",
			})
			return
		}

		payload := BuildTextAssistPayload(conversationRepo.ListMessages(id), backend)
		c.JSON(http.StatusOK, SuccessResponse("conversation-refine-preview", payload))
	})
}

// conversationOwnedBy 判断会话是否归属当前登录用户。userID<=0（未登录/游客）一律视为无权访问；
// 历史无归属（UserID==0）的旧会话对任何用户都不可访问（安全默认）。
func conversationOwnedBy(record ConversationRecord, userID int64) bool {
	return userID > 0 && record.UserID == userID
}
