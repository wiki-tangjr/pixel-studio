package app

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func RegisterAdminOpsRoutes(r *gin.Engine, configStore *ConfigStore, stateStore *RuntimeStateStore, taskRepo TaskRepository) {
	admin := r.Group("/api/admin")
	businessStore := NewBusinessStateStore(stateStore)
	admin.Use(RequireAuthWithStore(businessStore), RequireAdmin())

	admin.GET("/dashboard", func(c *gin.Context) {
		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5030,
				Message:   err.Error(),
				RequestID: "admin-dashboard-config-load-failed",
			})
			return
		}
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5031,
				Message:   err.Error(),
				RequestID: "admin-dashboard-state-load-failed",
			})
			return
		}
		state.Tasks = taskRepo.ListTasks()

		c.JSON(http.StatusOK, SuccessResponse("admin-dashboard", BuildAdminDashboard(config, state)))
	})

	admin.GET("/backups", func(c *gin.Context) {
		backups, err := ListLocalBackups()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5032,
				Message:   err.Error(),
				RequestID: "admin-backups-list-failed",
			})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-backups", backups))
	})

	admin.GET("/artifacts/verification", func(c *gin.Context) {
		config, _, status, err := configStore.LoadConfigCenterState()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5090, Message: safeConfigError(err), RequestID: "admin-artifacts-config-failed"})
			return
		}
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5091, Message: err.Error(), RequestID: "admin-artifacts-state-failed"})
			return
		}
		store := NewBusinessStateStore(stateStore)
		bundle := BuildUATAcceptanceBundle(config, status, state, taskRepo.ListTasks(), stateStore, store.ListPersistedUATRuns(6))
		c.JSON(http.StatusOK, SuccessResponse("admin-artifact-verification", BuildArtifactVerification(&bundle)))
	})

	admin.POST("/backups", func(c *gin.Context) {
		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5033,
				Message:   err.Error(),
				RequestID: "admin-backup-config-load-failed",
			})
			return
		}
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5034,
				Message:   err.Error(),
				RequestID: "admin-backup-state-load-failed",
			})
			return
		}
		state.Tasks = taskRepo.ListTasks()

		backup, err := CreateLocalBackup(config, state, stateStore.DriverName())
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5035,
				Message:   err.Error(),
				RequestID: "admin-backup-create-failed",
			})
			return
		}
		auth, _ := GetAuthContext(c)
		_ = stateStore.Update(func(runtime *RuntimeState) {
			runtime.OperationLogs = append([]OperationLogRecord{{
				ID:        nextOperationLogID(runtime.OperationLogs),
				Actor:     auth.Nickname,
				Action:    "创建备份 " + backup.FileName,
				Module:    "备份中心",
				IP:        c.ClientIP(),
				CreatedAt: time.Now(),
			}}, runtime.OperationLogs...)
			trimRuntimeCollections(runtime)
		})
		c.JSON(http.StatusOK, SuccessResponse("admin-backup-created", backup))
	})

	admin.GET("/persistence-health", func(c *gin.Context) {
		_, _, status, err := configStore.LoadConfigCenterState()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5038,
				Message:   safeConfigError(err),
				RequestID: "admin-persistence-config-load-failed",
			})
			return
		}
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5039,
				Message:   err.Error(),
				RequestID: "admin-persistence-state-load-failed",
			})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-persistence-health", BuildPersistenceHealth(status, state, taskRepo.ListTasks(), stateStore)))
	})

	admin.GET("/users", func(c *gin.Context) {
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5036, Message: err.Error(), RequestID: "admin-users-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-users", state.UserProfiles))
	})

	admin.GET("/orders", func(c *gin.Context) {
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5037, Message: err.Error(), RequestID: "admin-orders-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-orders", state.RechargeOrders))
	})

	admin.GET("/orders/:order_no", func(c *gin.Context) {
		store := NewBusinessStateStore(stateStore)
		for _, order := range store.ListAllRechargeOrders() {
			if order.OrderNo == c.Param("order_no") {
				c.JSON(http.StatusOK, SuccessResponse("admin-order-detail", order))
				return
			}
		}
		c.JSON(http.StatusNotFound, APIResponse{Code: 4077, Message: "订单不存在", RequestID: "admin-order-detail-not-found"})
	})

	admin.PUT("/orders/:order_no/status", func(c *gin.Context) {
		var payload AdminAdjustOrderRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4072, Message: "订单修正参数不正确", RequestID: "admin-order-adjust-invalid"})
			return
		}
		auth, _ := GetAuthContext(c)
		store := NewBusinessStateStore(stateStore)
		record, found, err := store.AdjustRechargeOrder(c.Param("order_no"), payload.Status, payload.Reason, auth.Nickname, c.ClientIP())
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4073, Message: err.Error(), RequestID: "admin-order-adjust-status-invalid"})
			return
		}
		if !found {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4074, Message: "订单不存在", RequestID: "admin-order-adjust-not-found"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-order-adjusted", record))
	})

	admin.GET("/wallet-transactions", func(c *gin.Context) {
		store := NewBusinessStateStore(stateStore)
		c.JSON(http.StatusOK, SuccessResponse("admin-wallet-transactions", store.ListAllWalletTransactions(queryInt(c, "limit", 80))))
	})

	admin.GET("/payment-callbacks", func(c *gin.Context) {
		store := NewBusinessStateStore(stateStore)
		c.JSON(http.StatusOK, SuccessResponse("admin-payment-callbacks", store.ListPaymentCallbacks(queryInt(c, "limit", 80))))
	})

	admin.GET("/model-calls", func(c *gin.Context) {
		store := NewBusinessStateStore(stateStore)
		c.JSON(http.StatusOK, SuccessResponse("admin-model-calls", store.ListModelCalls(queryInt(c, "limit", 80))))
	})

	admin.GET("/notifications", func(c *gin.Context) {
		store := NewBusinessStateStore(stateStore)
		c.JSON(http.StatusOK, SuccessResponse("admin-notifications", store.ListNotifications(queryInt(c, "limit", 80))))
	})

	admin.GET("/core-workflow", func(c *gin.Context) {
		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5075, Message: err.Error(), RequestID: "admin-core-workflow-config-failed"})
			return
		}
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5076, Message: err.Error(), RequestID: "admin-core-workflow-state-failed"})
			return
		}
		state.Tasks = taskRepo.ListTasks()
		store := NewBusinessStateStore(stateStore)
		c.JSON(http.StatusOK, SuccessResponse("admin-core-workflow", store.BuildCoreWorkflowSummary(config, state)))
	})

	admin.POST("/core-workflow/sandbox-run", func(c *gin.Context) {
		var payload struct {
			ProviderID string            `json:"provider_id"`
			Amount     float64           `json:"amount"`
			Task       CreateTaskRequest `json:"task"`
		}
		_ = c.ShouldBindJSON(&payload)
		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5078, Message: err.Error(), RequestID: "admin-core-sandbox-config-failed"})
			return
		}
		if !PaymentSandboxRuntimeEnabled(config) {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4078, Message: "支付沙箱未开启", RequestID: "admin-core-sandbox-payment-disabled"})
			return
		}
		auth, _ := GetAuthContext(c)
		store := NewBusinessStateStore(stateStore)
		result := store.RunSandboxWorkflow(2, payload.ProviderID, payload.Amount, payload.Task, config, taskRepo, auth.Nickname, c.ClientIP())
		c.JSON(http.StatusOK, SuccessResponse("admin-core-sandbox-run", result))
	})

	admin.GET("/uat", func(c *gin.Context) {
		config, _, status, err := configStore.LoadConfigCenterState()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5080, Message: err.Error(), RequestID: "admin-uat-config-failed"})
			return
		}
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5081, Message: err.Error(), RequestID: "admin-uat-state-failed"})
			return
		}
		store := NewBusinessStateStore(stateStore)
		c.JSON(http.StatusOK, SuccessResponse("admin-uat", BuildUATPanel(config, status, state, taskRepo.ListTasks(), stateStore.DriverName(), store.ListPersistedUATRuns(6))))
	})

	admin.GET("/uat/consistency", func(c *gin.Context) {
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5082, Message: err.Error(), RequestID: "admin-uat-consistency-state-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-uat-consistency", BuildUATConsistencyChecks(state, taskRepo.ListTasks())))
	})

	admin.POST("/uat/prepare", func(c *gin.Context) {
		config, _, status, err := configStore.LoadConfigCenterState()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5083, Message: err.Error(), RequestID: "admin-uat-prepare-config-failed"})
			return
		}
		if !PaymentSandboxRuntimeEnabled(config) {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4082, Message: "支付沙箱未开启", RequestID: "admin-uat-payment-disabled"})
			return
		}
		auth, _ := GetAuthContext(c)
		store := NewBusinessStateStore(stateStore)
		run := store.RunUATScenario(config, taskRepo, auth.Nickname, c.ClientIP())
		state, _ := stateStore.Load()
		panel := BuildUATPanel(config, status, state, taskRepo.ListTasks(), stateStore.DriverName(), store.ListPersistedUATRuns(6))
		c.JSON(http.StatusOK, SuccessResponse("admin-uat-prepared", gin.H{
			"run":   run,
			"panel": panel,
		}))
	})

	admin.POST("/uat/cleanup", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		store := NewBusinessStateStore(stateStore)
		result, taskIDs := store.CleanupUATData(taskRepo.ListTasks(), auth.Nickname, c.ClientIP())
		for _, id := range taskIDs {
			taskRepo.DeleteTask(id)
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-uat-cleaned", result))
	})

	admin.POST("/uat/repair-ledger", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		store := NewBusinessStateStore(stateStore)
		result := store.RepairPaidOrderLedger(auth.Nickname, c.ClientIP())
		c.JSON(http.StatusOK, SuccessResponse("admin-uat-ledger-repaired", result))
	})

	admin.GET("/uat/report", func(c *gin.Context) {
		config, _, status, err := configStore.LoadConfigCenterState()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5084, Message: err.Error(), RequestID: "admin-uat-report-config-failed"})
			return
		}
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5085, Message: err.Error(), RequestID: "admin-uat-report-state-failed"})
			return
		}
		store := NewBusinessStateStore(stateStore)
		panel := BuildUATPanel(config, status, state, taskRepo.ListTasks(), stateStore.DriverName(), store.ListPersistedUATRuns(6))
		now := time.Now()
		c.JSON(http.StatusOK, SuccessResponse("admin-uat-report", UATReportResponse{
			FileName:    "uat-report-" + now.Format("20060102-150405") + ".txt",
			Content:     BuildUATReportText(panel),
			Snapshot:    &panel,
			GeneratedAt: now,
		}))
	})

	admin.GET("/uat/acceptance-report", func(c *gin.Context) {
		config, _, status, err := configStore.LoadConfigCenterState()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5086, Message: err.Error(), RequestID: "admin-uat-acceptance-config-failed"})
			return
		}
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5087, Message: err.Error(), RequestID: "admin-uat-acceptance-state-failed"})
			return
		}
		store := NewBusinessStateStore(stateStore)
		c.JSON(http.StatusOK, SuccessResponse("admin-uat-acceptance-report", BuildUATAcceptanceReport(config, status, state, taskRepo.ListTasks(), stateStore, store.ListPersistedUATRuns(6))))
	})

	admin.GET("/uat/acceptance-bundle", func(c *gin.Context) {
		config, _, status, err := configStore.LoadConfigCenterState()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5088, Message: err.Error(), RequestID: "admin-uat-bundle-config-failed"})
			return
		}
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5089, Message: err.Error(), RequestID: "admin-uat-bundle-state-failed"})
			return
		}
		store := NewBusinessStateStore(stateStore)
		c.JSON(http.StatusOK, SuccessResponse("admin-uat-acceptance-bundle", BuildUATAcceptanceBundle(config, status, state, taskRepo.ListTasks(), stateStore, store.ListPersistedUATRuns(6))))
	})

	admin.POST("/tasks/:id/retry", func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4075, Message: "任务 ID 不正确", RequestID: "admin-task-retry-id-invalid"})
			return
		}
		task, err := taskRepo.FindTask(id)
		if err != nil {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4076, Message: "任务不存在", RequestID: "admin-task-retry-not-found"})
			return
		}
		// 执行中任务重试会与在飞 goroutine 并发双跑；已成功任务重试会用沙箱占位覆盖已交付结果。两者均拒绝。
		if task.Status == "processing" || task.Status == "retrying" {
			c.JSON(http.StatusConflict, APIResponse{Code: 4093, Message: "任务正在执行中，请稍候再重试", Data: task, RequestID: "admin-task-retry-in-progress"})
			return
		}
		if task.Status == "succeeded" {
			c.JSON(http.StatusConflict, APIResponse{Code: 4094, Message: "任务已成功，重试会覆盖已交付结果；如需重做请新建任务", Data: task, RequestID: "admin-task-retry-already-succeeded"})
			return
		}
		auth, _ := GetAuthContext(c)
		store := NewBusinessStateStore(stateStore)
		task = store.RetryTask(task, auth.Nickname, c.ClientIP())
		task = taskRepo.UpdateTask(task)
		c.JSON(http.StatusOK, SuccessResponse("admin-task-retried", task))
	})

	admin.GET("/payment/dashboard", func(c *gin.Context) {
		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5044, Message: err.Error(), RequestID: "admin-payment-config-load-failed"})
			return
		}
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5045, Message: err.Error(), RequestID: "admin-payment-state-load-failed"})
			return
		}
		total := 0.0
		for _, order := range state.RechargeOrders {
			total += order.Amount
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-payment-dashboard", gin.H{
			"providers": config.OperationsSettings.Payment.Providers,
			"orders":    len(state.RechargeOrders),
			"amount":    total,
		}))
	})

	admin.GET("/agents", func(c *gin.Context) {
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5038, Message: err.Error(), RequestID: "admin-agents-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-agents", gin.H{
			"agents":       state.AgentProfiles,
			"customers":    state.AgentCustomers,
			"domains":      state.AgentDomains,
			"applications": state.AgentApplications,
		}))
	})

	admin.GET("/agent-applications", func(c *gin.Context) {
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5054, Message: err.Error(), RequestID: "admin-agent-applications-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-agent-applications", state.AgentApplications))
	})

	reviewAgentApplication := func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4068, Message: "invalid application id", RequestID: "admin-agent-application-id-invalid"})
			return
		}
		var payload ReviewAgentApplicationRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4069, Message: err.Error(), RequestID: "admin-agent-application-review-invalid"})
			return
		}
		store := NewBusinessStateStore(stateStore)
		record, found := store.ReviewAgentApplication(id, payload, "平台管理员")
		if !found {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4070, Message: "application not found", RequestID: "admin-agent-application-not-found"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-agent-application-reviewed", record))
	}
	admin.PUT("/agent-applications/:id/review", reviewAgentApplication)
	admin.POST("/agent-applications/:id/review", reviewAgentApplication)

	admin.GET("/agents/:id", func(c *gin.Context) {
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5046, Message: err.Error(), RequestID: "admin-agent-load-failed"})
			return
		}
		for _, item := range state.AgentProfiles {
			if c.Param("id") == fmt.Sprintf("%d", item.ID) {
				c.JSON(http.StatusOK, SuccessResponse("admin-agent-detail", item))
				return
			}
		}
		c.JSON(http.StatusNotFound, APIResponse{Code: 4065, Message: "agent not found", RequestID: "admin-agent-not-found"})
	})

	admin.GET("/agent-domains", func(c *gin.Context) {
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5047, Message: err.Error(), RequestID: "admin-agent-domains-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-agent-domains", state.AgentDomains))
	})

	admin.GET("/affiliate/records", func(c *gin.Context) {
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5039, Message: err.Error(), RequestID: "admin-affiliate-records-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-affiliate-records", gin.H{
			"records":   state.AffiliateRecords,
			"withdraws": state.Withdraws,
		}))
	})

	// 提现审批出金状态机：approve(通过) / pay(标记打款) / reject(驳回，自动释放占用余额)。
	admin.POST("/withdraws/:id/review", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4067, Message: "invalid withdraw id", RequestID: "admin-withdraw-id-invalid"})
			return
		}
		var payload struct {
			Action string `json:"action"`
		}
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4068, Message: err.Error(), RequestID: "admin-withdraw-review-invalid"})
			return
		}
		record, reviewErr := NewBusinessStateStore(stateStore).ReviewWithdraw(id, payload.Action, auth.Nickname, c.ClientIP())
		if reviewErr != nil {
			c.JSON(http.StatusConflict, APIResponse{Code: 4069, Message: reviewErr.Error(), RequestID: "admin-withdraw-review-rejected"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-withdraw-reviewed", record))
	})

	admin.GET("/affiliate/rules", func(c *gin.Context) {
		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5048, Message: err.Error(), RequestID: "admin-affiliate-rules-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-affiliate-rules", config.OperationsSettings.Commission))
	})

	admin.PUT("/affiliate/rules", func(c *gin.Context) {
		var payload CommissionSettingsConfig
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4066, Message: err.Error(), RequestID: "admin-affiliate-rules-invalid"})
			return
		}
		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5049, Message: err.Error(), RequestID: "admin-affiliate-rules-config-load-failed"})
			return
		}
		config.OperationsSettings.Commission = payload
		if err := configStore.SavePublicSiteConfig(config); err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5050, Message: err.Error(), RequestID: "admin-affiliate-rules-save-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-affiliate-rules-updated", payload))
	})

	admin.GET("/affiliate/withdraws", func(c *gin.Context) {
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5051, Message: err.Error(), RequestID: "admin-affiliate-withdraws-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-affiliate-withdraws", state.Withdraws))
	})

	admin.GET("/tasks", func(c *gin.Context) {
		statusFilter := c.Query("status")
		taskTypeFilter := c.Query("task_type")
		page := queryInt(c, "page", 1)
		pageSize := queryInt(c, "page_size", 10)
		if page < 1 {
			page = 1
		}
		if pageSize < 1 || pageSize > 100 {
			pageSize = 10
		}
		filtered := make([]TaskRecord, 0)
		for _, task := range taskRepo.ListTasks() {
			if statusFilter != "" && task.Status != statusFilter {
				continue
			}
			if taskTypeFilter != "" && task.TaskType != taskTypeFilter {
				continue
			}
			filtered = append(filtered, task)
		}
		total := len(filtered)
		start := (page - 1) * pageSize
		if start > total {
			start = total
		}
		end := start + pageSize
		if end > total {
			end = total
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-tasks", gin.H{
			"items":     filtered[start:end],
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		}))
	})

	admin.GET("/tasks/export", func(c *gin.Context) {
		var builder strings.Builder
		builder.WriteString("id,task_type,status,resolution,generate_count,backend_name,created_at\n")
		for _, task := range taskRepo.ListTasks() {
			builder.WriteString(fmt.Sprintf("%d,%s,%s,%s,%d,%s,%s\n",
				task.ID,
				task.TaskType,
				task.Status,
				task.Resolution,
				task.GenerateNum,
				task.BackendName,
				task.CreatedAt.Format(time.RFC3339),
			))
		}
		c.Header("Content-Disposition", "attachment; filename=tasks.csv")
		c.Data(http.StatusOK, "text/csv; charset=utf-8", []byte(builder.String()))
	})

	admin.GET("/templates", func(c *gin.Context) {
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5040, Message: err.Error(), RequestID: "admin-templates-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-templates", state.PromptTemplates))
	})

	admin.PUT("/templates/:id", func(c *gin.Context) {
		var payload SavePromptTemplateRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4067, Message: err.Error(), RequestID: "admin-template-update-invalid"})
			return
		}
		store := NewBusinessStateStore(stateStore)
		c.JSON(http.StatusOK, SuccessResponse("admin-template-updated", store.SavePromptTemplate(payload)))
	})

	admin.GET("/showcases", func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("admin-showcases", DefaultShowcases()))
	})

	admin.GET("/providers", func(c *gin.Context) {
		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5052, Message: err.Error(), RequestID: "admin-providers-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-providers", config.ModelRouting.Backends))
	})

	admin.GET("/models", func(c *gin.Context) {
		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5053, Message: err.Error(), RequestID: "admin-models-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-models", config.ModelRouting.Backends))
	})

	admin.POST("/templates", func(c *gin.Context) {
		var payload SavePromptTemplateRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4041, Message: err.Error(), RequestID: "admin-template-invalid"})
			return
		}
		store := NewBusinessStateStore(stateStore)
		c.JSON(http.StatusOK, SuccessResponse("admin-template-created", store.SavePromptTemplate(payload)))
	})

	admin.GET("/logs", func(c *gin.Context) {
		state, err := stateStore.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5042, Message: err.Error(), RequestID: "admin-logs-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-logs", state.OperationLogs))
	})

	admin.GET("/roles", func(c *gin.Context) {
		store := NewBusinessStateStore(stateStore)
		c.JSON(http.StatusOK, SuccessResponse("admin-roles", store.ListRoles()))
	})

	admin.PUT("/roles/:key", func(c *gin.Context) {
		var payload SaveRoleRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4071, Message: err.Error(), RequestID: "admin-role-update-invalid"})
			return
		}
		payload.Key = c.Param("key")
		store := NewBusinessStateStore(stateStore)
		c.JSON(http.StatusOK, SuccessResponse("admin-role-updated", store.SaveRole(payload)))
	})

	admin.GET("/risk-control", func(c *gin.Context) {
		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5043, Message: err.Error(), RequestID: "admin-risk-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-risk-control", gin.H{
			"content_review_enabled":     config.OperationsSettings.Compliance.ContentReviewEnabled,
			"human_verification_enabled": config.OperationsSettings.Auth.HumanVerificationEnabled,
			"audit_log_retention_days":   config.OperationsSettings.Compliance.AuditLogRetentionDays,
			"report_entry_enabled":       config.OperationsSettings.Compliance.ReportEntryEnabled,
			"sms_verify_enabled":         config.OperationsSettings.Auth.SMSVerifyEnabled,
		}))
	})
}

func BuildAdminDashboard(config PublicSiteConfig, state RuntimeState) map[string]interface{} {
	totalRecharge := 0.0
	for _, order := range state.RechargeOrders {
		totalRecharge += order.Amount
	}

	succeededTasks := 0
	queuedTasks := 0
	for _, task := range state.Tasks {
		switch task.Status {
		case "succeeded":
			succeededTasks++
		case "pending", "queued", "processing", "retrying":
			queuedTasks++
		}
	}
	failedTasks := countTasksByStatus(state.Tasks, "failed")
	consumedCredits := 0.0
	rechargedCredits := 0.0
	for _, txn := range state.WalletTransactions {
		switch txn.Type {
		case "consume":
			consumedCredits += -txn.Amount
		case "recharge":
			rechargedCredits += txn.Amount
		}
	}

	enabledBackends := 0
	for _, backend := range config.ModelRouting.Backends {
		if backend.Enabled {
			enabledBackends++
		}
	}

	return map[string]interface{}{
		"overview": map[string]interface{}{
			"users":             len(state.UserProfiles),
			"wallets":           len(state.Wallets),
			"conversations":     len(state.Conversations),
			"tasks":             len(state.Tasks),
			"succeeded_tasks":   succeededTasks,
			"queued_tasks":      queuedTasks,
			"failed_tasks":      failedTasks,
			"recharge_orders":   len(state.RechargeOrders),
			"total_recharge":    totalRecharge,
			"consumed_credits":  consumedCredits,
			"recharged_credits": rechargedCredits,
			"agents":            len(state.AgentProfiles),
			"agent_customers":   len(state.AgentCustomers),
			"external_keys":     len(state.ExternalKeys),
			"affiliate_records": len(state.AffiliateRecords),
			"templates":         len(state.PromptTemplates),
			"operation_logs":    len(state.OperationLogs),
			"payment_callbacks": len(state.PaymentCallbacks),
			"model_calls":       len(state.ModelCalls),
			"notifications":     len(state.Notifications),
			"enabled_backends":  enabledBackends,
			"pricing_rules":     len(config.OperationsSettings.Billing.PricingRules),
			"storage_driver":    CurrentStorageDriver(),
			"generated_at":      time.Now(),
		},
		"operations":            config.OperationsSettings,
		"model_routing_preview": PreviewBackendSelection(config.ModelRouting),
		"recent_tasks":          firstTasks(state.Tasks, 6),
		"recent_orders":         firstRechargeOrders(state.RechargeOrders, 6),
	}
}

type LocalBackupRecord struct {
	FileName         string    `json:"file_name"`
	Path             string    `json:"-"`
	Kind             string    `json:"kind"`
	StorageDriver    string    `json:"storage_driver"`
	StateStoreDriver string    `json:"state_store_driver"`
	ChecksumSHA256   string    `json:"checksum_sha256"`
	SizeBytes        int64     `json:"size_bytes"`
	CreatedAt        time.Time `json:"created_at"`
}

func CreateLocalBackup(config PublicSiteConfig, state RuntimeState, stateStoreDriver string) (LocalBackupRecord, error) {
	backupDir := localBackupDirPath()
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return LocalBackupRecord{}, err
	}

	now := time.Now()
	fileName := "backup-" + time.Now().Format("20060102-150405") + ".json"
	path := filepath.Join(backupDir, fileName)
	metadata := map[string]interface{}{
		"kind":               "runtime-snapshot",
		"version":            "local-dev-v1",
		"environment":        AppEnv(),
		"storage_driver":     CurrentStorageDriver(),
		"state_store_driver": stateStoreDriver,
		"created_at":         now,
		"counts": map[string]int{
			"tasks":             len(state.Tasks),
			"users":             len(state.UserProfiles),
			"orders":            len(state.RechargeOrders),
			"wallets":           len(state.Wallets),
			"wallet_txns":       len(state.WalletTransactions),
			"payment_callbacks": len(state.PaymentCallbacks),
			"model_calls":       len(state.ModelCalls),
			"notifications":     len(state.Notifications),
			"operation_logs":    len(state.OperationLogs),
		},
	}
	payload := map[string]interface{}{
		"created_at": now,
		"version":    "local-dev-v1",
		"metadata":   metadata,
		"config":     config,
		"state":      state,
	}

	bytes, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return LocalBackupRecord{}, err
	}
	payloadChecksum := fmt.Sprintf("%x", sha256.Sum256(bytes))
	payload["payload_checksum_sha256"] = payloadChecksum
	bytes, err = json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return LocalBackupRecord{}, err
	}
	fileChecksum := fmt.Sprintf("%x", sha256.Sum256(bytes))
	if err := os.WriteFile(path, bytes, 0o644); err != nil {
		return LocalBackupRecord{}, err
	}
	if err := writeLocalArtifactManifest(path, "runtime-snapshot"); err != nil {
		return LocalBackupRecord{}, err
	}

	info, err := os.Stat(path)
	if err != nil {
		return LocalBackupRecord{}, err
	}
	return LocalBackupRecord{
		FileName:         fileName,
		Path:             path,
		Kind:             "runtime-snapshot",
		StorageDriver:    CurrentStorageDriver(),
		StateStoreDriver: stateStoreDriver,
		ChecksumSHA256:   fileChecksum,
		SizeBytes:        info.Size(),
		CreatedAt:        info.ModTime(),
	}, nil
}

func ListLocalBackups() ([]LocalBackupRecord, error) {
	backupDir := localBackupDirPath()
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(backupDir)
	if err != nil {
		return nil, err
	}

	records := make([]LocalBackupRecord, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") || strings.HasSuffix(entry.Name(), ".manifest.json") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		path := filepath.Join(backupDir, entry.Name())
		checksum, metadata := inspectLocalBackup(path)
		records = append(records, LocalBackupRecord{
			FileName:         entry.Name(),
			Path:             path,
			Kind:             metadataString(metadata, "kind"),
			StorageDriver:    metadataString(metadata, "storage_driver"),
			StateStoreDriver: metadataString(metadata, "state_store_driver"),
			ChecksumSHA256:   checksum,
			SizeBytes:        info.Size(),
			CreatedAt:        info.ModTime(),
		})
	}
	sort.SliceStable(records, func(i, j int) bool {
		return records[i].CreatedAt.After(records[j].CreatedAt)
	})
	return records, nil
}

func inspectLocalBackup(path string) (string, map[string]interface{}) {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return "", nil
	}
	checksum := fmt.Sprintf("%x", sha256.Sum256(bytes))
	var payload map[string]interface{}
	if err := json.Unmarshal(bytes, &payload); err != nil {
		return checksum, nil
	}
	metadata, _ := payload["metadata"].(map[string]interface{})
	return checksum, metadata
}

func firstTasks(items []TaskRecord, limit int) []TaskRecord {
	if len(items) <= limit {
		return items
	}
	return items[:limit]
}

func firstRechargeOrders(items []RechargeOrderRecord, limit int) []RechargeOrderRecord {
	if len(items) <= limit {
		return items
	}
	return items[:limit]
}

func queryInt(c *gin.Context, key string, fallback int) int {
	raw := c.Query(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}
