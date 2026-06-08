package app

import "strings"

// 输出内容审核（M5）：供应商无关接口 + 阿里云首个适配器（占位，待后台填密钥真正生效）+ 敏感词兜底。
// 接在生成产出后、展示/交付前；命中按 Action 处理（block=判失败 / flag=仅标记）。

// ModerationResult 审核结论。
type ModerationResult struct {
	Pass   bool   // 是否通过
	Label  string // 命中分类（如 政治/色情/暴恐/敏感词）
	Reason string // 说明
}

// ModerationProvider 内容安全供应商适配器接口。
type ModerationProvider interface {
	CheckText(text string) (ModerationResult, error)
	CheckImageURL(url string) (ModerationResult, error)
	Name() string
}

// resolveModerationProvider 按配置返回供应商适配器；未配置或缺密钥则返回 nil（调用方回退敏感词兜底）。
func resolveModerationProvider(cfg ModerationSettingsConfig) ModerationProvider {
	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	if provider == "" || strings.TrimSpace(cfg.AccessKey) == "" || strings.TrimSpace(cfg.SecretKey) == "" {
		return nil
	}
	switch provider {
	case "aliyun":
		return &aliyunModerationProvider{cfg: cfg}
	// 腾讯天御 / 网易易盾后续在此追加适配器。
	default:
		return nil
	}
}

// aliyunModerationProvider 阿里云内容安全适配器（占位）。
// 真实接入需对接阿里云内容安全 API（图/文/视频，签名请求）；运维在后台填 endpoint+access/secret 后，
// 在 callAliyunGreen 内实现真实 HTTP 签名调用即可，无需改动上层接入点。当前未实现真实调用时放行（fail-open 仅限占位阶段）。
type aliyunModerationProvider struct {
	cfg ModerationSettingsConfig
}

func (p *aliyunModerationProvider) Name() string { return "aliyun" }

func (p *aliyunModerationProvider) CheckText(text string) (ModerationResult, error) {
	// TODO(接入): 调用阿里云内容安全文本检测 API（p.cfg.Endpoint/AccessKey/SecretKey）。
	return ModerationResult{Pass: true}, nil
}

func (p *aliyunModerationProvider) CheckImageURL(url string) (ModerationResult, error) {
	// TODO(接入): 调用阿里云内容安全图片检测 API。
	return ModerationResult{Pass: true}, nil
}

// moderateOutputText 审核文本/HTML 产出：优先供应商，未配置则敏感词兜底。返回是否通过 + 命中标签。
func moderateOutputText(text string, cfg ModerationSettingsConfig, sensitiveWords []string) (bool, string) {
	if !cfg.Enabled || strings.TrimSpace(text) == "" {
		return true, ""
	}
	if provider := resolveModerationProvider(cfg); provider != nil {
		if res, err := provider.CheckText(text); err == nil {
			if !res.Pass {
				return false, res.Label
			}
			return true, ""
		}
		// 供应商报错：不盲目放行（防 fail-open 绕过 block），回退敏感词兜底。
	}
	// 兜底：敏感词
	if containsSensitiveWord(text, sensitiveWords) {
		return false, "敏感词"
	}
	return true, ""
}

// moderateOutputImage 审核图片产出（仅当配置了真实供应商时生效；兜底无法审图，放行）。
func moderateOutputImage(url string, cfg ModerationSettingsConfig) (bool, string) {
	if !cfg.Enabled || strings.TrimSpace(url) == "" {
		return true, ""
	}
	if provider := resolveModerationProvider(cfg); provider != nil {
		if res, err := provider.CheckImageURL(url); err == nil && !res.Pass {
			return false, res.Label
		}
	}
	return true, ""
}

// moderationBlocks 返回当审核不通过且策略为 block 时是否应判任务失败。
func moderationBlocks(cfg ModerationSettingsConfig) bool {
	return strings.EqualFold(strings.TrimSpace(cfg.Action), "block")
}
