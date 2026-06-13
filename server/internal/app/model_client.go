package app

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// ssrfBlockedCIDRs：net.IP 标准方法未覆盖的保留/特殊网段。
// 关键：100.64.0.0/10(CGNAT) 含阿里云 ECS 元数据 100.100.100.200，必须拦截以防 STS 凭证被 SSRF 窃取。
var ssrfBlockedCIDRs = func() []*net.IPNet {
	out := make([]*net.IPNet, 0, 4)
	for _, c := range []string{
		"100.64.0.0/10",  // CGNAT(含阿里云元数据 100.100.100.200)
		"198.18.0.0/15",  // 网络基准测试
		"240.0.0.0/4",    // 保留(含 255.255.255.255)
		"192.0.0.0/24",   // IETF 协议分配
	} {
		if _, n, err := net.ParseCIDR(c); err == nil {
			out = append(out, n)
		}
	}
	return out
}()

// isBlockedSSRFIP 判断解析后的 IP 是否属于内网/回环/链路本地/云元数据等禁止访问的地址段。
func isBlockedSSRFIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if v4 := ip.To4(); v4 != nil { // 归一 IPv4-mapped IPv6(::ffff:a.b.c.d),防绕过
		ip = v4
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() || ip.IsMulticast() {
		return true
	}
	for _, n := range ssrfBlockedCIDRs {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

func ssrfLocalhostAllowedForTests() bool {
	return AppEnv() == "test" || strings.HasSuffix(os.Args[0], ".test") || (!IsReleaseEnv() && EnvBool("APP_ALLOW_LOCAL_MODEL_GATEWAY", false))
}

// ssrfSafeHTTPClient 返回带 SSRF 防护的 HTTP 客户端：在连接层(解析后真实 IP)校验目标地址，
// 拒绝内网/回环/169.254 云元数据等；并限制重定向跳数。Control 在每次拨号(含重定向)都复校，防 DNS rebinding。
func ssrfSafeHTTPClient(timeout time.Duration) *http.Client {
	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
		Control: func(_ string, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			ip := net.ParseIP(host)
			if ssrfLocalhostAllowedForTests() && ip != nil && ip.IsLoopback() {
				return nil
			}
			if isBlockedSSRFIP(ip) {
				return fmt.Errorf("禁止访问内网/保留地址: %s", host)
			}
			return nil
		},
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: &http.Transport{DialContext: dialer.DialContext, TLSHandshakeTimeout: 10 * time.Second},
		CheckRedirect: func(_ *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("重定向过多")
			}
			return nil
		},
	}
}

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

// isVideoTaskType 文生视频/图生视频。
func isVideoTaskType(taskType string) bool {
	return taskType == "video_generate"
}

// canUseRealModel 判断该任务能否走真实模型：文生图/文本/建站/视频直接可；图像编辑类需有输入图。
func canUseRealModel(task TaskRecord) bool {
	if isPromptImageTaskType(task.TaskType) || isTextTaskType(task.TaskType) || isWebTaskType(task.TaskType) || isVideoTaskType(task.TaskType) {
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
	client := ssrfSafeHTTPClient(time.Duration(timeout) * time.Second)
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

// ── 文本/代码模型（文字工作台、一句话建站共用 /v1/chat/completions）────────────

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func isTextTaskType(taskType string) bool {
	return taskType == "text_assist" || taskType == "text_generate"
}

func isWebTaskType(taskType string) bool {
	return taskType == "web_generate"
}

// CallTextModel 调 /v1/chat/completions，返回模型文本。
func CallTextModel(backend ModelBackendConfig, systemPrompt, userPrompt string) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(backend.BaseURL), "/")
	base = strings.TrimSuffix(base, "/v1")
	if base == "" {
		return "", errors.New("模型节点未配置 base_url")
	}
	if strings.TrimSpace(backend.APIKey) == "" {
		return "", errors.New("模型节点未配置 api_key")
	}
	if strings.TrimSpace(userPrompt) == "" {
		return "", errors.New("提示词为空")
	}
	msgs := make([]chatMessage, 0, 2)
	if strings.TrimSpace(systemPrompt) != "" {
		msgs = append(msgs, chatMessage{Role: "system", Content: systemPrompt})
	}
	msgs = append(msgs, chatMessage{Role: "user", Content: userPrompt})
	payload, err := json.Marshal(chatRequest{Model: backend.ModelCode, Messages: msgs})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, base+"/v1/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(backend.APIKey))
	timeout := backend.TimeoutSeconds
	if timeout <= 0 {
		timeout = 180
	}
	client := ssrfSafeHTTPClient(time.Duration(timeout) * time.Second)
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("模型网关请求失败: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 24<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("模型网关返回 %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var parsed chatResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("解析模型响应失败: %w", err)
	}
	if parsed.Error != nil && strings.TrimSpace(parsed.Error.Message) != "" {
		return "", errors.New(parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 || strings.TrimSpace(parsed.Choices[0].Message.Content) == "" {
		return "", errors.New("模型未返回文本")
	}
	return parsed.Choices[0].Message.Content, nil
}

// stripCodeFence 去掉 ```html ... ``` 围栏，取出纯代码。
func stripCodeFence(s string) string {
	t := strings.TrimSpace(s)
	if !strings.HasPrefix(t, "```") {
		return t
	}
	if i := strings.Index(t, "\n"); i >= 0 {
		t = t[i+1:]
	}
	t = strings.TrimSuffix(strings.TrimSpace(t), "```")
	return strings.TrimSpace(t)
}

// CompleteTaskWithText 用真实文本/代码模型填充任务（文字工作台直接出文本；建站把 HTML 落盘并给预览 URL）。
func CompleteTaskWithText(task TaskRecord, backend ModelBackendConfig, watermark WatermarkSettingsConfig, moderation ModerationSettingsConfig, sensitiveWords []string) (TaskRecord, error) {
	if task.Metadata == nil {
		task.Metadata = map[string]interface{}{}
	}
	now := time.Now()
	if isWebTaskType(task.TaskType) {
		// 整页 HTML 生成耗时较长，确保使用足够的超时（默认 240s，可用 WEB_GENERATE_TIMEOUT_SECONDS 调整）。
		webBackend := backend
		if minTimeout := EnvInt("WEB_GENERATE_TIMEOUT_SECONDS", 240); webBackend.TimeoutSeconds < minTimeout {
			webBackend.TimeoutSeconds = minTimeout
		}
		sys := "你是资深前端工程师。根据用户需求，输出一个完整、自包含、可直接在浏览器打开的单文件 HTML 网站（内联 CSS 与必要 JS，不要外链本地资源），中文界面、移动端自适应、视觉精致。只输出 HTML 代码本身，不要任何解释或 Markdown 围栏。"
		html, err := CallTextModel(webBackend, sys, task.Prompt)
		if err != nil {
			return task, err
		}
		html = stripCodeFence(html)
		// 输出内容审核（M5）
		if pass, label := moderateOutputText(html, moderation, sensitiveWords); !pass {
			if moderationBlocks(moderation) {
				return task, fmt.Errorf("生成网页未通过内容审核(%s)", label)
			}
			task.Metadata["moderation_flag"] = label
		}
		// AI 生成内容显式标识（合规）：在页面底部注入固定声明条。
		if watermark.Enabled {
			html = injectAIContentLabelHTML(html)
		}
		dir := strings.TrimSpace(os.Getenv("APP_GENERATED_DIR"))
		if dir == "" {
			dir = "../web/public/generated"
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return task, err
		}
		name := fmt.Sprintf("site-%d-%d.html", task.ID, now.UnixNano())
		if err := os.WriteFile(filepath.Join(dir, name), []byte(html), 0o644); err != nil {
			return task, err
		}
		url := "/generated/" + name
		task.Status = "succeeded"
		task.Metadata["execution_mode"] = "model"
		task.Metadata["output_asset_url"] = url
		task.Metadata["result_html"] = html
		task.Metadata["result_assets"] = []map[string]interface{}{{"url": url, "type": "web", "index": 1}}
		task.Metadata["finished_at"] = now
		return task, nil
	}
	// 文本生成
	textBackend := backend
	if minTimeout := EnvInt("TEXT_GENERATE_TIMEOUT_SECONDS", 120); textBackend.TimeoutSeconds < minTimeout {
		textBackend.TimeoutSeconds = minTimeout
	}
	sys := "你是专业的中文商业文案与创作助手。根据用户需求生成高质量、可直接使用的中文内容（文章、文案、脚本或代码片段）。直接输出结果，不要寒暄。"
	text, err := CallTextModel(textBackend, sys, task.Prompt)
	if err != nil {
		return task, err
	}
	// 输出内容审核（M5）
	if pass, label := moderateOutputText(text, moderation, sensitiveWords); !pass {
		if moderationBlocks(moderation) {
			return task, fmt.Errorf("生成内容未通过审核(%s)", label)
		}
		task.Metadata["moderation_flag"] = label
	}
	// AI 生成内容显式标识（合规）：文末追加声明。
	if watermark.Enabled {
		text = strings.TrimRight(text, "\n") + "\n\n———\n本内容由 AI 生成"
	}
	task.Status = "succeeded"
	task.Metadata["execution_mode"] = "model"
	task.Metadata["result_text"] = text
	task.Metadata["finished_at"] = now
	return task, nil
}

// injectAIContentLabelHTML 在生成页面注入「本内容由 AI 生成」显式标识条（合规）。
// 优先插到 </body> 之前；无 body 标签则追加到末尾。
func injectAIContentLabelHTML(html string) string {
	banner := `<div style="position:fixed;left:0;right:0;bottom:0;z-index:2147483647;` +
		`background:rgba(17,17,17,.82);color:#fff;font-size:12px;text-align:center;padding:6px 12px;` +
		`font-family:system-ui,-apple-system,'PingFang SC','Microsoft YaHei',sans-serif;">本内容由 AI 生成</div>`
	lower := strings.ToLower(html)
	if idx := strings.LastIndex(lower, "</body>"); idx >= 0 {
		return html[:idx] + banner + html[idx:]
	}
	return html + banner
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
		// SSRF 防护：用户可控 URL，连接层校验解析后 IP，拒绝内网/回环/云元数据，限制重定向。
		client := ssrfSafeHTTPClient(30 * time.Second)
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
	client := ssrfSafeHTTPClient(time.Duration(timeout) * time.Second)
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
func publicGeneratedDir() string {
	if dir := strings.TrimSpace(os.Getenv("APP_GENERATED_DIR")); dir != "" {
		return dir
	}
	return "../web/public/generated"
}

// privateGeneratedDir 干净原图私有目录（不静态托管；仅鉴权下载端点读取，供会员下干净版）。
func privateGeneratedDir() string {
	if dir := strings.TrimSpace(os.Getenv("APP_PRIVATE_GENERATED_DIR")); dir != "" {
		return dir
	}
	return "data/generated-clean"
}

// resolveImageURL 把单个结果落盘并加水印，返回 (公开水印图 URL, 干净原图文件名, error)：
//   - 取图片字节：b64 / data: 内联 / 远程 url（强制下载，既为加水印，也避免上游模型图片地址泄露给前端）；
//   - 干净原图写【私有目录】（仅鉴权下载端点可读，供会员下干净版）；
//   - 水印版写【公开目录 /generated】，作为预览/展示 URL（所有人可见 AI 标识水印）。
//
// 水印关闭或处理失败时退回「仅把干净版落盘到公开目录」（保持原有可用行为），此时干净文件名返回空。
func resolveImageURL(item ImageResult, taskID int64, index int, watermark WatermarkSettingsConfig) (string, string, error) {
	u := strings.TrimSpace(item.URL)
	b64 := strings.TrimSpace(item.B64JSON)
	if strings.HasPrefix(strings.ToLower(u), "data:") {
		if idx := strings.Index(u, ","); idx >= 0 {
			b64 = u[idx+1:]
			u = ""
		}
	}

	var data []byte
	switch {
	case b64 != "":
		decoded, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			return "", "", fmt.Errorf("base64 解码失败: %w", err)
		}
		data = decoded
	case u != "":
		if !watermark.Enabled {
			return u, "", nil // 水印关闭：远程图保持直链 passthrough（旧行为）
		}
		downloaded, _, err := loadImageBytes(u)
		if err != nil {
			downloaded, _, err = loadImageBytes(u) // 重试一次，降低瞬时网络抖动导致的失败
		}
		if err != nil {
			// 水印开启时不得把上游模型图片直链泄露给前端：下载失败则判该结果失败（上游会触发退款），
			// 绝不退回远程 URL passthrough。
			return "", "", fmt.Errorf("结果图下载失败（已开启水印，禁止暴露上游直链）: %w", err)
		}
		data = downloaded
	default:
		return "", "", errors.New("结果既无 url 也无 b64")
	}

	pubDir := publicGeneratedDir()
	if err := os.MkdirAll(pubDir, 0o755); err != nil {
		return "", "", err
	}
	name := fmt.Sprintf("model-%d-%d-%d.png", taskID, index, time.Now().UnixNano())
	publicURL := "/generated/" + name

	watermarked, wmErr := applyImageWatermark(data, watermark, false)
	if !watermark.Enabled || wmErr != nil {
		// 水印关闭/失败：仅落盘干净版到公开目录（无私有副本）。
		if err := os.WriteFile(filepath.Join(pubDir, name), data, 0o644); err != nil {
			return "", "", err
		}
		return publicURL, "", nil
	}

	// 干净原图 → 私有目录（失败不致命，cleanName 留空 → 下载端点回退公开水印版）。
	cleanName := ""
	if privDir := privateGeneratedDir(); os.MkdirAll(privDir, 0o755) == nil {
		if os.WriteFile(filepath.Join(privDir, name), data, 0o644) == nil {
			cleanName = name
		}
	}
	// 水印版 → 公开目录
	if err := os.WriteFile(filepath.Join(pubDir, name), watermarked, 0o644); err != nil {
		return "", "", err
	}
	return publicURL, cleanName, nil
}

// CompleteTaskWithModel 用真实模型结果填充任务；失败时返回 error（由调用方标记失败并退款）。
func CompleteTaskWithModel(task TaskRecord, backend ModelBackendConfig, watermark WatermarkSettingsConfig, moderation ModerationSettingsConfig, sensitiveWords []string) (TaskRecord, error) {
	if task.Metadata == nil {
		task.Metadata = map[string]interface{}{}
	}
	if isTextTaskType(task.TaskType) || isWebTaskType(task.TaskType) {
		return CompleteTaskWithText(task, backend, watermark, moderation, sensitiveWords)
	}
	if isVideoTaskType(task.TaskType) {
		return CompleteTaskWithVideo(task, backend)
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
	cleanNames := make([]string, 0, len(results))
	for i, item := range results {
		url, cleanName, resolveErr := resolveImageURL(item, task.ID, i+1, watermark)
		if resolveErr != nil {
			return task, resolveErr
		}
		assets = append(assets, map[string]interface{}{
			"url":        url,
			"type":       "image",
			"resolution": task.Resolution,
			"index":      i + 1,
		})
		cleanNames = append(cleanNames, cleanName)
	}
	if len(assets) == 0 {
		return task, errors.New("模型未返回可用图像")
	}

	// 输出内容审核（M5）：图片审核（仅配置真实供应商时生效）；block 策略下不通过判失败。
	if moderation.Enabled {
		for _, a := range assets {
			if u, _ := a["url"].(string); u != "" {
				if pass, label := moderateOutputImage(u, moderation); !pass {
					if moderationBlocks(moderation) {
						// 防御性清理：审核命中 block 判为失败前，移除本次已落盘的公开水印图与私有干净图，
						// 避免违规图残留在公开目录（os.Remove 对不存在文件返回 not-exist，忽略即可）。
						pubDir := publicGeneratedDir()
						privDir := privateGeneratedDir()
						for _, asset := range assets {
							// 公开 URL 形如 /generated/<name>（见 resolveImageURL），剥前缀还原文件名后删除。
							if au, _ := asset["url"].(string); strings.HasPrefix(au, "/generated/") {
								_ = os.Remove(filepath.Join(pubDir, strings.TrimPrefix(au, "/generated/")))
							}
						}
						for _, cn := range cleanNames {
							if cn != "" {
								_ = os.Remove(filepath.Join(privDir, cn))
							}
						}
						return task, fmt.Errorf("生成图片未通过内容审核(%s)", label)
					}
					task.Metadata["moderation_flag"] = label
				}
			}
		}
	}

	now := time.Now()
	task.Status = "succeeded"
	task.Metadata["execution_mode"] = "model"
	task.Metadata["output_asset_url"] = assets[0]["url"]
	task.Metadata["result_assets"] = assets
	// 干净原图文件名（index 对齐 result_assets），仅供鉴权下载端点使用；非白名单字段，对用户响应会被脱敏剔除。
	task.Metadata["clean_assets"] = cleanNames
	task.Metadata["started_at"] = task.CreatedAt
	task.Metadata["finished_at"] = now
	return task, nil
}

// ── 视频模型（文生视频 / 图生视频，OpenAI 兼容 /v1/videos 异步任务）────────────────
//
// 视频生成普遍是异步任务：提交后返回 id，需轮询直到完成。这里按 OpenAI 兼容的视频接口实现，
// 并对返回里直出 url 的网关做兼容；未配置视频网关时上游会回退沙箱，不会调用本函数。
// 假定的网关契约（可在后台/环境里替换为你的真实视频网关）：
//   1) POST {base}/v1/videos        （multipart：model/prompt/seconds/size，可选 input_reference 输入图）→ {id,status}
//   2) GET  {base}/v1/videos/{id}    轮询状态，直到 status=completed/failed（或响应里已带 url）
//   3) GET  {base}/v1/videos/{id}/content   下载 mp4（当状态响应未直接给 url 时）

type videoJobResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
	URL   string `json:"url"`
	Video *struct {
		URL string `json:"url"`
	} `json:"video"`
	Data []struct {
		URL string `json:"url"`
	} `json:"data"`
	Output interface{} `json:"output"`
}

// videoStatusDone 返回（是否终态，是否成功）。
func videoStatusDone(status string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "completed", "succeeded", "success", "done", "finished":
		return true, true
	case "failed", "error", "canceled", "cancelled", "rejected":
		return true, false
	}
	return false, false
}

// extractVideoURL 从多种常见返回结构里取出视频 URL。
func extractVideoURL(r videoJobResponse) string {
	if u := strings.TrimSpace(r.URL); u != "" {
		return u
	}
	if r.Video != nil && strings.TrimSpace(r.Video.URL) != "" {
		return strings.TrimSpace(r.Video.URL)
	}
	for _, d := range r.Data {
		if strings.TrimSpace(d.URL) != "" {
			return strings.TrimSpace(d.URL)
		}
	}
	switch out := r.Output.(type) {
	case string:
		if strings.TrimSpace(out) != "" {
			return strings.TrimSpace(out)
		}
	case []interface{}:
		for _, item := range out {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func normalizeVideoSize(resolution string) string {
	r := strings.TrimSpace(strings.ToLower(resolution))
	switch r {
	case "", "1k", "720p", "1280x720":
		return "1280x720"
	case "2k", "1080p", "1920x1080", "2048x2048":
		return "1920x1080"
	}
	if strings.Contains(r, "x") {
		return r
	}
	return "1280x720"
}

func videoSeconds(task TaskRecord) int {
	if v := metadataInt64(task.Metadata, "duration_seconds"); v > 0 {
		return int(v)
	}
	return EnvInt("VIDEO_DEFAULT_SECONDS", 4)
}

// saveVideoBytes 把下载到的视频字节落盘到 APP_GENERATED_DIR，返回 /generated 公开路径。
func saveVideoBytes(data []byte, taskID int64) (string, error) {
	if len(data) == 0 {
		return "", errors.New("视频内容为空")
	}
	dir := strings.TrimSpace(os.Getenv("APP_GENERATED_DIR"))
	if dir == "" {
		dir = "../web/public/generated"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := fmt.Sprintf("video-%d-%d.mp4", taskID, time.Now().UnixNano())
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
		return "", err
	}
	return "/generated/" + name, nil
}

// finalizeVideoURL 把完成态结果落成可访问地址：远程 http(s) 直接用；data: 解码落盘；否则下载 /content。
func finalizeVideoURL(backend ModelBackendConfig, base, rawURL, jobID string, taskID int64) (string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if strings.HasPrefix(rawURL, "http://") || strings.HasPrefix(rawURL, "https://") {
		return rawURL, nil
	}
	if strings.HasPrefix(strings.ToLower(rawURL), "data:") {
		i := strings.Index(rawURL, ",")
		if i < 0 {
			return "", errors.New("data: 视频 URI 格式不合法")
		}
		data, err := base64.StdEncoding.DecodeString(rawURL[i+1:])
		if err != nil {
			return "", fmt.Errorf("data: 视频 URI 解码失败: %w", err)
		}
		return saveVideoBytes(data, taskID)
	}
	if jobID == "" {
		return "", errors.New("视频生成完成但未返回可用地址")
	}
	req, err := http.NewRequest(http.MethodGet, base+"/v1/videos/"+jobID+"/content", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(backend.APIKey))
	client := ssrfSafeHTTPClient(180 * time.Second)
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载视频失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("下载视频返回 %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 256<<20))
	if err != nil {
		return "", err
	}
	return saveVideoBytes(data, taskID)
}

// CallVideoModel 提交视频任务并轮询直到完成，返回最终视频地址。
func CallVideoModel(backend ModelBackendConfig, task TaskRecord) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(backend.BaseURL), "/")
	base = strings.TrimSuffix(base, "/v1")
	if base == "" {
		return "", errors.New("视频模型节点未配置 base_url")
	}
	if strings.TrimSpace(backend.APIKey) == "" {
		return "", errors.New("视频模型节点未配置 api_key")
	}
	if strings.TrimSpace(task.Prompt) == "" {
		return "", errors.New("提示词为空")
	}

	// 1) 提交任务（multipart，便于图生视频附带参考图）。
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("model", backend.ModelCode)
	_ = w.WriteField("prompt", task.Prompt)
	_ = w.WriteField("seconds", strconv.Itoa(videoSeconds(task)))
	_ = w.WriteField("size", normalizeVideoSize(task.Resolution))
	if inputURL, _ := task.Metadata["input_asset_url"].(string); strings.TrimSpace(inputURL) != "" {
		if data, fname, err := loadImageBytes(inputURL); err == nil && len(data) > 0 {
			if fw, ferr := w.CreateFormFile("input_reference", fname); ferr == nil {
				_, _ = fw.Write(data)
			}
		}
	}
	if err := w.Close(); err != nil {
		return "", err
	}

	timeout := backend.TimeoutSeconds
	if timeout <= 0 {
		timeout = EnvInt("VIDEO_GENERATE_TIMEOUT_SECONDS", 600)
	}
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	client := ssrfSafeHTTPClient(90 * time.Second)

	submit, err := http.NewRequest(http.MethodPost, base+"/v1/videos", &buf)
	if err != nil {
		return "", err
	}
	submit.Header.Set("Content-Type", w.FormDataContentType())
	submit.Header.Set("Authorization", "Bearer "+strings.TrimSpace(backend.APIKey))
	resp, err := client.Do(submit)
	if err != nil {
		return "", fmt.Errorf("视频网关请求失败: %w", err)
	}
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	_ = resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("视频网关返回 %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var job videoJobResponse
	if err := json.Unmarshal(raw, &job); err != nil {
		return "", fmt.Errorf("解析视频响应失败: %w", err)
	}
	if job.Error != nil && strings.TrimSpace(job.Error.Message) != "" {
		return "", errors.New(job.Error.Message)
	}
	// 有的网关同步直出 URL。
	if url := extractVideoURL(job); url != "" {
		return finalizeVideoURL(backend, base, url, job.ID, task.ID)
	}
	if strings.TrimSpace(job.ID) == "" {
		return "", errors.New("视频网关未返回任务 id 或视频地址")
	}

	// 2) 轮询直到完成/失败/超时。
	interval := time.Duration(EnvInt("VIDEO_POLL_INTERVAL_SECONDS", 5)) * time.Second
	if interval <= 0 {
		interval = 5 * time.Second
	}
	// 连续失败（网络错误 / 非 2xx / 非 JSON）达到上限即提前失败，避免网关持续返回 404/401/HTML 时空转到超时、
	// 也避免把「协议不兼容 / 鉴权失效 / 任务不存在」误报成「超时」，错误信息透出最后一次失败原因。
	maxFailures := EnvInt("VIDEO_POLL_MAX_FAILURES", 12)
	if maxFailures <= 0 {
		maxFailures = 12
	}
	failures := 0
	var lastErr error
	failOrContinue := func(err error) (string, error, bool) {
		lastErr = err
		failures++
		if failures >= maxFailures {
			return "", fmt.Errorf("视频网关连续 %d 次轮询失败: %v", failures, err), true
		}
		return "", nil, false
	}
	for {
		if time.Now().After(deadline) {
			if lastErr != nil {
				return "", fmt.Errorf("视频生成超时（最后错误: %v）", lastErr)
			}
			return "", errors.New("视频生成超时")
		}
		time.Sleep(interval)
		statusReq, reqErr := http.NewRequest(http.MethodGet, base+"/v1/videos/"+job.ID, nil)
		if reqErr != nil {
			return "", reqErr
		}
		statusReq.Header.Set("Authorization", "Bearer "+strings.TrimSpace(backend.APIKey))
		sresp, serr := client.Do(statusReq)
		if serr != nil {
			if _, e, stop := failOrContinue(serr); stop {
				return "", e
			}
			continue
		}
		sraw, _ := io.ReadAll(io.LimitReader(sresp.Body, 8<<20))
		_ = sresp.Body.Close()
		if sresp.StatusCode < 200 || sresp.StatusCode >= 300 {
			if _, e, stop := failOrContinue(fmt.Errorf("轮询返回 %d: %s", sresp.StatusCode, strings.TrimSpace(string(sraw)))); stop {
				return "", e
			}
			continue
		}
		var st videoJobResponse
		if json.Unmarshal(sraw, &st) != nil {
			if _, e, stop := failOrContinue(fmt.Errorf("轮询响应非预期 JSON: %s", strings.TrimSpace(string(sraw)))); stop {
				return "", e
			}
			continue
		}
		failures = 0 // 收到一次有效响应即重置连续失败计数
		done, ok := videoStatusDone(st.Status)
		if !done {
			continue
		}
		if !ok {
			msg := "视频生成失败"
			if st.Error != nil && strings.TrimSpace(st.Error.Message) != "" {
				msg = st.Error.Message
			}
			return "", errors.New(msg)
		}
		return finalizeVideoURL(backend, base, extractVideoURL(st), job.ID, task.ID)
	}
}

// CompleteTaskWithVideo 用真实视频模型填充任务（结果为 mp4 资产）。
func CompleteTaskWithVideo(task TaskRecord, backend ModelBackendConfig) (TaskRecord, error) {
	if task.Metadata == nil {
		task.Metadata = map[string]interface{}{}
	}
	videoBackend := backend
	if minTimeout := EnvInt("VIDEO_GENERATE_TIMEOUT_SECONDS", 600); videoBackend.TimeoutSeconds < minTimeout {
		videoBackend.TimeoutSeconds = minTimeout
	}
	// 关键不变量：视频必须在巡检判定卡死(并退款)之前结束，否则会出现「成功出图 + 被退款」的免费出图。
	// 无论环境怎么配，都把视频超时夹到巡检阈值之下（留 120s 余量）。
	if janitorSecs := int(StuckTaskTimeout() / time.Second); janitorSecs > 0 {
		if maxSafe := janitorSecs - 120; maxSafe > 0 && videoBackend.TimeoutSeconds > maxSafe {
			videoBackend.TimeoutSeconds = maxSafe
		}
	}
	url, err := CallVideoModel(videoBackend, task)
	if err != nil {
		return task, err
	}
	now := time.Now()
	task.Status = "succeeded"
	task.Metadata["execution_mode"] = "model"
	task.Metadata["output_asset_url"] = url
	task.Metadata["result_assets"] = []map[string]interface{}{{"url": url, "type": "video", "index": 1}}
	task.Metadata["started_at"] = task.CreatedAt
	task.Metadata["finished_at"] = now
	return task, nil
}
