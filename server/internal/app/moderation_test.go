package app

import "testing"

func TestModerateOutputTextFallbackSensitiveWords(t *testing.T) {
	cfg := ModerationSettingsConfig{Enabled: true, Provider: "", Action: "block"}
	words := []string{"违禁词", "敏感内容"}

	if pass, _ := moderateOutputText("正常的商业文案", cfg, words); !pass {
		t.Fatal("clean text must pass")
	}
	if pass, label := moderateOutputText("这里有违禁词出现", cfg, words); pass || label != "敏感词" {
		t.Fatalf("sensitive text must be flagged, pass=%v label=%q", pass, label)
	}
	// 关闭审核：一律通过
	if pass, _ := moderateOutputText("这里有违禁词", ModerationSettingsConfig{Enabled: false}, words); !pass {
		t.Fatal("disabled moderation must pass everything")
	}
}

func TestResolveModerationProviderRequiresKeys(t *testing.T) {
	// 未配 provider → nil（走兜底）
	if resolveModerationProvider(ModerationSettingsConfig{Enabled: true}) != nil {
		t.Fatal("no provider must return nil")
	}
	// 配了 provider 但缺密钥 → nil
	if resolveModerationProvider(ModerationSettingsConfig{Enabled: true, Provider: "aliyun"}) != nil {
		t.Fatal("missing keys must return nil")
	}
	// 完整配置 → 返回阿里云适配器
	p := resolveModerationProvider(ModerationSettingsConfig{Enabled: true, Provider: "aliyun", AccessKey: "ak", SecretKey: "sk"})
	if p == nil || p.Name() != "aliyun" {
		t.Fatalf("configured aliyun provider expected, got %v", p)
	}
}

func TestModerationBlocks(t *testing.T) {
	if !moderationBlocks(ModerationSettingsConfig{Action: "block"}) {
		t.Fatal("block action must block")
	}
	if moderationBlocks(ModerationSettingsConfig{Action: "flag"}) {
		t.Fatal("flag action must not block")
	}
}
