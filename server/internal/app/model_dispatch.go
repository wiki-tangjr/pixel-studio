package app

import "strings"

// hasRealBackendURL 判断后端地址是否指向真实网关（非空且非 local-preview 占位）。
func hasRealBackendURL(baseURL string) bool {
	return baseURL != "" && !strings.HasPrefix(baseURL, "local-preview")
}

// resolveTaskBackend 根据任务类型选择模型路由节点，并补全/归一化网关地址、密钥与模型代号。
// 文本/建站走 text_assist 节点，其余按图像节点处理。
// 当配置仍是 local-preview 占位（未在后台配置真实接口）时，回退到 Sub2API 默认地址，
// 并允许用 SUB2API_TEXT_MODEL / SUB2API_IMAGE_MODEL 覆盖占位模型代号。
// 返回：归一化后的有效后端、是否启用真实模型、错误。
func resolveTaskBackend(config PublicSiteConfig, taskType string) (ModelBackendConfig, bool, error) {
	isText := isTextTaskType(taskType) || isWebTaskType(taskType)
	isVideo := isVideoTaskType(taskType)

	var backend ModelBackendConfig
	if isVideo {
		// 视频优先用运营设置（配置中心）里配置的视频后端（含加密密钥）；否则回退到路由的视频节点。
		if vb, ok := pickVideoBackend(config.OperationsSettings.VideoModels); ok {
			backend = vb
		} else {
			picked, err := PickBackend(config.ModelRouting, "video_generate")
			if err != nil {
				return ModelBackendConfig{}, false, err
			}
			backend = picked
		}
	} else {
		node := "image_generate"
		if isText {
			node = "text_assist"
		}
		picked, err := PickBackend(config.ModelRouting, node)
		if err != nil {
			return ModelBackendConfig{}, false, err
		}
		backend = picked
	}

	// 占位/空地址 → 回退到 Sub2API 默认网关，并按需覆盖模型代号。
	if !hasRealBackendURL(backend.BaseURL) {
		switch {
		case isVideo:
			backend.BaseURL = config.OperationsSettings.Sub2API.VideoBaseURL
			if m := envOr("SUB2API_VIDEO_MODEL", ""); m != "" {
				backend.ModelCode = m
			}
		case isText:
			backend.BaseURL = config.OperationsSettings.Sub2API.TextBaseURL
			if m := envOr("SUB2API_TEXT_MODEL", ""); m != "" {
				backend.ModelCode = m
			}
		default:
			backend.BaseURL = config.OperationsSettings.Sub2API.ImageBaseURL
			if m := envOr("SUB2API_IMAGE_MODEL", ""); m != "" {
				backend.ModelCode = m
			}
		}
	}
	if backend.APIKey == "" {
		backend.APIKey = config.OperationsSettings.Sub2API.APIKey
	}

	// 仅当存在真实网关地址时才启用真实模型，否则交由下游走沙箱兜底。
	realModel := (config.OperationsSettings.ExternalServices.ModelServiceEnabled || EnvBool("MODEL_SERVICE_ENABLED", false)) && hasRealBackendURL(backend.BaseURL)
	return backend, realModel, nil
}

// pickVideoBackend 从运营设置的视频后端里挑一个「启用且配置了真实地址」的（按权重取最高）。
func pickVideoBackend(settings VideoModelSettingsConfig) (ModelBackendConfig, bool) {
	if !settings.Enabled {
		return ModelBackendConfig{}, false
	}
	var selected ModelBackendConfig
	found := false
	for _, b := range settings.Backends {
		if !b.Enabled || !hasRealBackendURL(b.BaseURL) {
			continue
		}
		if !found || b.Weight > selected.Weight {
			selected = b
			found = true
		}
	}
	return selected, found
}
