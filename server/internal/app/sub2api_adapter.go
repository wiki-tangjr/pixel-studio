package app

type RoutedImageGeneratePayload struct {
	BackendID      string   `json:"backend_id"`
	BackendName    string   `json:"backend_name"`
	BackendType    string   `json:"backend_type"`
	Endpoint       string   `json:"endpoint"`
	ModelCode      string   `json:"model_code"`
	TaskType       string   `json:"task_type"`
	SceneCode      string   `json:"scene_code,omitempty"`
	Prompt         string   `json:"prompt"`
	GenerateCount  int      `json:"generate_count"`
	Resolution     string   `json:"resolution"`
	ReferenceURLs  []string `json:"reference_urls,omitempty"`
	TimeoutSeconds int      `json:"timeout_seconds"`
	RetryCount     int      `json:"retry_count"`
}

type RoutedTextAssistPayload struct {
	BackendID      string                   `json:"backend_id"`
	BackendName    string                   `json:"backend_name"`
	BackendType    string                   `json:"backend_type"`
	Endpoint       string                   `json:"endpoint"`
	ModelCode      string                   `json:"model_code"`
	System         string                   `json:"system"`
	Messages       []map[string]interface{} `json:"messages"`
	TimeoutSeconds int                      `json:"timeout_seconds"`
	RetryCount     int                      `json:"retry_count"`
}

func BuildImageGeneratePayload(req CreateTaskRequest, backend ModelBackendConfig) RoutedImageGeneratePayload {
	referenceURLs := make([]string, 0, 1)
	if req.InputAssetURL != "" {
		referenceURLs = append(referenceURLs, req.InputAssetURL)
	}

	return RoutedImageGeneratePayload{
		BackendID:      backend.ID,
		BackendName:    backend.Name,
		BackendType:    backend.BackendType,
		Endpoint:       backend.BaseURL,
		ModelCode:      backend.ModelCode,
		TaskType:       req.TaskType,
		SceneCode:      req.SceneCode,
		Prompt:         req.Prompt,
		GenerateCount:  req.GenerateCount,
		Resolution:     req.Resolution,
		ReferenceURLs:  referenceURLs,
		TimeoutSeconds: backend.TimeoutSeconds,
		RetryCount:     backend.RetryCount,
	}
}

func BuildTextAssistPayload(messages []ConversationMessageRecord, backend ModelBackendConfig) RoutedTextAssistPayload {
	payloadMessages := make([]map[string]interface{}, 0, len(messages))
	for _, message := range messages {
		payloadMessages = append(payloadMessages, map[string]interface{}{
			"role":    message.Role,
			"content": message.Content,
		})
	}

	return RoutedTextAssistPayload{
		BackendID:      backend.ID,
		BackendName:    backend.Name,
		BackendType:    backend.BackendType,
		Endpoint:       backend.BaseURL,
		ModelCode:      backend.ModelCode,
		System:         "你是一个行业化 AI 生图提示词助手，负责把用户需求整理成更适合图像生成的描述。",
		Messages:       payloadMessages,
		TimeoutSeconds: backend.TimeoutSeconds,
		RetryCount:     backend.RetryCount,
	}
}
