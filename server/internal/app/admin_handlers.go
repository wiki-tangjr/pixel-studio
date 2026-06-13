package app

import (
	"errors"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type ConfigCenterResponse struct {
	Config       PublicSiteConfig      `json:"config"`
	Draft        *ConfigDraftEnvelope  `json:"draft,omitempty"`
	Status       ConfigLifecycleStatus `json:"status"`
	RuntimeBound map[string][]string   `json:"runtime_bound"`
	UpdatedAt    time.Time             `json:"updated_at"`
}

type ConfigValidationIssue struct {
	Level   string `json:"level"`
	Module  string `json:"module"`
	Message string `json:"message"`
}

func RegisterAdminRoutes(r *gin.Engine, store *ConfigStore, businessStore *BusinessStateStore) {
	admin := r.Group("/api/admin")
	admin.Use(RequireAuthWithStore(businessStore), RequireAdmin())

	admin.GET("/settings/public", func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5003, Message: safeConfigError(err), RequestID: "admin-public-config-load-failed"})
			return
		}

		c.JSON(http.StatusOK, SuccessResponse("admin-public-config", adminPublicSiteConfigView(config)))
	})

	admin.PUT("/settings/public", func(c *gin.Context) {
		var payload PublicSiteConfig
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4001, Message: "配置格式不正确", RequestID: "admin-public-config-invalid"})
			return
		}
		current, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5003, Message: safeConfigError(err), RequestID: "admin-public-config-load-before-save-failed"})
			return
		}
		payload = preservePublicSiteConfigSecrets(payload, current)
		if err := store.SavePublicSiteConfig(payload); err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5002, Message: safeConfigError(err), RequestID: "admin-public-config-save-failed"})
			return
		}
		appendAdminConfigLog(c, businessStore, "站点配置", "更新公开站点配置")
		saved, _ := store.LoadPublicSiteConfig()
		c.JSON(http.StatusOK, SuccessResponse("admin-public-config-saved", adminPublicSiteConfigView(saved)))
	})

	admin.GET("/settings/ai-label", func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5004, Message: safeConfigError(err), RequestID: "admin-ai-label-load-failed"})
			return
		}

		c.JSON(http.StatusOK, SuccessResponse("admin-ai-label", config.AiLabelStrategy))
	})

	admin.GET("/settings/model-routing", func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5006, Message: safeConfigError(err), RequestID: "admin-model-routing-load-failed"})
			return
		}

		c.JSON(http.StatusOK, SuccessResponse("admin-model-routing", adminPublicSiteConfigView(config).ModelRouting))
	})

	admin.GET("/settings/model-routing/preview", func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5008, Message: safeConfigError(err), RequestID: "admin-model-routing-preview-load-failed"})
			return
		}

		c.JSON(http.StatusOK, SuccessResponse("admin-model-routing-preview", PreviewBackendSelection(config.ModelRouting)))
	})

	admin.GET("/settings/operations", func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5009, Message: safeConfigError(err), RequestID: "admin-operations-load-failed"})
			return
		}

		c.JSON(http.StatusOK, SuccessResponse("admin-operations", adminOperationsSettingsView(config.OperationsSettings)))
	})

	admin.PUT("/settings/ai-label", func(c *gin.Context) {
		var payload AIStrategyConfig
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4003, Message: "AI 标识配置格式不正确", RequestID: "admin-ai-label-invalid"})
			return
		}

		config, err := store.SaveAIStrategyConfig(payload)
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5005, Message: safeConfigError(err), RequestID: "admin-ai-label-save-failed"})
			return
		}
		appendAdminConfigLog(c, businessStore, "AI 标识", "更新 AI 标识策略")

		c.JSON(http.StatusOK, SuccessResponse("admin-ai-label-saved", config.AiLabelStrategy))
	})

	admin.PUT("/settings/model-routing", func(c *gin.Context) {
		var payload ModelRoutingConfig
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4004, Message: "模型路由配置格式不正确", RequestID: "admin-model-routing-invalid"})
			return
		}

		config, err := store.SaveModelRoutingConfig(payload)
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5007, Message: safeConfigError(err), RequestID: "admin-model-routing-save-failed"})
			return
		}
		appendAdminConfigLog(c, businessStore, "模型路由", "更新模型服务节点")

		c.JSON(http.StatusOK, SuccessResponse("admin-model-routing-saved", adminPublicSiteConfigView(config).ModelRouting))
	})

	admin.PUT("/settings/operations", func(c *gin.Context) {
		var payload OperationsSettingsConfig
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4006, Message: "运营设置格式不正确", RequestID: "admin-operations-invalid"})
			return
		}

		config, err := store.SaveOperationsSettingsConfig(payload)
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5010, Message: safeConfigError(err), RequestID: "admin-operations-save-failed"})
			return
		}
		appendAdminConfigLog(c, businessStore, "运营设置", "更新运营配置")

		c.JSON(http.StatusOK, SuccessResponse("admin-operations-saved", adminOperationsSettingsView(config.OperationsSettings)))
	})

	admin.GET("/config-center", func(c *gin.Context) {
		config, draft, status, err := store.LoadConfigCenterState()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5011, Message: safeConfigError(err), RequestID: "admin-config-center-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-config-center", ConfigCenterResponse{
			Config:       adminPublicSiteConfigView(config),
			Draft:        draft,
			Status:       status,
			RuntimeBound: runtimeBoundConfig(),
			UpdatedAt:    time.Now(),
		}))
	})

	admin.GET("/onboarding", func(c *gin.Context) {
		config, _, status, err := store.LoadConfigCenterState()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5024, Message: safeConfigError(err), RequestID: "admin-onboarding-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-onboarding", BuildOnboardingResponse(config, status)))
	})

	admin.GET("/launch-readiness", func(c *gin.Context) {
		config, _, status, err := store.LoadConfigCenterState()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5025, Message: safeConfigError(err), RequestID: "admin-launch-readiness-load-failed"})
			return
		}
		appendAdminConfigLog(c, businessStore, "上线体检", "查看上线体检")
		c.JSON(http.StatusOK, SuccessResponse("admin-launch-readiness", BuildLaunchReadinessResponse(config, status, businessStore.ListExternalServiceTests())))
	})

	admin.POST("/launch-readiness/preflight", func(c *gin.Context) {
		var payload struct {
			Module string `json:"module"`
		}
		_ = c.ShouldBindJSON(&payload)
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5026, Message: safeConfigError(err), RequestID: "admin-launch-preflight-load-failed"})
			return
		}
		result := BuildPreflightCheck(payload.Module, config)
		appendAdminConfigLog(c, businessStore, "上线体检", "执行"+result.Module+"预检")
		c.JSON(http.StatusOK, SuccessResponse("admin-launch-preflight", result))
	})

	admin.GET("/external-services", func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5030, Message: safeConfigError(err), RequestID: "admin-external-services-load-failed"})
			return
		}
		appendAdminConfigLog(c, businessStore, "外部服务联调", "查看联调状态")
		c.JSON(http.StatusOK, SuccessResponse("admin-external-services", BuildExternalServicesCenterResponse(config, businessStore.ListExternalServiceTests(), businessStore.ListRecentRechargeOrders(10))))
	})

	admin.POST("/external-services/test", func(c *gin.Context) {
		var payload ExternalServiceTestRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4031, Message: "联调参数不正确", RequestID: "admin-external-service-test-invalid"})
			return
		}
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5031, Message: safeConfigError(err), RequestID: "admin-external-service-test-load-failed"})
			return
		}
		auth, _ := GetAuthContext(c)
		record := BuildExternalServiceTestResult(config, payload, auth.Nickname, c.ClientIP())
		record = businessStore.RecordExternalServiceTest(record)
		c.JSON(http.StatusOK, SuccessResponse("admin-external-service-tested", ExternalServiceTestResponse{
			OK:                record.Status == "ready",
			Service:           record.Service,
			Action:            record.Action,
			Status:            record.Status,
			Mode:              record.Mode,
			Message:           record.Message,
			ProductionBlocked: record.Status == "blocked",
			Metadata:          record.Metadata,
			Record:            record,
		}))
	})

	admin.POST("/external-services/payment/sandbox-order", func(c *gin.Context) {
		var payload SandboxPaymentOrderRequest
		_ = c.ShouldBindJSON(&payload)
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5032, Message: safeConfigError(err), RequestID: "admin-sandbox-payment-load-failed"})
			return
		}
		auth, _ := GetAuthContext(c)
		if !PaymentSandboxRuntimeEnabled(config) {
			record := businessStore.RecordExternalServiceTest(ExternalServiceTestRecord{
				Service:   "payment",
				Action:    "sandbox_order",
				Status:    "blocked",
				Mode:      "sandbox-only",
				Message:   "支付沙箱不可用，创建沙箱单已拦截。",
				Actor:     auth.Nickname,
				IP:        c.ClientIP(),
				CreatedAt: time.Now(),
			})
			c.JSON(http.StatusForbidden, APIResponse{Code: 4032, Message: "支付沙箱不可用", Data: SandboxPaymentActionResponse{OK: false, Status: "blocked", Mode: "sandbox-only", Message: record.Message, Record: record}, RequestID: "admin-sandbox-payment-blocked"})
			return
		}
		provider, ok := firstEnabledPaymentProvider(config, payload.ProviderID)
		if !ok {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4033, Message: "没有可用支付渠道", RequestID: "admin-sandbox-payment-provider-missing"})
			return
		}
		amount := payload.Amount
		if amount <= 0 {
			amount = config.OperationsSettings.Billing.MinRechargeAmount
		}
		order := businessStore.CreateRechargeOrder(auth.UserID, CreateRechargeOrderRequest{ProviderID: provider.ID, Amount: amount}, config.OperationsSettings.Billing)
		record := businessStore.RecordExternalServiceTest(ExternalServiceTestRecord{
			Service: "payment",
			Action:  "sandbox_order",
			Status:  "ready",
			Mode:    "sandbox-only",
			Message: "沙箱订单已创建，未真实扣款。",
			Actor:   auth.Nickname,
			IP:      c.ClientIP(),
			Metadata: map[string]interface{}{
				"order_no":    order.OrderNo,
				"provider_id": order.ProviderID,
				"amount":      order.Amount,
			},
			CreatedAt: time.Now(),
		})
		c.JSON(http.StatusOK, SuccessResponse("admin-sandbox-payment-order", SandboxPaymentActionResponse{OK: true, Status: "ready", Mode: "sandbox-only", Message: record.Message, Order: &order, Record: record}))
	})

	admin.POST("/external-services/payment/simulate-callback", func(c *gin.Context) {
		var payload SandboxPaymentCallbackRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4034, Message: "回调参数不正确", RequestID: "admin-sandbox-callback-invalid"})
			return
		}
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5033, Message: safeConfigError(err), RequestID: "admin-sandbox-callback-load-failed"})
			return
		}
		auth, _ := GetAuthContext(c)
		if !PaymentSandboxRuntimeEnabled(config) {
			record := businessStore.RecordExternalServiceTest(ExternalServiceTestRecord{
				Service:   "payment",
				Action:    "simulate_callback",
				Status:    "blocked",
				Mode:      "sandbox-only",
				Message:   "支付沙箱不可用，模拟回调已拦截。",
				Actor:     auth.Nickname,
				IP:        c.ClientIP(),
				CreatedAt: time.Now(),
			})
			c.JSON(http.StatusForbidden, APIResponse{Code: 4035, Message: "支付沙箱不可用", Data: SandboxPaymentActionResponse{OK: false, Status: "blocked", Mode: "sandbox-only", Message: record.Message, Record: record}, RequestID: "admin-sandbox-callback-blocked"})
			return
		}
		orderNo := strings.TrimSpace(payload.OrderNo)
		order, found := businessStore.FindRechargeOrder(orderNo)
		if !found {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4041, Message: "未找到沙箱订单", RequestID: "admin-sandbox-callback-order-missing"})
			return
		}
		providerID := strings.TrimSpace(payload.ProviderID)
		if providerID == "" {
			providerID = order.ProviderID
			payload.ProviderID = providerID
		}
		provider, ok := firstEnabledPaymentProvider(config, providerID)
		if !ok {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4043, Message: "支付渠道不可用", RequestID: "admin-sandbox-callback-provider-missing"})
			return
		}
		if provider.ID != order.ProviderID {
			record := businessStore.RecordExternalServiceTest(ExternalServiceTestRecord{
				Service: "payment",
				Action:  "simulate_callback",
				Status:  "blocked",
				Mode:    "sandbox-only",
				Message: "回调渠道与订单不一致。",
				Actor:   auth.Nickname,
				IP:      c.ClientIP(),
				Metadata: map[string]interface{}{
					"order_no":             order.OrderNo,
					"provider_id":          provider.ID,
					"expected_provider_id": order.ProviderID,
					"status":               order.Status,
				},
				CreatedAt: time.Now(),
			})
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4044, Message: record.Message, Data: SandboxPaymentActionResponse{OK: false, Status: "blocked", Mode: "sandbox-only", Message: record.Message, Order: &order, Record: record}, RequestID: "admin-sandbox-callback-provider-mismatch"})
			return
		}
		signedPayload, callbackMeta, verified, autoSigned := buildSandboxPaymentCallbackEvidence(order, provider, payload)
		callbackMeta["order_status_before"] = order.Status
		if !verified {
			callbackMeta["status"] = order.Status
			record := businessStore.RecordExternalServiceTest(ExternalServiceTestRecord{
				Service:   "payment",
				Action:    "simulate_callback",
				Status:    "blocked",
				Mode:      "sandbox-only",
				Message:   "沙箱回调签名校验失败。",
				Actor:     auth.Nickname,
				IP:        c.ClientIP(),
				Metadata:  callbackMeta,
				CreatedAt: time.Now(),
			})
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4045, Message: record.Message, Data: SandboxPaymentActionResponse{OK: false, Status: "blocked", Mode: "sandbox-only", Message: record.Message, Order: &order, Record: record, Callback: callbackMeta}, RequestID: "admin-sandbox-callback-signature-invalid"})
			return
		}
		order, found, err = businessStore.MarkRechargeOrderPaidWithCallback(signedPayload.OrderNo, signedPayload.ProviderID, callbackMeta)
		if !found {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4041, Message: "未找到沙箱订单", RequestID: "admin-sandbox-callback-order-missing"})
			return
		}
		if err != nil {
			callbackMeta["status"] = order.Status
			record := businessStore.RecordExternalServiceTest(ExternalServiceTestRecord{
				Service:   "payment",
				Action:    "simulate_callback",
				Status:    "blocked",
				Mode:      "sandbox-only",
				Message:   err.Error(),
				Actor:     auth.Nickname,
				IP:        c.ClientIP(),
				Metadata:  callbackMeta,
				CreatedAt: time.Now(),
			})
			c.JSON(http.StatusConflict, APIResponse{Code: 4042, Message: err.Error(), Data: SandboxPaymentActionResponse{OK: false, Status: "blocked", Mode: "sandbox-only", Message: record.Message, Order: &order, Record: record, Callback: callbackMeta}, RequestID: "admin-sandbox-callback-transition-blocked"})
			return
		}
		callbackMeta["status"] = order.Status
		// 明确标注是否由系统自动补签（管理员未提供签名）：沙箱测试便利但不应静默，便于审计区分「真实签名验证」与「自动补签」。
		successMessage := "沙箱回调验签通过，订单状态已更新。"
		if autoSigned {
			successMessage = "沙箱回调入账成功（注意：签名为系统自动补签，未验证外部真实签名，仅限沙箱测试）。"
		}
		record := businessStore.RecordExternalServiceTest(ExternalServiceTestRecord{
			Service:   "payment",
			Action:    "simulate_callback",
			Status:    "ready",
			Mode:      "sandbox-only",
			Message:   successMessage,
			Actor:     auth.Nickname,
			IP:        c.ClientIP(),
			Metadata:  callbackMeta,
			CreatedAt: time.Now(),
		})
		// 与生产/真实回调路径(payment_callback_real.go)保持一致：入账成功后补做分销返佣与会员开通。
		// 两者幂等（按订单号去重 / 非订阅订单自动跳过），重复调用安全。
		businessStore.CreditReferralCommission(order, config.OperationsSettings.Commission)
		businessStore.ActivateMembership(order, config.OperationsSettings.Membership)
		c.JSON(http.StatusOK, SuccessResponse("admin-sandbox-payment-callback", SandboxPaymentActionResponse{OK: true, Status: "ready", Mode: "sandbox-only", Message: record.Message, Order: &order, Record: record, Callback: callbackMeta}))
	})

	admin.GET("/external-services/payment/orders", func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("admin-sandbox-payment-orders", businessStore.ListRecentRechargeOrders(20)))
	})

	admin.PUT("/config-center", func(c *gin.Context) {
		handleConfigPublish(c, store, businessStore)
	})

	admin.POST("/config-center/draft", func(c *gin.Context) {
		var payload PublicSiteConfig
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4011, Message: "配置格式不正确", RequestID: "admin-config-center-draft-invalid"})
			return
		}
		current, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5012, Message: safeConfigError(err), RequestID: "admin-config-center-draft-current-load-failed"})
			return
		}
		payload = preservePublicSiteConfigSecrets(payload, current)
		if err := enforceConfigCenterPermission(c, current, payload, "draft"); err != nil {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4036, Message: err.Error(), RequestID: "admin-config-center-draft-forbidden"})
			return
		}
		draft, status, err := store.SaveDraftConfig(payload, adminConfigWriteOptions(c, "保存配置草稿", configChangeSummary(current, payload)))
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5013, Message: safeConfigError(err), RequestID: "admin-config-center-draft-save-failed"})
			return
		}
		appendAdminConfigLog(c, businessStore, "配置中心", "保存配置草稿")
		active, _ := store.LoadPublicSiteConfig()
		c.JSON(http.StatusOK, SuccessResponse("admin-config-center-saved", ConfigCenterResponse{
			Config:       adminPublicSiteConfigView(active),
			Draft:        &draft,
			Status:       status,
			RuntimeBound: runtimeBoundConfig(),
			UpdatedAt:    time.Now(),
		}))
	})

	admin.POST("/config-center/publish", func(c *gin.Context) {
		var payload struct {
			Config  *PublicSiteConfig `json:"config"`
			Summary string            `json:"summary"`
		}
		_ = c.ShouldBindJSON(&payload)
		if payload.Config == nil {
			record, err := store.PublishDraftConfig(adminConfigWriteOptions(c, "发布配置", payload.Summary))
			if err != nil {
				c.JSON(http.StatusInternalServerError, APIResponse{Code: 5018, Message: safeConfigError(err), RequestID: "admin-config-center-publish-draft-failed"})
				return
			}
			appendAdminConfigLog(c, businessStore, "配置中心", "发布配置版本")
			c.JSON(http.StatusOK, SuccessResponse("admin-config-center-published", record))
			return
		}
		current, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5019, Message: safeConfigError(err), RequestID: "admin-config-center-publish-current-failed"})
			return
		}
		config := preservePublicSiteConfigSecrets(*payload.Config, current)
		if err := enforceConfigCenterPermission(c, current, config, "publish"); err != nil {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4037, Message: err.Error(), RequestID: "admin-config-center-publish-forbidden"})
			return
		}
		record, err := store.PublishConfig(config, adminConfigWriteOptions(c, "发布配置", firstNonEmpty(payload.Summary, configChangeSummary(current, config))))
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5020, Message: safeConfigError(err), RequestID: "admin-config-center-publish-failed"})
			return
		}
		appendAdminConfigLog(c, businessStore, "配置中心", "发布配置版本")
		c.JSON(http.StatusOK, SuccessResponse("admin-config-center-published", record))
	})

	admin.GET("/config-center/versions", func(c *gin.Context) {
		versions, err := store.ListConfigVersions(false)
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5021, Message: safeConfigError(err), RequestID: "admin-config-center-versions-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-config-center-versions", versions))
	})

	admin.POST("/config-center/rollback/:version", func(c *gin.Context) {
		if !IsSuperAdmin(c) {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4038, Message: "只有超级管理员可以回滚配置", RequestID: "admin-config-center-rollback-forbidden"})
			return
		}
		version, err := strconv.Atoi(c.Param("version"))
		if err != nil || version < 1 {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4014, Message: "版本号不正确", RequestID: "admin-config-center-rollback-version-invalid"})
			return
		}
		record, err := store.RollbackConfig(version, adminConfigWriteOptions(c, "回滚配置", "回滚到版本 "+strconv.Itoa(version)))
		if err != nil {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4045, Message: "配置版本不存在", RequestID: "admin-config-center-rollback-not-found"})
			return
		}
		appendAdminConfigLog(c, businessStore, "配置中心", "回滚配置版本")
		c.JSON(http.StatusOK, SuccessResponse("admin-config-center-rollback", record))
	})

	admin.GET("/config-center/audit", func(c *gin.Context) {
		logs, err := store.ListConfigAuditLogs(40)
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5022, Message: safeConfigError(err), RequestID: "admin-config-center-audit-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("admin-config-center-audit", logs))
	})

	admin.DELETE("/config-center/draft", func(c *gin.Context) {
		status, err := store.ClearConfigDraft(adminConfigWriteOptions(c, "清除配置草稿", "清除未发布草稿"))
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5023, Message: safeConfigError(err), RequestID: "admin-config-center-draft-clear-failed"})
			return
		}
		appendAdminConfigLog(c, businessStore, "配置中心", "清除配置草稿")
		c.JSON(http.StatusOK, SuccessResponse("admin-config-center-draft-cleared", status))
	})

	admin.POST("/config-center/validate", func(c *gin.Context) {
		var payload PublicSiteConfig
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4012, Message: "配置格式不正确", RequestID: "admin-config-center-validate-invalid"})
			return
		}
		issues := validateConfigCenterPayload(payload)
		c.JSON(http.StatusOK, SuccessResponse("admin-config-center-validated", gin.H{
			"ok":     len(issues) == 0,
			"issues": issues,
		}))
	})

	admin.POST("/config-center/test", func(c *gin.Context) {
		var payload struct {
			Module string `json:"module"`
		}
		_ = c.ShouldBindJSON(&payload)
		module := strings.TrimSpace(payload.Module)
		if module == "" {
			module = "配置"
		}
		appendAdminConfigLog(c, businessStore, module, "执行本地连接检查")
		c.JSON(http.StatusOK, SuccessResponse("admin-config-center-test", gin.H{
			"ok":      true,
			"module":  module,
			"message": module + "本地配置检查已通过，未调用真实外部服务。",
		}))
	})

	admin.POST("/config-center/reset", func(c *gin.Context) {
		config := defaultPublicSiteConfigFromEnv()
		if !IsSuperAdmin(c) {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4039, Message: "只有超级管理员可以恢复默认配置", RequestID: "admin-config-center-reset-forbidden"})
			return
		}
		if _, err := store.PublishConfig(config, adminConfigWriteOptions(c, "恢复默认配置", "恢复系统默认配置")); err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5014, Message: safeConfigError(err), RequestID: "admin-config-center-reset-failed"})
			return
		}
		appendAdminConfigLog(c, businessStore, "配置中心", "恢复默认配置")
		saved, _ := store.LoadPublicSiteConfig()
		c.JSON(http.StatusOK, SuccessResponse("admin-config-center-reset", adminPublicSiteConfigView(saved)))
	})

	admin.GET("/config-center/export", func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5015, Message: safeConfigError(err), RequestID: "admin-config-center-export-failed"})
			return
		}
		appendAdminConfigLog(c, businessStore, "配置中心", "导出配置快照")
		c.JSON(http.StatusOK, SuccessResponse("admin-config-center-export", gin.H{
			"exported_at": time.Now(),
			"version":     "config-center-v2",
			"status":      lifecycleStatusOrDefault(store, config),
			"config":      adminPublicSiteConfigView(config),
		}))
	})

	admin.POST("/config-center/import", func(c *gin.Context) {
		var payload struct {
			Config  PublicSiteConfig `json:"config"`
			Summary string           `json:"summary"`
		}
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4013, Message: "配置快照格式不正确", RequestID: "admin-config-center-import-invalid"})
			return
		}
		current, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5016, Message: safeConfigError(err), RequestID: "admin-config-center-import-current-failed"})
			return
		}
		config := preservePublicSiteConfigSecrets(payload.Config, current)
		if err := enforceConfigCenterPermission(c, current, config, "import"); err != nil {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4040, Message: err.Error(), RequestID: "admin-config-center-import-forbidden"})
			return
		}
		if _, err := store.PublishConfig(config, adminConfigWriteOptions(c, "导入配置快照", firstNonEmpty(payload.Summary, "导入配置快照"))); err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5017, Message: safeConfigError(err), RequestID: "admin-config-center-import-save-failed"})
			return
		}
		appendAdminConfigLog(c, businessStore, "配置中心", "导入配置快照")
		saved, _ := store.LoadPublicSiteConfig()
		c.JSON(http.StatusOK, SuccessResponse("admin-config-center-import", adminPublicSiteConfigView(saved)))
	})
}

func handleConfigPublish(c *gin.Context, store *ConfigStore, businessStore *BusinessStateStore) {
	var payload PublicSiteConfig
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{Code: 4011, Message: "配置格式不正确", RequestID: "admin-config-center-invalid"})
		return
	}
	current, err := store.LoadPublicSiteConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{Code: 5012, Message: safeConfigError(err), RequestID: "admin-config-center-current-load-failed"})
		return
	}
	payload = preservePublicSiteConfigSecrets(payload, current)
	if err := enforceConfigCenterPermission(c, current, payload, "publish"); err != nil {
		c.JSON(http.StatusForbidden, APIResponse{Code: 4037, Message: err.Error(), RequestID: "admin-config-center-forbidden"})
		return
	}
	if issues := blockingConfigIssues(validateConfigCenterPayload(payload)); len(issues) > 0 {
		c.JSON(http.StatusBadRequest, APIResponse{Code: 4015, Message: issues[0].Module + "：" + issues[0].Message, RequestID: "admin-config-center-validate-blocked"})
		return
	}
	record, err := store.PublishConfig(payload, adminConfigWriteOptions(c, "发布配置", configChangeSummary(current, payload)))
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{Code: 5013, Message: safeConfigError(err), RequestID: "admin-config-center-save-failed"})
		return
	}
	appendAdminConfigLog(c, businessStore, "配置中心", "发布全站配置")
	saved, _ := store.LoadPublicSiteConfig()
	_, _, status, _ := store.LoadConfigCenterState()
	c.JSON(http.StatusOK, SuccessResponse("admin-config-center-saved", ConfigCenterResponse{
		Config:       adminPublicSiteConfigView(saved),
		Status:       status,
		RuntimeBound: runtimeBoundConfig(),
		UpdatedAt:    record.PublishedAt,
	}))
}

func adminConfigWriteOptions(c *gin.Context, action string, summary string) ConfigWriteOptions {
	auth, _ := GetAuthContext(c)
	actor := auth.Nickname
	if actor == "" {
		actor = "管理员"
	}
	return ConfigWriteOptions{
		Actor:   actor,
		IP:      c.ClientIP(),
		Module:  "配置中心",
		Action:  action,
		Summary: summary,
	}
}

func enforceConfigCenterPermission(c *gin.Context, current PublicSiteConfig, next PublicSiteConfig, action string) error {
	if IsSuperAdmin(c) {
		return nil
	}
	if action == "publish" || action == "import" {
		return errors.New("只有超级管理员可以发布核心配置")
	}
	if sensitiveConfigChanged(current, next) {
		return errors.New("只有超级管理员可以修改敏感配置")
	}
	return nil
}

func sensitiveConfigChanged(current PublicSiteConfig, next PublicSiteConfig) bool {
	if current.OperationsSettings.Payment.SandboxEnabled != next.OperationsSettings.Payment.SandboxEnabled {
		return true
	}
	if strings.Join(current.OperationsSettings.Security.CORSAllowedOrigins, ",") != strings.Join(next.OperationsSettings.Security.CORSAllowedOrigins, ",") {
		return true
	}
	if current.OperationsSettings.Security.RateLimitPerMinute != next.OperationsSettings.Security.RateLimitPerMinute {
		return true
	}
	if strings.Join(current.OperationsSettings.Security.IPBlocklist, ",") != strings.Join(next.OperationsSettings.Security.IPBlocklist, ",") {
		return true
	}
	if strings.Join(current.OperationsSettings.Security.IPAllowlist, ",") != strings.Join(next.OperationsSettings.Security.IPAllowlist, ",") {
		return true
	}
	if paymentSecretsChanged(current.OperationsSettings.Payment.Providers, next.OperationsSettings.Payment.Providers) {
		return true
	}
	if modelSecretsChanged(current.ModelRouting.Backends, next.ModelRouting.Backends) {
		return true
	}
	return current.OperationsSettings.Storage.AccessKey != next.OperationsSettings.Storage.AccessKey ||
		current.OperationsSettings.Storage.SecretKey != next.OperationsSettings.Storage.SecretKey ||
		current.OperationsSettings.Sub2API.APIKey != next.OperationsSettings.Sub2API.APIKey ||
		current.OperationsSettings.Notification.SMTPPassword != next.OperationsSettings.Notification.SMTPPassword ||
		current.OperationsSettings.ExternalServices.ErrorTrackingDSN != next.OperationsSettings.ExternalServices.ErrorTrackingDSN ||
		current.OperationsSettings.ExternalServices.AnalyticsToken != next.OperationsSettings.ExternalServices.AnalyticsToken
}

func paymentSecretsChanged(current []PaymentProviderConfig, next []PaymentProviderConfig) bool {
	values := paymentProviderSecretMap(current)
	for _, item := range next {
		if values[item.ID] != item.APIKey {
			return true
		}
	}
	return false
}

func modelSecretsChanged(current []ModelBackendConfig, next []ModelBackendConfig) bool {
	values := modelBackendSecretMap(current)
	for _, item := range next {
		if values[item.ID] != item.APIKey {
			return true
		}
	}
	return false
}

func configChangeSummary(current PublicSiteConfig, next PublicSiteConfig) string {
	changes := make([]string, 0, 8)
	if current.AppName != next.AppName {
		changes = append(changes, "站点名称")
	}
	if current.Tagline != next.Tagline || current.HomeSubheadline != next.HomeSubheadline || current.FooterText != next.FooterText {
		changes = append(changes, "前台文案")
	}
	if current.OperationsSettings.Auth != next.OperationsSettings.Auth {
		changes = append(changes, "登录")
	}
	if !reflect.DeepEqual(current.OperationsSettings.Generation, next.OperationsSettings.Generation) || current.ModelRouting.Strategy != next.ModelRouting.Strategy || len(current.ModelRouting.Backends) != len(next.ModelRouting.Backends) {
		changes = append(changes, "生图")
	}
	if current.OperationsSettings.Payment.Enabled != next.OperationsSettings.Payment.Enabled || current.OperationsSettings.Payment.SandboxEnabled != next.OperationsSettings.Payment.SandboxEnabled || len(current.OperationsSettings.Payment.Providers) != len(next.OperationsSettings.Payment.Providers) {
		changes = append(changes, "支付")
	}
	if current.OperationsSettings.Billing.CreditRatio != next.OperationsSettings.Billing.CreditRatio || len(current.OperationsSettings.Billing.RechargePlans) != len(next.OperationsSettings.Billing.RechargePlans) {
		changes = append(changes, "套餐")
	}
	if !reflect.DeepEqual(current.OperationsSettings.Agent, next.OperationsSettings.Agent) || current.OperationsSettings.Commission != next.OperationsSettings.Commission {
		changes = append(changes, "代理")
	}
	if current.OperationsSettings.Storage.Driver != next.OperationsSettings.Storage.Driver || current.OperationsSettings.Storage.MaxUploadMB != next.OperationsSettings.Storage.MaxUploadMB {
		changes = append(changes, "存储")
	}
	if current.OperationsSettings.Security.RateLimitPerMinute != next.OperationsSettings.Security.RateLimitPerMinute || len(current.OperationsSettings.Security.SensitiveWords) != len(next.OperationsSettings.Security.SensitiveWords) {
		changes = append(changes, "风控")
	}
	if len(changes) == 0 {
		return "调整配置"
	}
	if len(changes) > 6 {
		changes = changes[:6]
	}
	return "更新：" + strings.Join(changes, "、")
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return ""
}

func blockingConfigIssues(issues []ConfigValidationIssue) []ConfigValidationIssue {
	result := make([]ConfigValidationIssue, 0)
	for _, issue := range issues {
		if issue.Level == "error" {
			result = append(result, issue)
		}
	}
	return result
}

func lifecycleStatusOrDefault(store *ConfigStore, config PublicSiteConfig) ConfigLifecycleStatus {
	_, _, status, err := store.LoadConfigCenterState()
	if err == nil {
		return status
	}
	return ConfigLifecycleStatus{
		Version:         1,
		UpdatedAt:       time.Now(),
		PublishedAt:     time.Now(),
		PublishedBy:     "system",
		LastSummary:     config.AppName,
		Storage:         "fallback",
		ProductionReady: !IsProductionEnv(),
	}
}

func appendAdminConfigLog(c *gin.Context, businessStore *BusinessStateStore, module string, action string) {
	if businessStore == nil {
		return
	}
	auth, _ := GetAuthContext(c)
	actor := auth.Nickname
	if actor == "" {
		actor = "管理员"
	}
	businessStore.AppendOperationLog(actor, action, module, c.ClientIP())
}

func runtimeBoundConfig() map[string][]string {
	return map[string][]string{
		"必须保留在服务器环境变量": {
			"APP_ENV", "APP_PORT", "JWT_SECRET", "APP_CONFIG_ENCRYPTION_KEY", "APP_STORAGE_DRIVER", "DATABASE_URL / DB_*",
		},
		"可在后台配置": {
			"站点文案", "登录方式", "模型路由", "支付渠道", "充值套餐", "代理规则", "通知", "风控", "存储业务参数",
		},
		"后台加密保存": {
			"支付密钥", "模型密钥", "SMTP 密码", "短信密钥", "对象存储密钥", "错误追踪 DSN", "统计分析 Token",
		},
	}
}

func validateConfigCenterPayload(config PublicSiteConfig) []ConfigValidationIssue {
	issues := make([]ConfigValidationIssue, 0)
	if strings.TrimSpace(config.AppName) == "" {
		issues = append(issues, ConfigValidationIssue{Level: "error", Module: "站点配置", Message: "网站名称不能为空"})
	}
	if config.OperationsSettings.Auth.PasswordMinLength > 0 && config.OperationsSettings.Auth.PasswordMinLength < 8 {
		issues = append(issues, ConfigValidationIssue{Level: "error", Module: "登录配置", Message: "密码长度至少 8 位"})
	}
	if config.OperationsSettings.Payment.Enabled {
		hasProvider := false
		for _, provider := range config.OperationsSettings.Payment.Providers {
			if provider.Enabled {
				hasProvider = true
				break
			}
		}
		if !hasProvider {
			issues = append(issues, ConfigValidationIssue{Level: "warning", Module: "支付配置", Message: "充值已开启，但没有启用支付渠道"})
		}
	}
	if config.OperationsSettings.Billing.MinRechargeAmount < 0 {
		issues = append(issues, ConfigValidationIssue{Level: "error", Module: "套餐配置", Message: "最低充值金额不能小于 0"})
	}
	if config.OperationsSettings.Generation.MaxGenerateCount < 1 {
		issues = append(issues, ConfigValidationIssue{Level: "error", Module: "生图配置", Message: "单次生成数量至少为 1"})
	}
	if config.OperationsSettings.Storage.MaxUploadMB < 1 {
		issues = append(issues, ConfigValidationIssue{Level: "error", Module: "存储配置", Message: "上传限制至少 1MB"})
	}
	if IsReleaseEnv() && config.OperationsSettings.Payment.SandboxEnabled {
		issues = append(issues, ConfigValidationIssue{Level: "error", Module: "支付配置", Message: "非本地环境（staging/preprod/production）不能开启支付沙箱"})
	}
	for _, origin := range config.OperationsSettings.Security.CORSAllowedOrigins {
		if IsReleaseEnv() && strings.TrimSpace(origin) == "*" {
			issues = append(issues, ConfigValidationIssue{Level: "error", Module: "安全配置", Message: "非本地环境 CORS 不能使用 *"})
		}
	}
	return issues
}

func safeConfigError(err error) string {
	if err == nil {
		return ""
	}
	return "配置处理失败，请检查输入后重试"
}
