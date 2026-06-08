package app

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type CreatorToolConfig struct {
	Mode          string             `json:"mode"`
	Label         string             `json:"label"`
	Description   string             `json:"description"`
	Placeholder   string             `json:"placeholder"`
	ActionLabel   string             `json:"action_label"`
	Route         string             `json:"route"`
	TaskType      string             `json:"task_type,omitempty"`
	SupportsFile  bool               `json:"supports_file"`
	RequiresText  bool               `json:"requires_text"`
	Status        string             `json:"status"`
	Parameters    []CreatorParameter `json:"parameters,omitempty"`
	SamplePrompts []string           `json:"sample_prompts,omitempty"`
}

type CreatorParameter struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Default string   `json:"default"`
	Options []string `json:"options"`
}

type CreatorActionRequest struct {
	Mode           string `json:"mode"`
	Action         string `json:"action"`
	Prompt         string `json:"prompt"`
	Resolution     string `json:"resolution"`
	AspectRatio    string `json:"aspect_ratio"`
	GenerateCount  int    `json:"generate_count"`
	InputAssetURL  string `json:"input_asset_url"`
	InputAssetName string `json:"input_asset_name"`
}

type CreatorActionResponse struct {
	Mode          string                      `json:"mode"`
	Status        string                      `json:"status"`
	Message       string                      `json:"message"`
	Route         string                      `json:"route"`
	Prompt        string                      `json:"prompt,omitempty"`
	RefinedPrompt string                      `json:"refined_prompt,omitempty"`
	Task          *TaskRecord                 `json:"task,omitempty"`
	Conversation  *ConversationRecord         `json:"conversation,omitempty"`
	Messages      []ConversationMessageRecord `json:"messages,omitempty"`
	Assets        []CreatorAssetResult        `json:"assets,omitempty"`
	Agents        []CreatorAgentResult        `json:"agents,omitempty"`
	WebDraft      map[string]interface{}      `json:"web_draft,omitempty"`
	NextActions   []string                    `json:"next_actions,omitempty"`
}

type CreatorAssetResult struct {
	ID          int64    `json:"id"`
	Title       string   `json:"title"`
	SceneCode   string   `json:"scene_code"`
	ImageURL    string   `json:"image_url"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Route       string   `json:"route"`
}

type CreatorAgentResult struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Capabilities []string `json:"capabilities"`
	Route        string   `json:"route"`
}

func RegisterCreatorHubRoutes(r *gin.Engine, configStore *ConfigStore, repos *AppRepositories) {
	r.GET("/api/public/creator-tools", func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("creator-tools", creatorToolConfigs()))
	})

	r.POST("/api/public/creator-actions", func(c *gin.Context) {
		var payload CreatorActionRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4090, Message: err.Error(), RequestID: "creator-action-invalid"})
			return
		}

		response, statusCode, apiErr := handlePublicCreatorAction(c, payload, configStore, repos)
		if apiErr != nil {
			c.JSON(statusCode, *apiErr)
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("creator-action", response))
	})
}

func creatorToolConfigs() []CreatorToolConfig {
	return []CreatorToolConfig{
		{
			Mode:          "text",
			Label:         "文字生成",
			Description:   "生成商业文案、提示词和脚本。",
			Placeholder:   "描述你要写的内容，例如：给这款护肤品写一段小红书种草文案。",
			ActionLabel:   "生成文案",
			Route:         "/workspace?mode=text",
			TaskType:      "text_assist",
			RequiresText:  true,
			Status:        "ready",
			Parameters:    []CreatorParameter{{Key: "tone", Label: "语气", Default: "商业清晰", Options: []string{"商业清晰", "小红书", "详情页", "短视频"}}},
			SamplePrompts: []string{"把产品卖点改成适合小红书的短文案", "帮我整理一组淘宝主图提示词"},
		},
		{
			Mode:         "image",
			Label:        "图片生成",
			Description:  "文生图、图生图和商业主图预览。",
			Placeholder:  "描述你想生成的商业图片，例如：中国电商商品主图，真实棚拍质感，主体清晰。",
			ActionLabel:  "生成图片",
			Route:        "/workspace?type=image_generate",
			TaskType:     "image_generate",
			SupportsFile: true,
			RequiresText: true,
			Status:       "ready",
			Parameters: []CreatorParameter{
				{Key: "resolution", Label: "清晰度", Default: "1K", Options: []string{"1K", "2K", "4K"}},
				{Key: "aspect_ratio", Label: "画幅", Default: "1:1", Options: []string{"1:1", "3:4", "16:9"}},
			},
			SamplePrompts: []string{"中国电商品牌商品主图，米白背景，柔光，主体清晰", "国货美妆产品 KV，轻微金色点缀，高级棚拍"},
		},
		{
			Mode:         "video",
			Label:        "视频生成",
			Description:  "文生视频、首尾帧视频和短片脚本。",
			Placeholder:  "描述你想生成的视频，例如：护肤品 5 秒电商短视频，镜头缓慢推进。",
			ActionLabel:  "生成视频",
			Route:        "/workspace?type=video_generate",
			TaskType:     "video_generate",
			SupportsFile: true,
			RequiresText: true,
			Status:       "sandbox",
			Parameters: []CreatorParameter{
				{Key: "duration", Label: "时长", Default: "5秒", Options: []string{"5秒", "10秒", "15秒"}},
				{Key: "aspect_ratio", Label: "画幅", Default: "16:9", Options: []string{"16:9", "9:16", "1:1"}},
			},
			SamplePrompts: []string{"产品从桌面中央缓慢旋转，暖光反射，5 秒短视频", "民宿房间窗帘轻动，镜头从床品推到窗边"},
		},
		{
			Mode:          "web",
			Label:         "网页生成",
			Description:   "把一句需求转成可继续编辑的页面草案。",
			Placeholder:   "描述你要生成的页面，例如：一个国货护肤品新品落地页，包含首屏、卖点和套餐。",
			ActionLabel:   "生成网页草案",
			Route:         "/projects?type=web_generate",
			TaskType:      "web_generate",
			RequiresText:  true,
			Status:        "sandbox",
			Parameters:    []CreatorParameter{{Key: "page_type", Label: "页面类型", Default: "落地页", Options: []string{"落地页", "活动页", "作品集", "店铺页"}}},
			SamplePrompts: []string{"生成一个美妆品牌新品落地页结构", "帮我做一个影楼客资转化页草案"},
		},
		{
			Mode:          "assets",
			Label:         "素材市场",
			Description:   "搜索案例、行业模板和可复用提示词。",
			Placeholder:   "搜索素材，例如：淘宝主图、民宿房间、婚纱样片。",
			ActionLabel:   "搜索素材",
			Route:         "/showcases",
			Status:        "ready",
			SamplePrompts: []string{"电商商品主图", "家装软装场景", "影楼人像修复"},
		},
		{
			Mode:          "agent",
			Label:         "智能体",
			Description:   "调用行业助手，拆解需求并推荐下一步。",
			Placeholder:   "说出你的目标，例如：我要做一批淘宝女装主图，帮我拆流程。",
			ActionLabel:   "启动智能体",
			Route:         "/workspace?mode=agent",
			TaskType:      "agent_run",
			RequiresText:  true,
			Status:        "ready",
			SamplePrompts: []string{"帮我把淘宝女装主图拆成可执行步骤", "作为影楼修图助手，帮我整理客户素材处理流程"},
		},
	}
}

func handlePublicCreatorAction(c *gin.Context, payload CreatorActionRequest, configStore *ConfigStore, repos *AppRepositories) (CreatorActionResponse, int, *APIResponse) {
	mode := normalizeCreatorMode(payload.Mode)
	payload.Prompt = strings.TrimSpace(payload.Prompt)
	if payload.GenerateCount <= 0 {
		payload.GenerateCount = 1
	}
	if payload.Resolution == "" {
		payload.Resolution = creatorDefaultResolution(mode, payload.AspectRatio)
	}
	if payload.AspectRatio == "" {
		payload.AspectRatio = "1:1"
	}
	if creatorModeRequiresText(mode) && payload.Prompt == "" {
		return CreatorActionResponse{}, http.StatusBadRequest, &APIResponse{Code: 4091, Message: "请输入需求内容", RequestID: "creator-action-prompt-required"}
	}

	config, err := configStore.LoadPublicSiteConfig()
	if err != nil {
		return CreatorActionResponse{}, http.StatusInternalServerError, &APIResponse{Code: 5090, Message: "创作配置读取失败", RequestID: "creator-action-config-load-failed"}
	}
	if config.OperationsSettings.Generation.PromptModerationEnabled && containsSensitiveWord(payload.Prompt, config.OperationsSettings.Security.SensitiveWords) {
		return CreatorActionResponse{}, http.StatusBadRequest, &APIResponse{Code: 4092, Message: "提示词包含不可用内容", RequestID: "creator-action-prompt-sensitive"}
	}
	if strings.EqualFold(strings.TrimSpace(payload.Action), "refine") {
		return CreatorActionResponse{
			Mode:          mode,
			Status:        "succeeded",
			Message:       "提示词已优化。",
			Route:         creatorRouteForMode(mode),
			Prompt:        payload.Prompt,
			RefinedPrompt: refineCreatorPrompt(payload.Prompt, mode),
			NextActions:   []string{"继续编辑", "开始生成"},
		}, http.StatusOK, nil
	}

	switch mode {
	case "assets":
		assets := searchCreatorAssets(payload.Prompt, DefaultShowcases(), 8)
		return CreatorActionResponse{
			Mode:        mode,
			Status:      "succeeded",
			Message:     "已找到可复用案例和提示词。",
			Route:       routeWithQuery("/showcases", "q", payload.Prompt),
			Assets:      assets,
			NextActions: []string{"查看案例", "复用提示词", "进入工作台"},
		}, http.StatusOK, nil
	case "text":
		conversation := repos.Conversation.CreateConversation(CreateConversationRequest{
			Title:     creatorFirstNonEmpty(shortTitleFromPrompt(payload.Prompt), "首页文字生成"),
			SceneCode: "general",
		})
		userMessage := repos.Conversation.AddMessage(conversation.ID, AddConversationMessageRequest{Role: "user", Content: payload.Prompt})
		refined := refineCreatorPrompt(payload.Prompt, mode)
		assistantMessage := repos.Conversation.AddMessage(conversation.ID, AddConversationMessageRequest{Role: "assistant", Content: refined})
		return CreatorActionResponse{
			Mode:          mode,
			Status:        "succeeded",
			Message:       "文案已生成，并保存到创作会话。",
			Route:         "/workspace?mode=text",
			Prompt:        payload.Prompt,
			RefinedPrompt: refined,
			Conversation:  &conversation,
			Messages:      []ConversationMessageRecord{userMessage, assistantMessage},
			NextActions:   []string{"继续对话", "生成配图", "保存到项目库"},
		}, http.StatusOK, nil
	case "agent":
		agents := recommendCreatorAgents(payload.Prompt)
		conversation := repos.Conversation.CreateConversation(CreateConversationRequest{
			Title:     creatorFirstNonEmpty(shortTitleFromPrompt(payload.Prompt), "智能体任务"),
			SceneCode: inferSceneFromPrompt(payload.Prompt),
		})
		userMessage := repos.Conversation.AddMessage(conversation.ID, AddConversationMessageRequest{Role: "user", Content: payload.Prompt})
		assistantMessage := repos.Conversation.AddMessage(conversation.ID, AddConversationMessageRequest{Role: "assistant", Content: buildAgentPlan(payload.Prompt, agents)})
		return CreatorActionResponse{
			Mode:         mode,
			Status:       "succeeded",
			Message:      "智能体已拆解任务，并推荐下一步。",
			Route:        "/workspace?mode=agent",
			Conversation: &conversation,
			Messages:     []ConversationMessageRecord{userMessage, assistantMessage},
			Agents:       agents,
			NextActions:  []string{"进入工作台", "选择行业模板", "创建生成任务"},
		}, http.StatusOK, nil
	case "web":
		task := createCreatorPreviewTask(payload, config, repos, "web_generate", "text_assist", c.ClientIP())
		webDraft := map[string]interface{}{
			"title":       creatorFirstNonEmpty(shortTitleFromPrompt(payload.Prompt), "商业落地页草案"),
			"sections":    []string{"首屏价值", "核心卖点", "案例展示", "套餐转化", "联系入口"},
			"status":      "sandbox_draft",
			"preview_url": "/projects?type=web_generate",
		}
		task.Metadata["web_draft"] = webDraft
		task = repos.Task.UpdateTask(task)
		return CreatorActionResponse{
			Mode:        mode,
			Status:      "succeeded",
			Message:     "网页草案任务已创建，可到项目库继续编辑。",
			Route:       "/projects?type=web_generate",
			Task:        sanitizeTaskPtrForUser(task),
			WebDraft:    webDraft,
			NextActions: []string{"查看项目", "继续生成页面", "导出需求"},
		}, http.StatusOK, nil
	case "video":
		task := createCreatorPreviewTask(payload, config, repos, "video_generate", "video_generate", c.ClientIP())
		return CreatorActionResponse{
			Mode:        mode,
			Status:      "succeeded",
			Message:     "视频沙箱任务已创建，当前不会调用生产模型。",
			Route:       "/workspace?type=video_generate",
			Task:        sanitizeTaskPtrForUser(task),
			NextActions: []string{"查看任务", "补充首尾帧", "进入工作台"},
		}, http.StatusOK, nil
	default:
		task := createCreatorPreviewTask(payload, config, repos, "image_generate", "image_generate", c.ClientIP())
		return CreatorActionResponse{
			Mode:        "image",
			Status:      "succeeded",
			Message:     "图片生成任务已创建，并返回沙箱预览结果。",
			Route:       "/workspace?type=image_generate",
			Task:        sanitizeTaskPtrForUser(task),
			NextActions: []string{"查看作品", "继续处理", "下载预览"},
		}, http.StatusOK, nil
	}
}

func creatorRouteForMode(mode string) string {
	switch normalizeCreatorMode(mode) {
	case "text":
		return "/workspace?mode=text"
	case "video":
		return "/workspace?type=video_generate"
	case "web":
		return "/projects?type=web_generate"
	case "assets":
		return "/showcases"
	case "agent":
		return "/workspace?mode=agent"
	default:
		return "/workspace?type=image_generate"
	}
}

func createCreatorPreviewTask(payload CreatorActionRequest, config PublicSiteConfig, repos *AppRepositories, taskType string, capability string, ip string) TaskRecord {
	req := CreateTaskRequest{
		UserID:         0,
		TaskType:       taskType,
		SceneCode:      inferSceneFromPrompt(payload.Prompt),
		Prompt:         refineCreatorPrompt(payload.Prompt, taskType),
		GenerateCount:  payload.GenerateCount,
		Resolution:     creatorResolutionToPixels(payload.Resolution, payload.AspectRatio),
		InputAssetURL:  payload.InputAssetURL,
		OutputAssetURL: "",
		Billing:        config.OperationsSettings.Billing,
	}
	if req.Prompt == "" {
		req.Prompt = "生成一张高质量商业可用的行业视觉资产。"
	}
	if req.GenerateCount <= 0 {
		req.GenerateCount = 1
	}
	_ = applyGenerationPolicy(&req, config.OperationsSettings.Generation)
	if backend, err := PickBackend(config.ModelRouting, capability); err == nil {
		req.BackendID = backend.ID
		req.BackendName = backend.Name
		req.BackendType = backend.BackendType
		req.Endpoint = backend.BaseURL
	}
	task := repos.Task.CreateTask(req)
	task = CompleteTaskForLocalPreview(task)
	task.UserID = 0
	if task.Metadata == nil {
		task.Metadata = map[string]interface{}{}
	}
	task.Metadata["creator_mode"] = normalizeCreatorMode(payload.Mode)
	task.Metadata["aspect_ratio"] = payload.AspectRatio
	task.Metadata["input_asset_name"] = payload.InputAssetName
	task.Metadata["request_ip"] = ip
	task.Metadata["sandbox_only"] = taskType == "video_generate" || taskType == "web_generate"
	return repos.Task.UpdateTask(task)
}

func normalizeCreatorMode(mode string) string {
	mode = strings.ToLower(strings.TrimSpace(mode))
	switch mode {
	case "text", "image", "video", "web", "assets", "asset", "market", "agent":
		if mode == "asset" || mode == "market" {
			return "assets"
		}
		return mode
	default:
		return "image"
	}
}

func creatorModeRequiresText(mode string) bool {
	switch normalizeCreatorMode(mode) {
	case "assets":
		return false
	default:
		return true
	}
}

func creatorDefaultResolution(mode string, ratio string) string {
	if normalizeCreatorMode(mode) == "video" {
		return "1280x720"
	}
	return creatorResolutionToPixels("1K", ratio)
}

func creatorResolutionToPixels(resolution string, ratio string) string {
	resolution = strings.ToUpper(strings.TrimSpace(resolution))
	ratio = strings.TrimSpace(ratio)
	switch resolution {
	case "4K":
		switch ratio {
		case "16:9":
			return "3840x2160"
		case "9:16", "3:4":
			return "2160x3840"
		default:
			return "4096x4096"
		}
	case "2K":
		switch ratio {
		case "16:9":
			return "2048x1152"
		case "9:16", "3:4":
			return "1152x2048"
		default:
			return "2048x2048"
		}
	default:
		switch ratio {
		case "16:9":
			return "1536x864"
		case "3:4", "9:16":
			return "1024x1536"
		default:
			return "1024x1024"
		}
	}
}

func refineCreatorPrompt(prompt string, mode string) string {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return ""
	}
	if strings.Contains(prompt, "商业摄影级光线") || normalizeCreatorMode(mode) == "text" {
		if normalizeCreatorMode(mode) == "text" {
			return "已整理为更适合投放的短文案：\n" + prompt + "\n\n建议保持卖点清楚、场景具体、行动明确。"
		}
		return prompt
	}
	return strings.TrimRight(prompt, "。.") + "，商业摄影级光线，主体清晰，构图干净，材质真实，无文字，无水印。"
}

func inferSceneFromPrompt(prompt string) string {
	text := strings.ToLower(prompt)
	switch {
	case strings.Contains(text, "淘宝"), strings.Contains(text, "京东"), strings.Contains(text, "电商"), strings.Contains(text, "商品"):
		return "ecommerce"
	case strings.Contains(text, "服装"), strings.Contains(text, "美妆"), strings.Contains(text, "模特"):
		return "fashion_beauty"
	case strings.Contains(text, "影楼"), strings.Contains(text, "证件照"), strings.Contains(text, "婚纱"):
		return "photo_studio"
	case strings.Contains(text, "家装"), strings.Contains(text, "室内"), strings.Contains(text, "民宿"), strings.Contains(text, "酒店"):
		return "interior_design"
	case strings.Contains(text, "品牌"), strings.Contains(text, "海报"), strings.Contains(text, "包装"):
		return "graphic_design"
	default:
		return "ecommerce"
	}
}

func searchCreatorAssets(query string, showcases []ShowcaseRecord, limit int) []CreatorAssetResult {
	query = strings.ToLower(strings.TrimSpace(query))
	results := make([]CreatorAssetResult, 0, limit)
	for _, item := range showcases {
		text := strings.ToLower(item.Title + " " + item.SceneCode + " " + item.Description + " " + strings.Join(item.Tags, " "))
		if query == "" || strings.Contains(text, query) {
			results = append(results, CreatorAssetResult{
				ID:          item.ID,
				Title:       item.Title,
				SceneCode:   item.SceneCode,
				ImageURL:    item.ImageURL,
				Description: item.Description,
				Tags:        item.Tags,
				Route:       "/showcases/" + int64ToString(item.ID),
			})
			if len(results) >= limit {
				return results
			}
		}
	}
	if len(results) == 0 && len(showcases) > 0 {
		for _, item := range showcases {
			results = append(results, CreatorAssetResult{
				ID:          item.ID,
				Title:       item.Title,
				SceneCode:   item.SceneCode,
				ImageURL:    item.ImageURL,
				Description: item.Description,
				Tags:        item.Tags,
				Route:       "/showcases/" + int64ToString(item.ID),
			})
			if len(results) >= limit {
				break
			}
		}
	}
	return results
}

func recommendCreatorAgents(prompt string) []CreatorAgentResult {
	scene := inferSceneFromPrompt(prompt)
	base := []CreatorAgentResult{
		{ID: "prompt-director", Name: "提示词导演", Description: "把模糊需求拆成稳定可生成的提示词。", Capabilities: []string{"提示词优化", "画面拆解", "负向约束"}, Route: "/workspace?mode=agent&agent=prompt-director"},
		{ID: "commerce-operator", Name: "电商视觉顾问", Description: "面向主图、详情图和活动图给出转化建议。", Capabilities: []string{"主图策略", "卖点结构", "素材复用"}, Route: "/workspace?mode=agent&agent=commerce-operator"},
		{ID: "asset-curator", Name: "素材整理助手", Description: "把项目素材、案例和作品整理成可复用资产。", Capabilities: []string{"素材归档", "标签建议", "二次创作"}, Route: "/projects?agent=asset-curator"},
	}
	if scene == "interior_design" {
		base[1] = CreatorAgentResult{ID: "space-planner", Name: "空间视觉顾问", Description: "为室内、民宿和房旅空间拆解镜头与风格。", Capabilities: []string{"空间风格", "镜头建议", "软装提示词"}, Route: "/workspace?mode=agent&agent=space-planner"}
	}
	return base
}

func buildAgentPlan(prompt string, agents []CreatorAgentResult) string {
	names := make([]string, 0, len(agents))
	for _, agent := range agents {
		names = append(names, agent.Name)
	}
	return "已拆解需求：" + prompt + "\n建议先由「" + strings.Join(names, "、") + "」协同处理：先明确场景，再补充提示词，最后生成并沉淀到项目库。"
}

func shortTitleFromPrompt(prompt string) string {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return ""
	}
	runes := []rune(prompt)
	if len(runes) > 18 {
		return string(runes[:18]) + "..."
	}
	return prompt
}

func creatorFirstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func routeWithQuery(route string, key string, value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return route
	}
	return route + "?" + url.QueryEscape(key) + "=" + url.QueryEscape(value)
}

func int64ToString(value int64) string {
	return strconv.FormatInt(value, 10)
}
