package app

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func RegisterBusinessRoutes(r *gin.Engine, configStore *ConfigStore, businessStore *BusinessStateStore, taskRepo TaskRepository) {
	me := r.Group("/api/me")
	me.Use(RequireAuthWithStore(businessStore))

	me.GET("/profile", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		c.JSON(http.StatusOK, SuccessResponse("me-profile", businessStore.GetUserProfile(auth.UserID)))
	})

	me.PUT("/profile", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload UpdateUserProfileRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4020,
				Message:   err.Error(),
				RequestID: "me-profile-update-invalid",
			})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("me-profile-updated", businessStore.UpdateUserProfile(auth.UserID, payload)))
	})

	me.GET("/wallet", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		c.JSON(http.StatusOK, SuccessResponse("me-wallet", businessStore.GetWallet(auth.UserID)))
	})

	me.GET("/wallet/transactions", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		c.JSON(http.StatusOK, SuccessResponse("me-wallet-transactions", businessStore.ListWalletTransactions(auth.UserID)))
	})

	me.GET("/recharge-orders", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		c.JSON(http.StatusOK, SuccessResponse("me-recharge-orders", businessStore.ListRechargeOrders(auth.UserID)))
	})

	me.GET("/works", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		c.JSON(http.StatusOK, SuccessResponse("me-works", businessStore.ListWorksFromTasks(auth.UserID, taskRepo.ListTasks())))
	})

	me.GET("/works/:id", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4031, Message: "invalid work id", RequestID: "me-work-id-invalid"})
			return
		}
		for _, work := range businessStore.ListWorksFromTasks(auth.UserID, taskRepo.ListTasks()) {
			if work.ID == id || work.TaskID == id {
				c.JSON(http.StatusOK, SuccessResponse("me-work-detail", work))
				return
			}
		}
		c.JSON(http.StatusNotFound, APIResponse{Code: 4054, Message: "work not found", RequestID: "me-work-not-found"})
	})

	me.GET("/favorites", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		works := businessStore.ListWorksFromTasks(auth.UserID, taskRepo.ListTasks())
		result := make([]WorkRecord, 0)
		for _, item := range works {
			if item.Favorited {
				result = append(result, item)
			}
		}
		c.JSON(http.StatusOK, SuccessResponse("me-favorites", result))
	})

	me.GET("/settings", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		profile := businessStore.GetUserProfile(auth.UserID)
		c.JSON(http.StatusOK, SuccessResponse("me-settings", gin.H{
			"locale": profile.Locale,
			"theme":  profile.Theme,
			"mfa":    businessStore.GetMFASettings(auth.UserID),
		}))
	})

	me.PUT("/settings", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload UpdateUserProfileRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4029, Message: err.Error(), RequestID: "me-settings-invalid"})
			return
		}
		current := businessStore.GetUserProfile(auth.UserID)
		if payload.Nickname == "" {
			payload.Nickname = current.Nickname
		}
		if payload.AvatarURL == "" {
			payload.AvatarURL = current.AvatarURL
		}
		payload.Bio = current.Bio
		c.JSON(http.StatusOK, SuccessResponse("me-settings-updated", businessStore.UpdateUserProfile(auth.UserID, payload)))
	})

	me.PUT("/avatar", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload UpdateUserProfileRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4030, Message: err.Error(), RequestID: "me-avatar-invalid"})
			return
		}
		current := businessStore.GetUserProfile(auth.UserID)
		payload.Nickname = current.Nickname
		payload.Bio = current.Bio
		payload.Locale = current.Locale
		payload.Theme = current.Theme
		c.JSON(http.StatusOK, SuccessResponse("me-avatar-updated", businessStore.UpdateUserProfile(auth.UserID, payload)))
	})

	me.GET("/security/mfa", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		c.JSON(http.StatusOK, SuccessResponse("me-mfa-settings", businessStore.GetMFASettings(auth.UserID)))
	})

	me.PUT("/security/mfa", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload UpdateMFASettingsRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4038, Message: err.Error(), RequestID: "me-mfa-update-invalid"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("me-mfa-updated", businessStore.UpdateMFASettings(auth.UserID, payload)))
	})

	me.POST("/works/:task_id/favorite", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		taskID, err := strconv.ParseInt(c.Param("task_id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4023, Message: "invalid task id", RequestID: "me-work-favorite-id-invalid"})
			return
		}
		work, found := businessStore.ToggleWorkFavoriteFromTasks(auth.UserID, taskID, taskRepo.ListTasks())
		if !found {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4048, Message: "work not found", RequestID: "me-work-favorite-not-found"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("me-work-favorite-updated", work))
	})

	me.POST("/works/:task_id/publish", func(c *gin.Context) {
		taskID, err := strconv.ParseInt(c.Param("task_id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4032, Message: "invalid task id", RequestID: "me-work-publish-id-invalid"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("me-work-published", gin.H{
			"task_id":   taskID,
			"published": true,
		}))
	})

	me.DELETE("/works/:task_id", func(c *gin.Context) {
		taskID, err := strconv.ParseInt(c.Param("task_id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4033, Message: "invalid task id", RequestID: "me-work-delete-id-invalid"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("me-work-deleted", gin.H{
			"task_id": taskID,
			"deleted": true,
		}))
	})

	me.GET("/external-keys", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		c.JSON(http.StatusOK, SuccessResponse("me-external-keys", businessStore.ListExternalKeys(auth.UserID)))
	})

	me.POST("/external-keys", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload UpsertExternalKeyRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4024, Message: err.Error(), RequestID: "me-external-key-invalid"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("me-external-key-created", businessStore.CreateExternalKey(auth.UserID, payload)))
	})

	me.PUT("/external-keys/:id", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4034, Message: "invalid key id", RequestID: "me-external-key-update-id-invalid"})
			return
		}
		var payload UpsertExternalKeyRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4035, Message: err.Error(), RequestID: "me-external-key-update-invalid"})
			return
		}
		record, found := businessStore.UpdateExternalKey(auth.UserID, id, payload)
		if !found {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4055, Message: "external key not found", RequestID: "me-external-key-update-not-found"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("me-external-key-updated", record))
	})

	me.POST("/external-keys/:id/check", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4025, Message: "invalid key id", RequestID: "me-external-key-check-id-invalid"})
			return
		}
		record, found := businessStore.CheckExternalKey(auth.UserID, id)
		if !found {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4049, Message: "external key not found", RequestID: "me-external-key-not-found"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("me-external-key-checked", record))
	})

	me.DELETE("/external-keys/:id", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4026, Message: "invalid key id", RequestID: "me-external-key-delete-id-invalid"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("me-external-key-deleted", gin.H{"deleted": businessStore.DeleteExternalKey(auth.UserID, id)}))
	})

	me.POST("/recharge-orders", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload CreateRechargeOrderRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4021,
				Message:   err.Error(),
				RequestID: "me-recharge-order-invalid",
			})
			return
		}

		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5020,
				Message:   err.Error(),
				RequestID: "me-recharge-config-load-failed",
			})
			return
		}
		if !config.OperationsSettings.Payment.Enabled {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4063, Message: "充值系统已关闭", RequestID: "me-recharge-disabled"})
			return
		}
		order := businessStore.CreateRechargeOrder(auth.UserID, payload, config.OperationsSettings.Billing)
		c.JSON(http.StatusOK, SuccessResponse("me-recharge-order-created", order))
	})

	r.GET("/api/agent/invites/qrcode", func(c *gin.Context) {
		source := c.DefaultQuery("source", "wechat")
		svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="192" height="192" viewBox="0 0 192 192"><rect width="192" height="192" rx="18" fill="#fff"/><rect x="18" y="18" width="52" height="52" rx="8" fill="#17365d"/><rect x="122" y="18" width="52" height="52" rx="8" fill="#17365d"/><rect x="18" y="122" width="52" height="52" rx="8" fill="#17365d"/><path d="M90 26h16v16H90zm28 0h10v10h-10zM88 58h28v10H88zm34 28h18v18h-18zm-34 4h12v12H88zm20 20h18v18h-18zm40 6h18v18h-18zm-60 30h16v16H88zm30-4h36v14h-36zm-18-24h10v10h-10z" fill="#c9a46a"/><text x="96" y="104" text-anchor="middle" font-family="Arial" font-size="14" font-weight="700" fill="#17365d">%s</text></svg>`, source)
		c.Data(http.StatusOK, "image/svg+xml; charset=utf-8", []byte(svg))
	})

	agent := r.Group("/api/agent")
	agent.Use(RequireAuthWithStore(businessStore))

	agent.GET("/overview", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5021,
				Message:   err.Error(),
				RequestID: "agent-overview-config-load-failed",
			})
			return
		}

		profile := businessStore.GetAgentProfile(auth.UserID)
		customers := businessStore.ListAgentCustomers(profile.ID)
		c.JSON(http.StatusOK, SuccessResponse("agent-overview", gin.H{
			"profile":      profile,
			"customers":    customers,
			"domains":      businessStore.ListAgentDomains(profile.ID),
			"applications": businessStore.ListAgentApplications(auth.UserID),
			"policy":       config.OperationsSettings.Agent,
		}))
	})

	agent.GET("/applications", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		c.JSON(http.StatusOK, SuccessResponse("agent-applications", businessStore.ListAgentApplications(auth.UserID)))
	})

	agent.POST("/applications", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5028, Message: err.Error(), RequestID: "agent-application-config-load-failed"})
			return
		}
		if !config.OperationsSettings.Agent.Enabled || !config.OperationsSettings.Agent.ApplicationEnabled {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4034, Message: "代理申请暂未开放", RequestID: "agent-application-disabled"})
			return
		}
		var payload CreateAgentApplicationRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4039, Message: err.Error(), RequestID: "agent-application-invalid"})
			return
		}
		if payload.BrandName == "" || payload.Contact == "" {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4040, Message: "brand_name and contact are required", RequestID: "agent-application-required"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("agent-application-created", businessStore.CreateAgentApplication(auth.UserID, payload)))
	})

	agent.GET("/customers", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		profile := businessStore.GetAgentProfile(auth.UserID)
		c.JSON(http.StatusOK, SuccessResponse("agent-customers", businessStore.ListAgentCustomers(profile.ID)))
	})

	agent.GET("/customer-works", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5023, Message: err.Error(), RequestID: "agent-customer-works-config-load-failed"})
			return
		}
		if !config.OperationsSettings.Agent.AllowAgentViewCustomerImages {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4033, Message: "总后台已关闭代理查看客户作品权限", RequestID: "agent-customer-works-forbidden"})
			return
		}
		// 修正：返回代理名下「客户」的作品（此前误传 agent 自己的 UserID → 只返回代理本人作品）；
		// 提示词是否下发由 AllowAgentViewCustomerPrompts 隐私开关控制（默认关 → 不下发客户提示词）。
		profile := businessStore.GetAgentProfile(auth.UserID)
		works := businessStore.ListCustomerWorks(profile.ID, config.OperationsSettings.Agent.AllowAgentViewCustomerPrompts)
		c.JSON(http.StatusOK, SuccessResponse("agent-customer-works", works))
	})

	agent.GET("/domains", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		profile := businessStore.GetAgentProfile(auth.UserID)
		c.JSON(http.StatusOK, SuccessResponse("agent-domains", businessStore.ListAgentDomains(profile.ID)))
	})

	agent.POST("/domains", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload CreateAgentDomainRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4027, Message: err.Error(), RequestID: "agent-domain-invalid"})
			return
		}
		profile := businessStore.GetAgentProfile(auth.UserID)
		c.JSON(http.StatusOK, SuccessResponse("agent-domain-created", businessStore.CreateAgentDomain(profile.ID, payload)))
	})

	agent.PUT("/profile", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload UpdateAgentProfileRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4022,
				Message:   err.Error(),
				RequestID: "agent-profile-update-invalid",
			})
			return
		}

		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Code:      5022,
				Message:   err.Error(),
				RequestID: "agent-profile-config-load-failed",
			})
			return
		}
		profile := businessStore.UpdateAgentProfile(auth.UserID, payload, config.OperationsSettings.Agent)
		c.JSON(http.StatusOK, SuccessResponse("agent-profile-updated", profile))
	})

	agent.PUT("/branding", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload UpdateAgentProfileRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4036, Message: err.Error(), RequestID: "agent-branding-invalid"})
			return
		}
		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5025, Message: err.Error(), RequestID: "agent-branding-config-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("agent-branding-updated", businessStore.UpdateAgentProfile(auth.UserID, payload, config.OperationsSettings.Agent)))
	})

	agent.PUT("/pricing", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload UpdateAgentProfileRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4037, Message: err.Error(), RequestID: "agent-pricing-invalid"})
			return
		}
		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5026, Message: err.Error(), RequestID: "agent-pricing-config-load-failed"})
			return
		}
		current := businessStore.GetAgentProfile(auth.UserID)
		payload.BrandName = current.BrandName
		payload.Subdomain = current.Subdomain
		payload.CustomDomain = current.CustomDomain
		payload.WhitelabelEnabled = current.WhitelabelEnabled
		c.JSON(http.StatusOK, SuccessResponse("agent-pricing-updated", businessStore.UpdateAgentProfile(auth.UserID, payload, config.OperationsSettings.Agent)))
	})

	agent.GET("/settlements", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		c.JSON(http.StatusOK, SuccessResponse("agent-settlements", businessStore.ListAffiliateRecords(auth.UserID)))
	})

	agent.GET("/promo-assets", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		profile := businessStore.GetAgentProfile(auth.UserID)
		c.JSON(http.StatusOK, SuccessResponse("agent-promo-assets", businessStore.ListAgentPromoAssets(profile.ID)))
	})

	agent.POST("/promo-assets", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload SaveAgentPromoAssetRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4042, Message: err.Error(), RequestID: "agent-promo-asset-invalid"})
			return
		}
		profile := businessStore.GetAgentProfile(auth.UserID)
		c.JSON(http.StatusOK, SuccessResponse("agent-promo-asset-created", businessStore.SaveAgentPromoAsset(profile.ID, payload)))
	})

	agent.POST("/promo-assets/:id/track", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4043, Message: "invalid asset id", RequestID: "agent-promo-asset-track-id-invalid"})
			return
		}
		var payload struct {
			Action string `json:"action"`
		}
		_ = c.ShouldBindJSON(&payload)
		profile := businessStore.GetAgentProfile(auth.UserID)
		record, found := businessStore.TrackAgentPromoAsset(profile.ID, id, payload.Action)
		if !found {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4044, Message: "promo asset not found", RequestID: "agent-promo-asset-not-found"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("agent-promo-asset-tracked", record))
	})

	affiliate := r.Group("/api/affiliate")
	affiliate.Use(RequireAuthWithStore(businessStore))

	affiliate.GET("/overview", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5024, Message: err.Error(), RequestID: "affiliate-overview-config-load-failed"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("affiliate-overview", businessStore.AffiliateOverview(auth.UserID, config.OperationsSettings.Commission)))
	})

	affiliate.GET("/records", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		c.JSON(http.StatusOK, SuccessResponse("affiliate-records", businessStore.ListAffiliateRecords(auth.UserID)))
	})

	affiliate.GET("/invites", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5027, Message: err.Error(), RequestID: "affiliate-invites-config-load-failed"})
			return
		}
		overview := businessStore.AffiliateOverview(auth.UserID, config.OperationsSettings.Commission)
		profile := businessStore.GetAgentProfile(auth.UserID)
		c.JSON(http.StatusOK, SuccessResponse("affiliate-invites", gin.H{
			"invite_code": overview.InviteCode,
			"invite_url":  overview.InviteURL,
			"channels":    businessStore.ListInviteChannels(profile.ID),
		}))
	})

	affiliate.POST("/withdraw", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload CreateWithdrawRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4028, Message: err.Error(), RequestID: "affiliate-withdraw-invalid"})
			return
		}
		// 实名强制（若后台开启且时机=withdraw）：未实名不得提现。
		if cfg, cfgErr := configStore.LoadPublicSiteConfig(); cfgErr == nil &&
			businessStore.RealNameRequired(auth.UserID, cfg.OperationsSettings.RealName, "withdraw") {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4030, Message: "请先完成实名认证后再提现", RequestID: "affiliate-withdraw-realname-required"})
			return
		}
		// 归属由登录态决定，绝不接受 client 传入 userID；余额不足/参数非法由 CreateWithdraw fail-closed。
		record, withdrawErr := businessStore.CreateWithdraw(auth.UserID, payload)
		if withdrawErr != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4029, Message: withdrawErr.Error(), RequestID: "affiliate-withdraw-rejected"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("affiliate-withdraw-created", record))
	})
}
