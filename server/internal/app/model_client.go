package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// 真实模型执行：调用 OpenAI 兼容网关（如 sub2api）的 /v1/images/generations。
// 仅在 MODEL_SERVICE_ENABLED 且模型节点配置了 base_url+api_key 时启用；否则走沙箱本地预览。

type imageGenRequest struct {
	Model          string `json:"model,omitempty"`
	Prompt         string `json:"prompt"`
	N              int    `json:"n,omitempty"`
	Size           string `json:"size,omitempty"`
	ResponseFormat string `json:"response_format,omitempty"`
}

type imageGenResponse struct {
	Data []struct {
		URL     string `json:"url"`
		B64JSON string `json:"b64_json"`
	} `json:"data"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// isPromptImageTaskType 仅这些"由提示词直接出图"的任务走真实文生图接口；
// 需要输入图的（图生图/修复/放大/抠图）与视频暂仍走沙箱，后续接入再扩展。
func isPromptImageTaskType(taskType string) bool {
	switch taskType {
	case "image_generate", "text_to_image", "ecommerce_image":
		return true
	}
	return false
}

// normalizeImageSize 把清晰度/分辨率归一成网关可识别的 WxH。
func normalizeImageSize(resolution string) string {
	r := strings.TrimSpace(strings.ToLower(resolution))
	switch r {
	case "", "1k":
		return "1024x1024"
	case "2k":
		return "2048x2048"
	case "4k":
		return "4096x4096"
	}
	if strings.Contains(r, "x") {
		return r
	}
	return "1024x1024"
}

// CallImageModel 向模型网关发起文生图请求，返回图片 URL 列表。
func CallImageModel(backend ModelBackendConfig, prompt string, n int, size string) ([]string, error) {
	base := strings.TrimRight(strings.TrimSpace(backend.BaseURL), "/")
	if base == "" {
		return nil, errors.New("模型节点未配置 base_url")
	}
	if strings.TrimSpace(backend.APIKey) == "" {
		return nil, errors.New("模型节点未配置 api_key")
	}
	if strings.TrimSpace(prompt) == "" {
		return nil, errors.New("提示词为空")
	}
	if n <= 0 {
		n = 1
	}
	if size == "" {
		size = "1024x1024"
	}

	payload, err := json.Marshal(imageGenRequest{
		Model:          backend.ModelCode,
		Prompt:         prompt,
		N:              n,
		Size:           size,
		ResponseFormat: "url",
	})
	if err != nil {
		return nil, err
	}

	endpoint := base + "/v1/images/generations"
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(backend.APIKey))

	timeout := backend.TimeoutSeconds
	if timeout <= 0 {
		timeout = 60
	}
	client := &http.Client{Timeout: time.Duration(timeout) * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("模型网关请求失败: %w", err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("模型网关返回 %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var parsed imageGenResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("解析模型响应失败: %w", err)
	}
	if parsed.Error != nil && strings.TrimSpace(parsed.Error.Message) != "" {
		return nil, errors.New(parsed.Error.Message)
	}

	urls := make([]string, 0, len(parsed.Data))
	for _, item := range parsed.Data {
		if strings.TrimSpace(item.URL) != "" {
			urls = append(urls, item.URL)
		}
	}
	if len(urls) == 0 {
		return nil, errors.New("模型未返回图像结果")
	}
	return urls, nil
}

// CompleteTaskWithModel 用真实模型结果填充任务；失败时返回 error（由调用方标记失败并退款）。
func CompleteTaskWithModel(task TaskRecord, backend ModelBackendConfig) (TaskRecord, error) {
	if task.Metadata == nil {
		task.Metadata = map[string]interface{}{}
	}
	n := task.GenerateNum
	if n <= 0 {
		n = 1
	}
	urls, err := CallImageModel(backend, task.Prompt, n, normalizeImageSize(task.Resolution))
	if err != nil {
		return task, err
	}

	assets := make([]map[string]interface{}, 0, len(urls))
	for i, url := range urls {
		assets = append(assets, map[string]interface{}{
			"url":        url,
			"type":       "image",
			"resolution": task.Resolution,
			"index":      i + 1,
		})
	}

	now := time.Now()
	task.Status = "succeeded"
	task.Metadata["execution_mode"] = "model"
	task.Metadata["output_asset_url"] = urls[0]
	task.Metadata["result_assets"] = assets
	task.Metadata["started_at"] = task.CreatedAt
	task.Metadata["finished_at"] = now
	return task, nil
}
