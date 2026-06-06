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
	node := "image_generate"
	isText := isTextTaskType(taskType) || isWebTaskType(taskType)
	if isText {
		node = "text_assist"
	}
	backend, err := PickBackend(config.ModelRouting, node)
	if err != nil {
		return ModelBackendConfig{}, false, err
	}

	// 占位/空地址 → 回退到 Sub2API 默认网关，并按需覆盖模型代号。
	if !hasRealBackendURL(backend.BaseURL) {
		if isText {
			backend.BaseURL = config.OperationsSettings.Sub2API.TextBaseURL
			if m := envOr("SUB2API_TEXT_MODEL", ""); m != "" {
				backend.ModelCode = m
			}
		} else {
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
