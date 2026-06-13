package app

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type UserStudioToolRecord struct {
	ID          string   `json:"id"`
	Group       string   `json:"group"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Icon        string   `json:"icon"`
	Capability  string   `json:"capability"`
	Route       string   `json:"route"`
	Endpoint    string   `json:"endpoint,omitempty"`
	Requires    []string `json:"requires,omitempty"`
	Sandbox     bool     `json:"sandbox"`
	Enabled     bool     `json:"enabled"`
}

type UserStudioModelRecord struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Vendor      string   `json:"vendor"`
	Capability  string   `json:"capability"`
	CreditLabel string   `json:"credit_label"`
	Tags        []string `json:"tags"`
	Enabled     bool     `json:"enabled"`
	Recommended bool     `json:"recommended"`
	Sandbox     bool     `json:"sandbox"`
}

type FavoritePromptRequest struct {
	TemplateID int64 `json:"template_id"`
	Favorited  bool  `json:"favorited"`
}

func RegisterUserStudioRoutes(r *gin.Engine, configStore *ConfigStore, businessStore *BusinessStateStore, taskRepo TaskRepository) {
	user := r.Group("/api/user")
	user.Use(RequireAuthWithStore(businessStore))

	user.GET("/tools", func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("user-tools", buildUserStudioTools()))
	})

	user.GET("/models", func(c *gin.Context) {
		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5080, Message: "模型配置读取失败", RequestID: "user-models-config-failed"})
			return
		}

		c.JSON(http.StatusOK, SuccessResponse("user-models", buildUserStudioModels(config)))
	})

	user.GET("/prompt-library", func(c *gin.Context) {
		scene := strings.TrimSpace(c.Query("scene"))
		category := strings.TrimSpace(c.Query("category"))
		keyword := strings.ToLower(strings.TrimSpace(c.Query("q")))
		items := make([]PromptTemplateRecord, 0)
		for _, item := range businessStore.ListPromptTemplates() {
			if !item.Enabled {
				continue
			}
			if scene != "" && item.SceneCode != scene {
				continue
			}
			if category != "" && item.Category != category {
				continue
			}
			if keyword != "" {
				joined := strings.ToLower(item.Title + " " + item.Category + " " + item.Prompt + " " + strings.Join(item.Tags, " "))
				if !strings.Contains(joined, keyword) {
					continue
				}
			}
			items = append(items, item)
		}
		c.JSON(http.StatusOK, SuccessResponse("user-prompt-library", items))
	})

	user.POST("/prompt-library/favorite", func(c *gin.Context) {
		var payload FavoritePromptRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4084, Message: "收藏参数不正确", RequestID: "user-prompt-favorite-invalid"})
			return
		}
		if payload.TemplateID <= 0 {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4085, Message: "请选择提示词", RequestID: "user-prompt-favorite-required"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("user-prompt-favorite-updated", gin.H{
			"template_id": payload.TemplateID,
			"favorited":   payload.Favorited,
		}))
	})

	r.GET("/api/works", RequireAuthWithStore(businessStore), func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		c.JSON(http.StatusOK, SuccessResponse("works-list", businessStore.ListWorksFromTasks(auth.UserID, taskRepo.ListTasks())))
	})

	r.GET("/api/works/:id", RequireAuthWithStore(businessStore), func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		id := c.Param("id")
		for _, work := range businessStore.ListWorksFromTasks(auth.UserID, taskRepo.ListTasks()) {
			if strings.EqualFold(id, strconv.FormatInt(work.ID, 10)) || strings.EqualFold(id, strconv.FormatInt(work.TaskID, 10)) {
				c.JSON(http.StatusOK, SuccessResponse("work-detail", work))
				return
			}
		}
		c.JSON(http.StatusNotFound, APIResponse{Code: 4086, Message: "作品不存在", RequestID: "work-not-found"})
	})

	r.POST("/api/works/:id/favorite", RequireAuthWithStore(businessStore), func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4080, Message: "作品参数不正确", RequestID: "work-favorite-id-invalid"})
			return
		}
		work, found := businessStore.ToggleWorkFavoriteFromTasks(auth.UserID, taskID, taskRepo.ListTasks())
		if !found {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4087, Message: "作品不存在", RequestID: "work-favorite-not-found"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("work-favorite-updated", work))
	})

	r.POST("/api/works/:id/reuse", RequireAuthWithStore(businessStore), func(c *gin.Context) {
		id := c.Param("id")
		c.JSON(http.StatusOK, SuccessResponse("work-reuse", gin.H{
			"work_id": id,
			"route":   "/workspace?tool=image-to-image",
		}))
	})

	r.GET("/api/wallet/ledger", RequireAuthWithStore(businessStore), func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		c.JSON(http.StatusOK, SuccessResponse("wallet-ledger", businessStore.ListWalletTransactions(auth.UserID)))
	})

	r.GET("/api/orders", RequireAuthWithStore(businessStore), func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		c.JSON(http.StatusOK, SuccessResponse("orders-list", businessStore.ListRechargeOrders(auth.UserID)))
	})

	video := r.Group("/api/video")
	video.Use(RequireAuthWithStore(businessStore))
	video.POST("/generate", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload CreateTaskRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4088, Message: "视频任务参数不正确", RequestID: "video-task-invalid"})
			return
		}
		payload.TaskType = "video_generate"
		payload.UserID = auth.UserID
		// 视频只产出一段，强制数量为 1，避免前端复用图片控件传入 N>1 导致按 N 倍计费却只出一段。
		payload.GenerateCount = 1

		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5088, Message: err.Error(), RequestID: "video-config-load-failed"})
			return
		}
		payload.Billing = config.OperationsSettings.Billing
		if config.OperationsSettings.Generation.PromptModerationEnabled && containsSensitiveWord(payload.Prompt, config.OperationsSettings.Security.SensitiveWords) {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4087, Message: "提示词包含不可用内容", RequestID: "video-prompt-sensitive"})
			return
		}
		// 解析视频后端：配置了真实视频网关则走真实模型，否则回退沙箱预览。
		backend, realModel, berr := resolveTaskBackend(config, "video_generate")
		if berr != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5089, Message: berr.Error(), RequestID: "video-backend-not-found"})
			return
		}
		payload.BackendID = backend.ID
		payload.BackendName = backend.Name
		payload.BackendType = backend.BackendType
		payload.Endpoint = backend.BaseURL

		if businessStore.RealNameRequired(auth.UserID, config.OperationsSettings.RealName, "first_generate") {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4075, Message: "请先完成实名认证后再生成", RequestID: "realname-required-generate"})
			return
		}
		task := taskRepo.CreateTask(payload)
		prepared, ok, billingErr := businessStore.PrepareTaskForBilling(auth.UserID, task, config.OperationsSettings.Billing, auth.Nickname, c.ClientIP())
		if !ok {
			task = taskRepo.UpdateTask(prepared)
			c.JSON(http.StatusPaymentRequired, APIResponse{Code: 4089, Message: billingErr.Error(), Data: sanitizeTaskForUser(task), RequestID: "video-credit-insufficient"})
			return
		}
		task = prepared
		if task.Metadata == nil {
			task.Metadata = map[string]interface{}{}
		}
		task.Metadata["sandbox_only"] = !realModel
		task.Status = "processing"
		task.Metadata["workflow_status"] = "processing"
		task.Metadata["processing_started_at"] = time.Now()
		task = taskRepo.UpdateTask(task)
		vmem := businessStore.CurrentMembership(auth.UserID, config.OperationsSettings.Membership)
		ExecuteTaskAsync(businessStore, taskRepo, task, TaskCompletionOptions{
			UserID:           auth.UserID,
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
			QueuePriority:    vmem.QueuePriority,
			ConcurrencyLimit: vmem.ConcurrencyLimit,
		})
		c.JSON(http.StatusAccepted, SuccessResponse("video-task-accepted", sanitizeTaskForUser(task)))
	})
}

func buildUserStudioTools() []UserStudioToolRecord {
	return []UserStudioToolRecord{
		{ID: "image-generate", Group: "创作中心", Label: "图片生成", Description: "一处完成提示词、模型、画幅和结果预览。", Icon: "Sparkles", Capability: "image_generate", Route: "/workspace?tool=image-generate", Endpoint: "/api/image/generate", Enabled: true},
		{ID: "text-to-image", Group: "创作中心", Label: "文字生图", Description: "用中文需求快速生成商业视觉。", Icon: "TextCursorInput", Capability: "image_generate", Route: "/workspace?tool=text-to-image", Endpoint: "/api/image/generate", Enabled: true},
		{ID: "image-to-image", Group: "创作中心", Label: "图像生图", Description: "上传参考图，控制结构与风格。", Icon: "ImagePlus", Capability: "image_to_image", Route: "/workspace?tool=image-to-image", Endpoint: "/api/image/image-to-image", Requires: []string{"image"}, Enabled: true},
		{ID: "ecommerce", Group: "创作中心", Label: "电商商品图", Description: "面向淘宝、天猫、京东和小红书的商品图任务。", Icon: "ShoppingBag", Capability: "ecommerce_image", Route: "/workspace?tool=ecommerce", Endpoint: "/api/image/ecommerce", Requires: []string{"image_optional"}, Enabled: true},
		{ID: "repair", Group: "创作中心", Label: "图像修复", Description: "旧照、瑕疵、局部重绘和商品清理。", Icon: "WandSparkles", Capability: "image_edit", Route: "/workspace?tool=repair", Endpoint: "/api/image/repair", Requires: []string{"image"}, Enabled: true},
		{ID: "upscale", Group: "创作中心", Label: "高清放大", Description: "把低清素材放大到 1K、2K、4K。", Icon: "Maximize2", Capability: "image_upscale", Route: "/workspace?tool=upscale", Endpoint: "/api/image/upscale", Requires: []string{"image"}, Enabled: true},
		{ID: "remove-background", Group: "创作中心", Label: "背景移除", Description: "抠图、透明底和场景替换。", Icon: "Scissors", Capability: "background_replace", Route: "/workspace?tool=remove-background", Endpoint: "/api/image/remove-background", Requires: []string{"image"}, Enabled: true},
		{ID: "video", Group: "创作中心", Label: "视频生成", Description: "文生视频、图生视频。", Icon: "Clapperboard", Capability: "video_generate", Route: "/workspace?tool=video", Endpoint: "/api/video/generate", Enabled: true},
		{ID: "models", Group: "资源中心", Label: "模型库", Description: "按能力、供应商和积分消耗选择模型。", Icon: "Cpu", Capability: "model_library", Route: "/workspace?tool=models", Enabled: true},
		{ID: "prompts", Group: "资源中心", Label: "提示词库", Description: "搜索行业提示词，一键带入工作台。", Icon: "FileText", Capability: "prompt_library", Route: "/workspace?tool=prompts", Enabled: true},
		{ID: "cases", Group: "资源中心", Label: "案例库", Description: "查看本土商业案例并复用方向。", Icon: "GalleryHorizontalEnd", Capability: "case_library", Route: "/showcases", Enabled: true},
		{ID: "projects", Group: "资源中心", Label: "项目库", Description: "管理行业项目和素材。", Icon: "FolderKanban", Capability: "project_library", Route: "/projects", Enabled: true},
		{ID: "favorites", Group: "资源中心", Label: "收藏夹", Description: "沉淀喜欢的作品和提示词。", Icon: "Heart", Capability: "favorite_library", Route: "/favorites", Enabled: true},
		{ID: "works", Group: "我的资产", Label: "作品列表", Description: "查看、下载、收藏和复用作品。", Icon: "Images", Capability: "works", Route: "/works", Enabled: true},
		{ID: "tasks", Group: "我的资产", Label: "任务记录", Description: "查看生成状态、失败原因和重试。", Icon: "ListChecks", Capability: "tasks", Route: "/workspace?tool=tasks", Enabled: true},
		{ID: "downloads", Group: "我的资产", Label: "下载记录", Description: "快速找回最近下载的结果。", Icon: "Download", Capability: "downloads", Route: "/workspace?tool=downloads", Enabled: true},
		{ID: "billing", Group: "账户与计费", Label: "套餐充值", Description: "购买套餐和查看积分。", Icon: "CreditCard", Capability: "billing", Route: "/billing", Enabled: true},
		{ID: "orders", Group: "账户与计费", Label: "我的订单", Description: "查看充值订单和支付状态。", Icon: "ShoppingCart", Capability: "orders", Route: "/orders", Enabled: true},
		{ID: "ledger", Group: "账户与计费", Label: "积分流水", Description: "核对充值、扣减和退款。", Icon: "WalletCards", Capability: "ledger", Route: "/workspace?tool=ledger", Enabled: true},
		{ID: "account", Group: "账户与计费", Label: "个人设置", Description: "管理资料和偏好。", Icon: "UserCog", Capability: "account", Route: "/account", Enabled: true},
		{ID: "security", Group: "账户与计费", Label: "账号安全", Description: "管理 MFA 和登录安全。", Icon: "LockKeyhole", Capability: "security", Route: "/security", Enabled: true},
	}
}

func buildUserStudioModels(config PublicSiteConfig) []UserStudioModelRecord {
	models := make([]UserStudioModelRecord, 0)
	for _, backend := range config.ModelRouting.Backends {
		if !backend.Enabled {
			continue
		}
		models = append(models, UserStudioModelRecord{
			ID:          backend.ID,
			Name:        backend.Name,
			Vendor:      backend.BackendType,
			Capability:  backend.Capability,
			CreditLabel: modelCreditLabel(backend.Capability, config.OperationsSettings.Billing),
			Tags:        modelTagsForCapability(backend.Capability),
			Enabled:     backend.Enabled,
			Recommended: backend.Weight >= 80,
			Sandbox:     strings.Contains(backend.BaseURL, "local-preview") || strings.Contains(backend.BaseURL, "127.0.0.1"),
		})
	}
	models = append(models,
		UserStudioModelRecord{ID: "ecommerce-scene-pack", Name: "电商商品图场景包", Vendor: "Pixel Workshop", Capability: "ecommerce_image", CreditLabel: "按图片生成计费", Tags: []string{"电商", "商品图", "主图"}, Enabled: true, Recommended: true, Sandbox: true},
		UserStudioModelRecord{ID: "background-remove-sandbox", Name: "背景移除沙箱", Vendor: "Pixel Workshop", Capability: "background_replace", CreditLabel: "按图片处理计费", Tags: []string{"抠图", "透明底", "场景替换"}, Enabled: true, Sandbox: true},
		UserStudioModelRecord{ID: "video-sandbox", Name: "视频生成沙箱", Vendor: "Pixel Workshop", Capability: "video_generate", CreditLabel: "沙箱积分预估", Tags: []string{"文生视频", "图生视频", "运镜"}, Enabled: true, Sandbox: true},
	)
	return models
}

func modelCreditLabel(capability string, billing BillingSettingsConfig) string {
	req := CreateTaskRequest{TaskType: capability, Resolution: "1024x1024", GenerateCount: 1, Billing: billing}
	if capability == "text_assist" {
		return "文本辅助"
	}
	if capability == "video_generate" {
		req.Resolution = "*"
	}
	cost := EstimateTaskCost(req)
	amount, _ := cost["amount"].(float64)
	unit, _ := cost["unit"].(string)
	return strings.TrimSpace(strings.TrimRight(strings.TrimRight(strconv.FormatFloat(amount, 'f', 2, 64), "0"), ".")) + " " + unit + " / 次"
}

func modelTagsForCapability(capability string) []string {
	switch capability {
	case "text_assist":
		return []string{"提示词", "文案", "规划"}
	case "video_generate":
		return []string{"视频", "沙箱", "运镜"}
	default:
		return []string{"图片", "商业视觉", "可生成"}
	}
}
