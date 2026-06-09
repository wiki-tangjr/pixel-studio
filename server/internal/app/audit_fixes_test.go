package app

import "testing"

// TestPublicSiteConfigViewStripsModelAndProviderSecrets 锁定 P0#3/#4：
// 公开（未鉴权）站点配置视图必须抹掉后端模型代号/网关地址/后端名类型、Sub2API 各 BaseURL，
// 以及审核/实名供应商密钥，杜绝白标击穿与密钥外泄。
func TestPublicSiteConfigViewStripsModelAndProviderSecrets(t *testing.T) {
	cfg := PublicSiteConfig{
		ModelRouting: ModelRoutingConfig{
			Backends: []ModelBackendConfig{{
				ID: "b1", Name: "GPT-Image", BaseURL: "https://gw.example/v1",
				ModelCode: "gpt-image-1", BackendType: "openai", APIKey: "sk-secret",
			}},
		},
	}
	cfg.OperationsSettings.Sub2API.TextBaseURL = "https://t.example"
	cfg.OperationsSettings.Sub2API.ImageBaseURL = "https://i.example"
	cfg.OperationsSettings.Sub2API.VideoBaseURL = "https://v.example"
	cfg.OperationsSettings.Generation.DefaultModel = "gpt-image-1"
	cfg.OperationsSettings.Generation.DefaultProvider = "image-primary-node"
	cfg.OperationsSettings.Moderation.AccessKey = "mod-ak"
	cfg.OperationsSettings.Moderation.SecretKey = "mod-sk"
	cfg.OperationsSettings.RealName.AccessKey = "rn-ak"
	cfg.OperationsSettings.RealName.SecretKey = "rn-sk"

	out := publicSiteConfigView(cfg)

	b := out.ModelRouting.Backends[0]
	if b.ModelCode != "" || b.BaseURL != "" || b.Name != "" || b.BackendType != "" || b.APIKey != "" {
		t.Fatalf("公开视图泄露了模型后端标识: %+v", b)
	}
	s := out.OperationsSettings
	if s.Sub2API.TextBaseURL != "" || s.Sub2API.ImageBaseURL != "" || s.Sub2API.VideoBaseURL != "" {
		t.Fatalf("公开视图泄露了 Sub2API 网关地址: %+v", s.Sub2API)
	}
	if s.Generation.DefaultModel != "" || s.Generation.DefaultProvider != "" {
		t.Fatalf("公开视图泄露了默认模型代号/节点: %+v", s.Generation)
	}
	if s.Moderation.AccessKey != "" || s.Moderation.SecretKey != "" {
		t.Fatalf("公开视图泄露了审核供应商密钥: %+v", s.Moderation)
	}
	if s.RealName.AccessKey != "" || s.RealName.SecretKey != "" {
		t.Fatalf("公开视图泄露了实名供应商密钥: %+v", s.RealName)
	}
}

// TestModerationRealNameSecretsRoundTripEncrypted 锁定 P0#4：审核/实名密钥应可加密落库、解密还原、管理员视图脱敏。
func TestModerationRealNameSecretsRoundTripEncrypted(t *testing.T) {
	var s OperationsSettingsConfig
	s.Moderation.SecretKey = "plaintext-mod-secret"
	s.RealName.SecretKey = "plaintext-rn-secret"

	enc := encryptOperationsSettingsSecrets(s)
	if enc.Moderation.SecretKey == "plaintext-mod-secret" || enc.RealName.SecretKey == "plaintext-rn-secret" {
		t.Fatal("审核/实名密钥未被加密（明文落库）")
	}
	dec := decryptOperationsSettingsSecrets(enc)
	if dec.Moderation.SecretKey != "plaintext-mod-secret" || dec.RealName.SecretKey != "plaintext-rn-secret" {
		t.Fatalf("审核/实名密钥解密未还原: mod=%q rn=%q", dec.Moderation.SecretKey, dec.RealName.SecretKey)
	}
	masked := adminOperationsSettingsView(enc)
	if masked.Moderation.SecretKey == "plaintext-mod-secret" || masked.Moderation.SecretKey == "" {
		t.Fatalf("管理员视图未脱敏审核密钥: %q", masked.Moderation.SecretKey)
	}
}

// TestAuthSigningSecretFailClosedInRelease 锁定 P0#1：release 环境且 JWT_SECRET 缺失时，
// 绝不能回退到开源仓库里的公开硬编码常量（否则可伪造 admin token）。
func TestAuthSigningSecretFailClosedInRelease(t *testing.T) {
	t.Setenv("APP_ENV", "staging") // release 但非 production
	t.Setenv("JWT_SECRET", "")
	if !IsReleaseEnv() {
		t.Skip("APP_ENV=staging 未被识别为 release，跳过")
	}
	got := authSigningSecret()
	if got == "pixel-workshop-dev-signing-secret" {
		t.Fatal("release 环境回退到了公开硬编码签名密钥（可被伪造 admin）")
	}
	if got == "" {
		t.Fatal("release 兜底密钥应为非空的进程级随机值")
	}
}
