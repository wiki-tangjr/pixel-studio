package app

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// 真实模型执行：调用 OpenAI 兼容网关（如 sub2api/shiyutv）的 /v1/images/generations。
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

// ImageResult 是网关返回的单张图：可能是远程 url，也可能是 base64。
type ImageResult struct {
	URL     string
	B64JSON string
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

// isEditImageTaskType 这些需要输入图，走 /v1/images/edits（图生图/修复/局部重绘/背景替换）。
// 注意：放大(image_upscale) 与 视频(video_generate) 该网关无对应接口，保持沙箱。
func isEditImageTaskType(taskType string) bool {
	switch taskType {
	case "image_to_image", "image_edit", "inpaint", "background_replace":
		return true
	}
	return false
}

// canUseRealModel 判断该任务能否走真实模型：文生图直接可；编辑类需有输入图。
func canUseRealModel(task TaskRecord) bool {
	if isPromptImageTaskType(task.TaskType) {
		return true
	}
	if isEditImageTaskType(task.TaskType) {
		input, _ := task.Metadata["input_asset_url"].(string)
		return strings.TrimSpace(input) != ""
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

// CallImageModel 向模型网关发起文生图请求，返回结果列表（url 或 b64）。
func CallImageModel(backend ModelBackendConfig, prompt string, n int, size string) ([]ImageResult, error) {
	base := strings.TrimRight(strings.TrimSpace(backend.BaseURL), "/")
	// 节点 base_url 可能已带 /v1（OpenAI 习惯），统一去掉再补，避免 /v1/v1。
	base = strings.TrimSuffix(base, "/v1")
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
		timeout = 240 // 图像模型（如 gpt-image-2）出图较慢，给足时间；生产建议改异步 worker
	}
	client := &http.Client{Timeout: time.Duration(timeout) * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("模型网关请求失败: %w", err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 24<<20))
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

	results := make([]ImageResult, 0, len(parsed.Data))
	for _, item := range parsed.Data {
		if strings.TrimSpace(item.URL) != "" || strings.TrimSpace(item.B64JSON) != "" {
			results = append(results, ImageResult{URL: item.URL, B64JSON: item.B64JSON})
		}
	}
	if len(results) == 0 {
		return nil, errors.New("模型未返回图像结果")
	}
	return results, nil
}

// loadImageBytes 读取输入图字节：支持 data: URI、远程 http(s)、本地 /uploads 或 /generated 路径。
func loadImageBytes(assetURL string) ([]byte, string, error) {
	u := strings.TrimSpace(assetURL)
	if u == "" {
		return nil, "", errors.New("缺少输入图")
	}
	if strings.HasPrefix(strings.ToLower(u), "data:") {
		if i := strings.Index(u, ","); i >= 0 {
			data, err := base64.StdEncoding.DecodeString(u[i+1:])
			if err != nil {
				return nil, "", err
			}
			return data, "input.png", nil
		}
		return nil, "", errors.New("无效的 data URI")
	}
	if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
		client := &http.Client{Timeout: 30 * time.Second}
		resp, err := client.Get(u)
		if err != nil {
			return nil, "", err
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, "", fmt.Errorf("下载输入图失败 %d", resp.StatusCode)
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, 24<<20))
		if err != nil {
			return nil, "", err
		}
		return data, filepath.Base(u), nil
	}
	// 本地公开路径
	dir := strings.TrimSpace(os.Getenv("APP_UPLOAD_DIR"))
	if dir == "" {
		dir = "../web/public/uploads"
	}
	if strings.HasPrefix(u, "/generated/") {
		dir = strings.TrimSpace(os.Getenv("APP_GENERATED_DIR"))
		if dir == "" {
			dir = "../web/public/generated"
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, filepath.Base(u)))
	if err != nil {
		return nil, "", fmt.Errorf("读取输入图失败: %w", err)
	}
	return data, filepath.Base(u), nil
}

// CallImageEdit 向 /v1/images/edits 发起图像编辑（图生图/修复等），multipart 上传输入图 + 提示词。
func CallImageEdit(backend ModelBackendConfig, prompt string, imageData []byte, filename string, n int, size string) ([]ImageResult, error) {
	base := strings.TrimRight(strings.TrimSpace(backend.BaseURL), "/")
	base = strings.TrimSuffix(base, "/v1")
	if base == "" {
		return nil, errors.New("模型节点未配置 base_url")
	}
	if strings.TrimSpace(backend.APIKey) == "" {
		return nil, errors.New("模型节点未配置 api_key")
	}
	if len(imageData) == 0 {
		return nil, errors.New("输入图为空")
	}
	if n <= 0 {
		n = 1
	}
	if size == "" {
		size = "1024x1024"
	}
	if filename == "" {
		filename = "input.png"
	}

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("model", backend.ModelCode)
	_ = w.WriteField("prompt", prompt)
	_ = w.WriteField("n", strconv.Itoa(n))
	_ = w.WriteField("size", size)
	fw, err := w.CreateFormFile("image", filename)
	if err != nil {
		return nil, err
	}
	if _, err := fw.Write(imageData); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}

	endpoint := base + "/v1/images/edits"
	req, err := http.NewRequest(http.MethodPost, endpoint, &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(backend.APIKey))

	timeout := backend.TimeoutSeconds
	if timeout <= 0 {
		timeout = 300
	}
	client := &http.Client{Timeout: time.Duration(timeout) * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("模型网关请求失败: %w", err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 24<<20))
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
	results := make([]ImageResult, 0, len(parsed.Data))
	for _, item := range parsed.Data {
		if strings.TrimSpace(item.URL) != "" || strings.TrimSpace(item.B64JSON) != "" {
			results = append(results, ImageResult{URL: item.URL, B64JSON: item.B64JSON})
		}
	}
	if len(results) == 0 {
		return nil, errors.New("模型未返回图像结果")
	}
	return results, nil
}

// resolveImageURL 把单个结果落成可访问 URL：远程 url 直接用；b64 落盘到 APP_GENERATED_DIR 并返回 /generated 路径。
func resolveImageURL(item ImageResult, taskID int64, index int) (string, error) {
	u := strings.TrimSpace(item.URL)
	b64 := strings.TrimSpace(item.B64JSON)
	// 有的网关把图当 data:image/...;base64,xxx 内联塞进 url 字段；
	// 这种也要落盘，避免把 ~MB 的内联数据写进状态库。
	if strings.HasPrefix(strings.ToLower(u), "data:") {
		if idx := strings.Index(u, ","); idx >= 0 {
			b64 = u[idx+1:]
			u = ""
		}
	}
	if u != "" {
		return u, nil // 真实远程 http(s) URL，直接用
	}
	if b64 == "" {
		return "", errors.New("结果既无 url 也无 b64")
	}
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "", fmt.Errorf("base64 解码失败: %w", err)
	}
	dir := strings.TrimSpace(os.Getenv("APP_GENERATED_DIR"))
	if dir == "" {
		dir = "../web/public/generated"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := fmt.Sprintf("model-%d-%d-%d.png", taskID, index, time.Now().UnixNano())
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
		return "", err
	}
	return "/generated/" + name, nil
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
	size := normalizeImageSize(task.Resolution)
	var results []ImageResult
	var err error
	if isEditImageTaskType(task.TaskType) {
		inputURL, _ := task.Metadata["input_asset_url"].(string)
		imgData, fname, loadErr := loadImageBytes(inputURL)
		if loadErr != nil {
			return task, loadErr
		}
		results, err = CallImageEdit(backend, task.Prompt, imgData, fname, n, size)
	} else {
		results, err = CallImageModel(backend, task.Prompt, n, size)
	}
	if err != nil {
		return task, err
	}

	assets := make([]map[string]interface{}, 0, len(results))
	for i, item := range results {
		url, resolveErr := resolveImageURL(item, task.ID, i+1)
		if resolveErr != nil {
			return task, resolveErr
		}
		assets = append(assets, map[string]interface{}{
			"url":        url,
			"type":       "image",
			"resolution": task.Resolution,
			"index":      i + 1,
		})
	}
	if len(assets) == 0 {
		return task, errors.New("模型未返回可用图像")
	}

	now := time.Now()
	task.Status = "succeeded"
	task.Metadata["execution_mode"] = "model"
	task.Metadata["output_asset_url"] = assets[0]["url"]
	task.Metadata["result_assets"] = assets
	task.Metadata["started_at"] = task.CreatedAt
	task.Metadata["finished_at"] = now
	return task, nil
}
