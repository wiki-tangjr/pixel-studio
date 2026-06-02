package app

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type MarketItemRecord struct {
	ID          string   `json:"id"`
	Type        string   `json:"type"`
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Description string   `json:"description"`
	Icon        string   `json:"icon"`
	Tags        []string `json:"tags"`
	CreditLabel string   `json:"credit_label"`
	Status      string   `json:"status"`
	Enabled     bool     `json:"enabled"`
	Sandbox     bool     `json:"sandbox"`
	Featured    bool     `json:"featured"`
	UsedCount   int      `json:"used_count"`
}

type MarketCollection struct {
	Kind        string             `json:"kind"`
	Title       string             `json:"title"`
	Description string             `json:"description"`
	Categories  []string           `json:"categories"`
	Items       []MarketItemRecord `json:"items"`
}

type ConnectorRecord struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Category     string   `json:"category"`
	Description  string   `json:"description"`
	Icon         string   `json:"icon"`
	Status       string   `json:"status"`
	Sandbox      bool     `json:"sandbox"`
	Enabled      bool     `json:"enabled"`
	AdminOnly    bool     `json:"admin_only"`
	RequiredKeys []string `json:"required_keys"`
	LastTestedAt string   `json:"last_tested_at,omitempty"`
	LastResult   string   `json:"last_result,omitempty"`
}

type RewardProgramRecord struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	RewardLabel string `json:"reward_label"`
	Status      string `json:"status"`
	Deadline    string `json:"deadline"`
}

type RewardSubmissionRecord struct {
	ID          string `json:"id"`
	ProgramID   string `json:"program_id"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	Author      string `json:"author"`
	Status      string `json:"status"`
	RewardLabel string `json:"reward_label"`
	SubmittedAt string `json:"submitted_at"`
}

type ClientReleaseRecord struct {
	ID          string   `json:"id"`
	Platform    string   `json:"platform"`
	Version     string   `json:"version"`
	Status      string   `json:"status"`
	Description string   `json:"description"`
	DownloadURL string   `json:"download_url,omitempty"`
	Notes       []string `json:"notes"`
}

func RegisterEcosystemRoutes(r *gin.Engine) {
	for _, kind := range []string{"agents", "tools", "skills", "models", "prompts", "templates"} {
		routeKind := kind
		r.GET("/api/market/"+routeKind, func(c *gin.Context) {
			collection, ok := buildMarketCollection(routeKind)
			if !ok {
				c.JSON(http.StatusNotFound, APIResponse{Code: 4604, Message: "市场分类不存在", RequestID: "market-kind-not-found"})
				return
			}
			c.JSON(http.StatusOK, SuccessResponse("market-"+routeKind, collection))
		})
	}

	r.GET("/api/market/recent", RequireAuth(), func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("market-recent", []MarketItemRecord{
			marketItemByID("agent-commerce-main"),
			marketItemByID("skill-prompt-polish"),
			marketItemByID("template-xhs-cover"),
		}))
	})

	r.POST("/api/market/items/:id/favorite", RequireAuth(), func(c *gin.Context) {
		id := strings.TrimSpace(c.Param("id"))
		if id == "" {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4600, Message: "请选择收藏对象", RequestID: "market-favorite-invalid"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("market-favorite-updated", gin.H{
			"id":        id,
			"favorited": true,
		}))
	})

	r.POST("/api/market/items/:id/use", RequireAuth(), func(c *gin.Context) {
		id := strings.TrimSpace(c.Param("id"))
		item := marketItemByID(id)
		if item.ID == "" {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4605, Message: "市场资源不存在", RequestID: "market-use-not-found"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("market-item-use", gin.H{
			"id":       id,
			"type":     item.Type,
			"sandbox":  item.Sandbox,
			"route":    routeForMarketItem(item),
			"message":  "已带入工作台",
			"task_ref": "eco-" + id + "-" + time.Now().Format("150405"),
		}))
	})

	r.GET("/api/user/agents", RequireAuth(), func(c *gin.Context) {
		collection, _ := buildMarketCollection("agents")
		c.JSON(http.StatusOK, SuccessResponse("user-agents", collection.Items))
	})

	r.POST("/api/user/agents/:id/run", RequireAuth(), func(c *gin.Context) {
		runMarketResource(c, "agent")
	})

	r.GET("/api/user/skills", RequireAuth(), func(c *gin.Context) {
		collection, _ := buildMarketCollection("skills")
		c.JSON(http.StatusOK, SuccessResponse("user-skills", collection.Items))
	})

	r.POST("/api/user/skills/:id/run", RequireAuth(), func(c *gin.Context) {
		runMarketResource(c, "skill")
	})

	r.GET("/api/rewards/programs", func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("reward-programs", buildRewardPrograms()))
	})

	r.POST("/api/rewards/submissions", RequireAuth(), func(c *gin.Context) {
		var payload struct {
			ProgramID string `json:"program_id"`
			Title     string `json:"title"`
			Category  string `json:"category"`
		}
		if err := c.ShouldBindJSON(&payload); err != nil || strings.TrimSpace(payload.Title) == "" {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4610, Message: "投稿信息不完整", RequestID: "reward-submission-invalid"})
			return
		}
		auth, _ := GetAuthContext(c)
		c.JSON(http.StatusOK, SuccessResponse("reward-submission-created", RewardSubmissionRecord{
			ID:          "sub-" + time.Now().Format("20060102150405"),
			ProgramID:   payload.ProgramID,
			Title:       payload.Title,
			Category:    payload.Category,
			Author:      auth.Nickname,
			Status:      "pending",
			RewardLabel: "待审核",
			SubmittedAt: time.Now().Format(time.RFC3339),
		}))
	})

	r.GET("/api/user/reward-submissions", RequireAuth(), func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("user-reward-submissions", buildRewardSubmissions("user")))
	})

	r.GET("/api/client/releases", func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("client-releases", buildClientReleases()))
	})

	admin := r.Group("/api/admin")
	admin.Use(RequireAuth(), RequireAdmin())
	admin.GET("/connectors", func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("admin-connectors", buildConnectors()))
	})
	admin.POST("/connectors/:id/test", func(c *gin.Context) {
		connector := connectorByID(c.Param("id"))
		if connector.ID == "" {
			c.JSON(http.StatusNotFound, APIResponse{Code: 4620, Message: "连接器不存在", RequestID: "connector-not-found"})
			return
		}
		connector.LastTestedAt = time.Now().Format(time.RFC3339)
		connector.LastResult = "沙箱连通"
		c.JSON(http.StatusOK, SuccessResponse("connector-test-ok", connector))
	})
	admin.POST("/connectors/:id/enable", func(c *gin.Context) {
		updateConnectorEnabled(c, true)
	})
	admin.POST("/connectors/:id/disable", func(c *gin.Context) {
		updateConnectorEnabled(c, false)
	})
	admin.GET("/reward-submissions", func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("admin-reward-submissions", buildRewardSubmissions("admin")))
	})
	admin.POST("/reward-submissions/:id/approve", func(c *gin.Context) {
		reviewRewardSubmission(c, "approved")
	})
	admin.POST("/reward-submissions/:id/reject", func(c *gin.Context) {
		reviewRewardSubmission(c, "rejected")
	})
}

func runMarketResource(c *gin.Context, resourceType string) {
	id := strings.TrimSpace(c.Param("id"))
	item := marketItemByID(id)
	if item.ID == "" || !strings.EqualFold(item.Type, resourceType) {
		c.JSON(http.StatusNotFound, APIResponse{Code: 4606, Message: "资源不存在", RequestID: resourceType + "-run-not-found"})
		return
	}
	c.JSON(http.StatusOK, SuccessResponse(resourceType+"-run-created", gin.H{
		"id":        item.ID,
		"name":      item.Name,
		"sandbox":   item.Sandbox,
		"status":    "queued",
		"route":     routeForMarketItem(item),
		"result_id": "sandbox-" + item.ID + "-" + time.Now().Format("150405"),
	}))
}

func updateConnectorEnabled(c *gin.Context, enabled bool) {
	connector := connectorByID(c.Param("id"))
	if connector.ID == "" {
		c.JSON(http.StatusNotFound, APIResponse{Code: 4621, Message: "连接器不存在", RequestID: "connector-update-not-found"})
		return
	}
	connector.Enabled = enabled
	connector.Status = "已保存"
	c.JSON(http.StatusOK, SuccessResponse("connector-enabled-updated", connector))
}

func reviewRewardSubmission(c *gin.Context, status string) {
	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		c.JSON(http.StatusBadRequest, APIResponse{Code: 4612, Message: "投稿参数不正确", RequestID: "reward-review-invalid"})
		return
	}
	c.JSON(http.StatusOK, SuccessResponse("reward-submission-reviewed", gin.H{
		"id":          id,
		"status":      status,
		"reviewed_at": time.Now().Format(time.RFC3339),
	}))
}

func buildMarketCollection(kind string) (MarketCollection, bool) {
	switch strings.Trim(strings.ToLower(kind), "/") {
	case "agents":
		items := []MarketItemRecord{
			{ID: "agent-commerce-main", Type: "agent", Name: "电商主图智能体", Category: "电商", Description: "按平台尺寸生成主图、海报和详情页首屏。", Icon: "Bot", Tags: []string{"淘宝", "天猫", "京东"}, CreditLabel: "12 积分起", Status: "可用", Enabled: true, Featured: true, UsedCount: 1280},
			{ID: "agent-xhs-cover", Type: "agent", Name: "小红书封面智能体", Category: "内容", Description: "把商品和生活方式卖点组合成封面方案。", Icon: "NotebookTabs", Tags: []string{"封面", "种草"}, CreditLabel: "8 积分起", Status: "可用", Enabled: true, UsedCount: 916},
			{ID: "agent-photo-retouch", Type: "agent", Name: "影楼修图智能体", Category: "人像", Description: "面向婚纱、写真和证件照的精修流程。", Icon: "WandSparkles", Tags: []string{"人像", "精修"}, CreditLabel: "10 积分起", Status: "沙箱", Enabled: true, Sandbox: true, UsedCount: 431},
			{ID: "agent-home-design", Type: "agent", Name: "家装效果图智能体", Category: "空间", Description: "根据户型、风格和软装需求生成空间视觉。", Icon: "House", Tags: []string{"家装", "软装"}, CreditLabel: "16 积分起", Status: "沙箱", Enabled: true, Sandbox: true, UsedCount: 284},
			{ID: "agent-ad-poster", Type: "agent", Name: "广告海报智能体", Category: "营销", Description: "快速生成活动 KV、投放图和促销视觉。", Icon: "Megaphone", Tags: []string{"活动", "广告"}, CreditLabel: "14 积分起", Status: "可用", Enabled: true, Featured: true, UsedCount: 724},
			{ID: "agent-detail-page", Type: "agent", Name: "商品详情图智能体", Category: "电商", Description: "把卖点、场景和参数整理为详情页图片方案。", Icon: "PanelTop", Tags: []string{"详情页", "转化"}, CreditLabel: "18 积分起", Status: "沙箱", Enabled: true, Sandbox: true, UsedCount: 168},
		}
		return marketCollection("agents", "视觉智能体", "按行业封装完整创作流程，适合高频商业图片任务。", items), true
	case "tools":
		items := []MarketItemRecord{
			{ID: "tool-storage", Type: "tool", Name: "图片存储连接器", Category: "存储", Description: "连接本地存储、MinIO、S3 或 OSS，用于作品归档。", Icon: "Database", Tags: []string{"对象存储", "CDN"}, CreditLabel: "管理员配置", Status: "沙箱", Enabled: true, Sandbox: true, UsedCount: 86},
			{ID: "tool-ecommerce-assets", Type: "tool", Name: "电商素材连接器", Category: "素材", Description: "预留商品图、平台素材和品牌资产接入能力。", Icon: "ShoppingBag", Tags: []string{"商品", "素材"}, CreditLabel: "管理员配置", Status: "占位", Enabled: false, Sandbox: true, UsedCount: 24},
			{ID: "tool-model", Type: "tool", Name: "模型服务连接器", Category: "模型", Description: "统一管理模型节点、路由探测和沙箱调用。", Icon: "Cpu", Tags: []string{"模型", "路由"}, CreditLabel: "管理员配置", Status: "可用", Enabled: true, Sandbox: true, Featured: true, UsedCount: 142},
			{ID: "tool-payment", Type: "tool", Name: "支付沙箱连接器", Category: "支付", Description: "验证订单、回调、验签和积分入账链路。", Icon: "CreditCard", Tags: []string{"支付", "沙箱"}, CreditLabel: "管理员配置", Status: "沙箱", Enabled: true, Sandbox: true, UsedCount: 72},
			{ID: "tool-mail", Type: "tool", Name: "邮件通知连接器", Category: "通知", Description: "用于任务完成、订单和安全提醒的邮件沙箱。", Icon: "Mail", Tags: []string{"SMTP", "通知"}, CreditLabel: "管理员配置", Status: "沙箱", Enabled: true, Sandbox: true, UsedCount: 53},
			{ID: "tool-analytics", Type: "tool", Name: "数据分析连接器", Category: "分析", Description: "预留访问、转化和模型成本数据上报能力。", Icon: "ChartNoAxesCombined", Tags: []string{"统计", "看板"}, CreditLabel: "管理员配置", Status: "占位", Enabled: false, Sandbox: true, UsedCount: 18},
		}
		return marketCollection("tools", "外部工具 / 连接器", "把模型、存储、支付和通知能力统一接入后台。", items), true
	case "skills":
		items := []MarketItemRecord{
			{ID: "skill-prompt-polish", Type: "skill", Name: "提示词优化", Category: "提示词", Description: "把短需求补成可生成、可交付的中文提示词。", Icon: "Sparkles", Tags: []string{"提示词", "中文"}, CreditLabel: "2 积分起", Status: "可用", Enabled: true, Featured: true, UsedCount: 2018},
			{ID: "skill-product-enhance", Type: "skill", Name: "商品图增强", Category: "电商", Description: "增强主体质感、光线和平台首图可读性。", Icon: "BadgeCheck", Tags: []string{"商品", "增强"}, CreditLabel: "6 积分起", Status: "可用", Enabled: true, UsedCount: 732},
			{ID: "skill-bg-replace", Type: "skill", Name: "背景替换", Category: "改图", Description: "替换为纯色、场景或平台风格背景。", Icon: "Layers3", Tags: []string{"背景", "场景"}, CreditLabel: "5 积分起", Status: "沙箱", Enabled: true, Sandbox: true, UsedCount: 589},
			{ID: "skill-portrait-retouch", Type: "skill", Name: "人像精修", Category: "人像", Description: "保留真实质感的轻量人像优化。", Icon: "UserRoundCheck", Tags: []string{"人像", "修图"}, CreditLabel: "8 积分起", Status: "沙箱", Enabled: true, Sandbox: true, UsedCount: 266},
			{ID: "skill-batch-render", Type: "skill", Name: "批量出图", Category: "效率", Description: "把同一参数批量应用到多张素材。", Icon: "Rows3", Tags: []string{"批量", "效率"}, CreditLabel: "按张计费", Status: "占位", Enabled: false, Sandbox: true, UsedCount: 96},
			{ID: "skill-style-lock", Type: "skill", Name: "风格统一", Category: "品牌", Description: "统一同系列图片的色彩、镜头和构图。", Icon: "Palette", Tags: []string{"系列", "品牌"}, CreditLabel: "9 积分起", Status: "可用", Enabled: true, UsedCount: 351},
		}
		return marketCollection("skills", "生图技能包", "把常见创作动作封装成一键可用的技能。", items), true
	case "models":
		items := []MarketItemRecord{
			{ID: "model-commerce-fast", Type: "model", Name: "商业主图快速模型", Category: "图像", Description: "适合电商首图、活动封面和商品场景。", Icon: "Cpu", Tags: []string{"图像", "电商"}, CreditLabel: "8 积分/张", Status: "可用", Enabled: true, Featured: true, UsedCount: 1832},
			{ID: "model-retouch-sandbox", Type: "model", Name: "修图增强沙箱模型", Category: "修复", Description: "用于修复、放大和图像编辑链路演练。", Icon: "WandSparkles", Tags: []string{"沙箱", "修复"}, CreditLabel: "沙箱", Status: "沙箱", Enabled: true, Sandbox: true, UsedCount: 510},
			{ID: "model-video-sandbox", Type: "model", Name: "图生视频沙箱模型", Category: "视频", Description: "用于文生视频、图生视频流程预演。", Icon: "Clapperboard", Tags: []string{"视频", "沙箱"}, CreditLabel: "沙箱", Status: "沙箱", Enabled: true, Sandbox: true, UsedCount: 228},
		}
		return marketCollection("models", "模型市场", "按能力、成本和状态选择创作模型。", items), true
	case "prompts":
		items := []MarketItemRecord{
			{ID: "prompt-taobao-main", Type: "prompt", Name: "淘宝女装主图提示词", Category: "电商", Description: "适合服饰上新、真人试穿和手机首屏。", Icon: "FileText", Tags: []string{"淘宝", "服饰"}, CreditLabel: "免费", Status: "可用", Enabled: true, Featured: true, UsedCount: 1640},
			{ID: "prompt-xhs-note", Type: "prompt", Name: "小红书种草封面提示词", Category: "内容", Description: "突出生活方式、商品卖点和封面点击率。", Icon: "FileHeart", Tags: []string{"小红书", "封面"}, CreditLabel: "免费", Status: "可用", Enabled: true, UsedCount: 931},
			{ID: "prompt-home-style", Type: "prompt", Name: "家装软装场景提示词", Category: "空间", Description: "适合软装、民宿和房旅空间主视觉。", Icon: "House", Tags: []string{"家装", "空间"}, CreditLabel: "免费", Status: "可用", Enabled: true, UsedCount: 402},
		}
		return marketCollection("prompts", "提示词市场", "把成熟提示词一键带入工作台。", items), true
	case "templates":
		items := []MarketItemRecord{
			{ID: "template-ecommerce-main", Type: "template", Name: "电商主图模板", Category: "电商", Description: "商品主体、背景、光线和平台尺寸预设。", Icon: "LayoutTemplate", Tags: []string{"主图", "平台"}, CreditLabel: "免费", Status: "可用", Enabled: true, Featured: true, UsedCount: 1312},
			{ID: "template-live-cover", Type: "template", Name: "直播封面模板", Category: "营销", Description: "适合直播间预热、短视频封面和活动入口。", Icon: "Megaphone", Tags: []string{"直播", "封面"}, CreditLabel: "免费", Status: "可用", Enabled: true, UsedCount: 744},
			{ID: "template-detail-page", Type: "template", Name: "商品详情页模板", Category: "电商", Description: "将卖点、场景、规格和背书组织成详情图。", Icon: "PanelTop", Tags: []string{"详情页", "转化"}, CreditLabel: "沙箱", Status: "沙箱", Enabled: true, Sandbox: true, UsedCount: 198},
		}
		return marketCollection("templates", "场景模板市场", "按平台和场景复用成熟构图与参数。", items), true
	default:
		return MarketCollection{}, false
	}
}

func marketCollection(kind, title, description string, items []MarketItemRecord) MarketCollection {
	seen := map[string]bool{}
	categories := []string{"全部"}
	for _, item := range items {
		if item.Category != "" && !seen[item.Category] {
			seen[item.Category] = true
			categories = append(categories, item.Category)
		}
	}
	return MarketCollection{Kind: kind, Title: title, Description: description, Categories: categories, Items: items}
}

func marketItemByID(id string) MarketItemRecord {
	for _, kind := range []string{"agents", "tools", "skills", "models", "prompts", "templates"} {
		collection, _ := buildMarketCollection(kind)
		for _, item := range collection.Items {
			if item.ID == id {
				return item
			}
		}
	}
	return MarketItemRecord{}
}

func routeForMarketItem(item MarketItemRecord) string {
	switch item.Type {
	case "agent":
		return "/workspace?agent=" + item.ID
	case "skill":
		return "/workspace?skill=" + item.ID
	case "prompt", "template", "model":
		return "/workspace?resource=" + item.ID
	case "tool":
		return "/admin/connectors"
	default:
		return "/workspace"
	}
}

func buildConnectors() []ConnectorRecord {
	now := time.Now().Add(-2 * time.Hour).Format(time.RFC3339)
	return []ConnectorRecord{
		{ID: "storage", Name: "图片存储连接器", Category: "存储", Description: "本地、MinIO、S3、OSS 和 CDN 域名配置。", Icon: "Database", Status: "沙箱", Sandbox: true, Enabled: true, AdminOnly: true, RequiredKeys: []string{"endpoint", "bucket", "access_key"}, LastTestedAt: now, LastResult: "沙箱通过"},
		{ID: "model", Name: "模型服务连接器", Category: "模型", Description: "Base URL、API Key、模型编号和路由探测。", Icon: "Cpu", Status: "沙箱", Sandbox: true, Enabled: true, AdminOnly: true, RequiredKeys: []string{"base_url", "api_key", "model_id"}, LastTestedAt: now, LastResult: "路由可用"},
		{ID: "payment", Name: "支付沙箱连接器", Category: "支付", Description: "订单创建、回调验签、幂等和积分入账。", Icon: "CreditCard", Status: "沙箱", Sandbox: true, Enabled: true, AdminOnly: true, RequiredKeys: []string{"app_id", "merchant_id", "callback_secret"}, LastTestedAt: now, LastResult: "沙箱订单正常"},
		{ID: "mail", Name: "邮件通知连接器", Category: "通知", Description: "SMTP 沙箱测试和任务完成通知。", Icon: "Mail", Status: "沙箱", Sandbox: true, Enabled: true, AdminOnly: true, RequiredKeys: []string{"host", "port", "sender"}, LastTestedAt: now, LastResult: "Mailpit 可用"},
		{ID: "analytics", Name: "数据分析连接器", Category: "分析", Description: "访问、转化、模型成本和错误追踪预留。", Icon: "ChartNoAxesCombined", Status: "占位", Sandbox: true, Enabled: false, AdminOnly: true, RequiredKeys: []string{"dsn", "site_id"}, LastResult: "待配置"},
	}
}

func connectorByID(id string) ConnectorRecord {
	for _, item := range buildConnectors() {
		if item.ID == id {
			return item
		}
	}
	return ConnectorRecord{}
}

func buildRewardPrograms() []RewardProgramRecord {
	return []RewardProgramRecord{
		{ID: "template-call", Name: "电商模板征集", Category: "模板", Description: "投稿高转化主图、封面和详情页模板。", RewardLabel: "200-2000 积分", Status: "进行中", Deadline: "长期"},
		{ID: "prompt-call", Name: "提示词共创", Category: "提示词", Description: "提交行业提示词，审核通过后进入提示词市场。", RewardLabel: "50-500 积分", Status: "进行中", Deadline: "长期"},
		{ID: "case-call", Name: "案例投稿", Category: "案例", Description: "提交可公开展示的生图案例和参数。", RewardLabel: "100-800 积分", Status: "进行中", Deadline: "每月结算"},
		{ID: "agent-referral", Name: "代理商推广奖励", Category: "代理", Description: "代理商邀请客户完成首单后获得奖励。", RewardLabel: "按规则结算", Status: "后台配置", Deadline: "长期"},
	}
}

func buildRewardSubmissions(scope string) []RewardSubmissionRecord {
	items := []RewardSubmissionRecord{
		{ID: "sub-1001", ProgramID: "template-call", Title: "女装上新主图模板", Category: "模板", Author: "设计师A", Status: "pending", RewardLabel: "待评估", SubmittedAt: time.Now().Add(-18 * time.Hour).Format(time.RFC3339)},
		{ID: "sub-1002", ProgramID: "prompt-call", Title: "家装奶油风提示词", Category: "提示词", Author: "运营B", Status: "approved", RewardLabel: "300 积分", SubmittedAt: time.Now().Add(-48 * time.Hour).Format(time.RFC3339)},
	}
	if scope == "user" {
		return items[:1]
	}
	return items
}

func buildClientReleases() []ClientReleaseRecord {
	return []ClientReleaseRecord{
		{ID: "mac-helper", Platform: "Mac 桌面助手", Version: "0.1.0-sandbox", Status: "占位", Description: "用于本地素材拖拽、批量上传和任务提醒。", Notes: []string{"暂无真实安装包", "上线前需签名和自动更新配置"}},
		{ID: "windows-helper", Platform: "Windows 桌面助手", Version: "0.1.0-sandbox", Status: "占位", Description: "面向 Windows 运营电脑的素材同步助手。", Notes: []string{"暂无真实安装包", "保留下载入口和版本结构"}},
		{ID: "browser-plugin", Platform: "浏览器插件", Version: "planned", Status: "规划中", Description: "预留网页素材采集、提示词保存和作品收藏入口。", Notes: []string{"不伪造真实下载", "后续接入插件包后开放"}},
	}
}
