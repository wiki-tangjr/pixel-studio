package app

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func RegisterPublicRoutes(r *gin.Engine, store *ConfigStore, repos *AppRepositories) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("local-health-check", gin.H{
			"service": "image-site-api",
			"status":  "ok",
		}))
	})

	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("local-api-health-check", gin.H{
			"service": "image-site-api",
			"status":  "ok",
		}))
	})

	r.GET("/api/public/config", func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5001,
				Message:   err.Error(),
				RequestID: "local-public-config-load-failed",
			})
			return
		}

		c.JSON(http.StatusOK, SuccessResponse("local-public-config", publicSiteConfigView(config)))
	})

	r.GET("/api/public/runtime-status", func(c *gin.Context) {
		stats := RuntimeStats{
			StorageDriver:     CurrentStorageDriver(),
			StateStoreDriver:  repos.StateStore.DriverName(),
			ConversationCount: len(repos.Conversation.ListConversations()),
			TaskCount:         len(repos.Task.ListTasks()),
		}

		c.JSON(http.StatusOK, SuccessResponse("public-runtime-status", stats))
	})

	r.GET("/api/public/model-routing/preview", func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5014,
				Message:   err.Error(),
				RequestID: "public-model-routing-preview-load-failed",
			})
			return
		}

		c.JSON(http.StatusOK, SuccessResponse("public-model-routing-preview", PreviewBackendSelection(config.ModelRouting)))
	})

	r.GET("/api/payment/channels", func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5017, Message: err.Error(), RequestID: "payment-channels-config-load-failed"})
			return
		}
		if !config.OperationsSettings.Payment.Enabled {
			c.JSON(http.StatusOK, SuccessResponse("payment-channels", []PaymentProviderConfig{}))
			return
		}
		channels := make([]PaymentProviderConfig, 0)
		for _, provider := range config.OperationsSettings.Payment.Providers {
			if provider.Enabled {
				provider.AppID = ""
				provider.MerchantID = ""
				provider.APIKey = ""
				provider.PublicKey = ""
				channels = append(channels, provider)
			}
		}
		c.JSON(http.StatusOK, SuccessResponse("payment-channels", channels))
	})

	r.GET("/api/payment/plans", func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5018, Message: err.Error(), RequestID: "payment-plans-config-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("payment-plans", gin.H{
			"currency": config.OperationsSettings.Billing.Currency,
			"unit":     config.OperationsSettings.Billing.CreditUnitName,
			"plans":    publicRechargePlans(config.OperationsSettings.Billing),
		}))
	})

	payment := r.Group("/api/payment")
	paymentCallback := func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5060, Message: err.Error(), RequestID: "payment-sandbox-config-load-failed"})
			return
		}
		providerID := c.Param("provider")
		if !PaymentSandboxRuntimeEnabled(config) {
			// 生产（沙箱关闭）：走真实支付渠道回调验签 + 幂等入账。
			if !config.OperationsSettings.Payment.Enabled {
				c.String(http.StatusForbidden, "fail")
				return
			}
			handleRealPaymentCallback(c, config, providerID, repos)
			return
		}
		var payload SandboxPaymentCallbackRequest
		_ = c.ShouldBindJSON(&payload)
		if payload.OrderNo == "" {
			payload.OrderNo = c.Query("order_no")
		}
		if payload.ProviderID == "" {
			payload.ProviderID = providerID
		}
		if payload.Signature == "" {
			payload.Signature = c.Query("signature")
		}
		if payload.Nonce == "" {
			payload.Nonce = c.Query("nonce")
		}
		if payload.Timestamp == 0 {
			if value, err := strconv.ParseInt(c.Query("timestamp"), 10, 64); err == nil {
				payload.Timestamp = value
			}
		}
		if payload.Amount <= 0 {
			if value, err := strconv.ParseFloat(c.Query("amount"), 64); err == nil {
				payload.Amount = value
			}
		}
		if payload.OrderNo == "" {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4057, Message: "order_no is required", RequestID: "payment-callback-order-required"})
			return
		}
		order, found := repos.Business.FindRechargeOrder(payload.OrderNo)
		if !found {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4058, Message: "order not found", RequestID: "payment-callback-order-not-found"})
			return
		}
		provider, ok := firstEnabledPaymentProvider(config, payload.ProviderID)
		if !ok || provider.ID != order.ProviderID {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4065, Message: "payment provider mismatch", RequestID: "payment-callback-provider-mismatch"})
			return
		}
		signedPayload, callbackMeta, verified, autoSigned := buildSandboxPaymentCallbackEvidence(order, provider, payload)
		if autoSigned || !verified {
			repos.Business.RecordExternalServiceTest(ExternalServiceTestRecord{
				Service:  "payment",
				Action:   "public_callback",
				Status:   "blocked",
				Mode:     "sandbox-only",
				Message:  "沙箱支付回调签名校验失败。",
				Actor:    "payment-callback",
				IP:       c.ClientIP(),
				Metadata: callbackMeta,
			})
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4066, Message: "payment callback signature invalid", Data: gin.H{"order": order, "callback": callbackMeta}, RequestID: "payment-callback-signature-invalid"})
			return
		}
		order, found, err = repos.Business.MarkRechargeOrderPaidWithCallback(signedPayload.OrderNo, signedPayload.ProviderID, callbackMeta)
		if !found {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4058, Message: "order not found", RequestID: "payment-callback-order-not-found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusConflict, APIResponse{Code: 4063, Message: err.Error(), RequestID: "payment-callback-order-transition-blocked"})
			return
		}
		// 分销返佣：给付款人上级/上上级记佣金（幂等，按订单号去重）。
		repos.Business.CreditReferralCommission(order, config.OperationsSettings.Commission)
		// 订阅会员：若为订阅订单则开通/续期会员（幂等，非订阅订单自动跳过）。
		repos.Business.ActivateMembership(order, config.OperationsSettings.Membership)
		c.JSON(http.StatusOK, SuccessResponse("payment-callback-sandbox-paid", gin.H{
			"mode":     "sandbox",
			"order":    order,
			"callback": callbackMeta,
		}))
	}
	r.GET("/api/payment/callback/:provider", paymentCallback)
	r.POST("/api/payment/callback/:provider", paymentCallback)

	// ---- 会员订阅（M1）----
	r.GET("/api/membership/tiers", func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5070, Message: err.Error(), RequestID: "membership-tiers-config-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("membership-tiers", gin.H{
			"enabled": config.OperationsSettings.Membership.Enabled,
			"tiers":   ListMembershipTiers(config.OperationsSettings.Membership),
		}))
	})
	membership := r.Group("/api/membership")
	membership.Use(RequireAuth())
	membership.GET("/me", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		config, _ := store.LoadPublicSiteConfig()
		c.JSON(http.StatusOK, SuccessResponse("membership-me", repos.Business.CurrentMembership(auth.UserID, config.OperationsSettings.Membership)))
	})
	membership.POST("/subscribe", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload struct {
			TierID     string `json:"tier_id"`
			Cycle      string `json:"cycle"`
			ProviderID string `json:"provider_id"`
		}
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4071, Message: err.Error(), RequestID: "membership-subscribe-invalid"})
			return
		}
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5071, Message: err.Error(), RequestID: "membership-subscribe-config-load-failed"})
			return
		}
		if !config.OperationsSettings.Payment.Enabled {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4063, Message: "充值系统已关闭", RequestID: "membership-subscribe-payment-disabled"})
			return
		}
		order, subErr := repos.Business.CreateSubscriptionOrder(auth.UserID, payload.TierID, payload.Cycle, payload.ProviderID, config.OperationsSettings.Membership)
		if subErr != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4072, Message: subErr.Error(), RequestID: "membership-subscribe-rejected"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("membership-subscribe-created", order))
	})

	// ---- 实名认证（M6）----
	realname := r.Group("/api/realname")
	realname.Use(RequireAuth())
	realname.GET("/status", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		config, _ := store.LoadPublicSiteConfig()
		record, verified := repos.Business.RealNameStatus(auth.UserID)
		c.JSON(http.StatusOK, SuccessResponse("realname-status", gin.H{
			"enabled":  config.OperationsSettings.RealName.Enabled,
			"enforce":  config.OperationsSettings.RealName.Enforce,
			"verified": verified,
			"record":   record, // 身份证号已脱敏
		}))
	})
	realname.POST("/verify", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload struct {
			RealName string `json:"real_name"`
			IDCard   string `json:"id_card"`
		}
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4073, Message: err.Error(), RequestID: "realname-verify-invalid"})
			return
		}
		config, _ := store.LoadPublicSiteConfig()
		record, verifyErr := repos.Business.SubmitRealName(auth.UserID, payload.RealName, payload.IDCard, config.OperationsSettings.RealName)
		if verifyErr != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4074, Message: verifyErr.Error(), RequestID: "realname-verify-rejected"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("realname-verified", record))
	})

	payment.Use(RequireAuth())
	payment.POST("/orders", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload CreateRechargeOrderRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4055, Message: err.Error(), RequestID: "payment-order-invalid"})
			return
		}
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5055, Message: err.Error(), RequestID: "payment-order-config-load-failed"})
			return
		}
		if !config.OperationsSettings.Payment.Enabled {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4062, Message: "充值系统已关闭", RequestID: "payment-order-disabled"})
			return
		}
		order := repos.Business.CreateRechargeOrder(auth.UserID, payload, config.OperationsSettings.Billing)
		c.JSON(http.StatusOK, SuccessResponse("payment-order-created", order))
	})
	payment.GET("/orders/:id", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		for _, order := range repos.Business.ListRechargeOrders(auth.UserID) {
			if order.OrderNo == c.Param("id") {
				c.JSON(http.StatusOK, SuccessResponse("payment-order-detail", order))
				return
			}
		}
		c.JSON(http.StatusNotFound, APIResponse{Code: 4056, Message: "order not found", RequestID: "payment-order-not-found"})
	})
	payment.POST("/orders/:id/sandbox-pay", func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5061, Message: err.Error(), RequestID: "payment-order-sandbox-config-load-failed"})
			return
		}
		if !PaymentSandboxRuntimeEnabled(config) {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4061, Message: "sandbox payment is disabled", RequestID: "payment-order-sandbox-disabled"})
			return
		}
		auth, _ := GetAuthContext(c)
		orderNo := c.Param("id")
		var providerID string
		var targetOrder RechargeOrderRecord
		for _, order := range repos.Business.ListRechargeOrders(auth.UserID) {
			if order.OrderNo == orderNo {
				providerID = order.ProviderID
				targetOrder = order
				break
			}
		}
		provider, ok := firstEnabledPaymentProvider(config, providerID)
		if !ok {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4067, Message: "payment provider is unavailable", RequestID: "payment-sandbox-provider-missing"})
			return
		}
		order, found, err := repos.Business.MarkRechargeOrderPaidWithCallback(orderNo, providerID, buildInternalSandboxPaymentCallbackMetadata(targetOrder, provider))
		if !found {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4059, Message: "order not found", RequestID: "payment-sandbox-order-not-found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusConflict, APIResponse{Code: 4064, Message: err.Error(), RequestID: "payment-sandbox-order-transition-blocked"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("payment-order-sandbox-paid", order))
	})

	wallet := r.Group("/api/wallet")
	wallet.Use(RequireAuth())
	wallet.GET("", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		c.JSON(http.StatusOK, SuccessResponse("wallet-detail", repos.Business.GetWallet(auth.UserID)))
	})
	wallet.GET("/transactions", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		c.JSON(http.StatusOK, SuccessResponse("wallet-transactions", repos.Business.ListWalletTransactions(auth.UserID)))
	})

	r.GET("/api/public/guest-trial/status", func(c *gin.Context) {
		used := false
		if value, err := c.Cookie("image_site_guest_trial_used"); err == nil && value == "1" {
			used = true
		}

		c.JSON(http.StatusOK, SuccessResponse("public-guest-trial-status", gin.H{
			"enabled": !used,
			"used":    used,
		}))
	})

	r.POST("/api/public/guest-trial", func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5015,
				Message:   err.Error(),
				RequestID: "guest-trial-config-load-failed",
			})
			return
		}

		if !config.FeatureGuestTrial {
			c.JSON(http.StatusForbidden, APIResponse{
				Code:      4031,
				Message:   "guest trial disabled",
				RequestID: "guest-trial-disabled",
			})
			return
		}

		if value, err := c.Cookie("image_site_guest_trial_used"); err == nil && value == "1" {
			c.JSON(http.StatusForbidden, APIResponse{
				Code:      4032,
				Message:   "guest trial already used",
				RequestID: "guest-trial-used",
			})
			return
		}

		var payload CreateTaskRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4016,
				Message:   err.Error(),
				RequestID: "guest-trial-invalid",
			})
			return
		}

		backend, err := PickBackend(config.ModelRouting, "image_generate")
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5016,
				Message:   err.Error(),
				RequestID: "guest-trial-backend-not-found",
			})
			return
		}

		payload.TaskType = "image_generate"
		if payload.GenerateCount == 0 {
			payload.GenerateCount = 1
		}
		if payload.Resolution == "" {
			payload.Resolution = "1024x1024"
		}
		payload.BackendID = backend.ID
		payload.BackendName = backend.Name
		payload.BackendType = backend.BackendType
		payload.Endpoint = backend.BaseURL
		payload.Billing = config.OperationsSettings.Billing
		payload.UserID = 0

		task := repos.Task.CreateTask(payload)
		task = repos.Task.UpdateTask(CompleteTaskForLocalPreview(task))
		c.SetCookie("image_site_guest_trial_used", "1", 86400*30, "/", "", false, true)
		c.JSON(http.StatusOK, SuccessResponse("guest-trial-created", gin.H{
			"task":      sanitizeTaskForUser(task),
			"remaining": 0,
		}))
	})

}

func publicRechargePlans(billing BillingSettingsConfig) []RechargePlanConfig {
	billing = NormalizeBillingSettings(billing)
	plans := make([]RechargePlanConfig, 0)
	for _, plan := range billing.RechargePlans {
		if plan.Enabled {
			plans = append(plans, plan)
		}
	}
	return plans
}
