package app

import "testing"

func TestValidChineseIDCard(t *testing.T) {
	// 校验位正确的合法样例（构造：前17位 + 正确校验位）。
	valid := []string{"110101199003076114", "440524188001010014"}
	for _, id := range valid {
		if !validChineseIDCard(id) {
			t.Fatalf("expected valid id: %s", id)
		}
	}
	bad := []string{"", "123", "110101199003076110", "440524188001010013", "abcdefghijklmnopqr"}
	for _, id := range bad {
		if validChineseIDCard(id) {
			t.Fatalf("expected invalid id: %s", id)
		}
	}
}

func TestMaskIDCard(t *testing.T) {
	got := maskIDCard("110101199003076114")
	if len(got) != 18 || got[0] != '1' || got[len(got)-1] != '4' {
		t.Fatalf("mask must keep first/last and length: %q", got)
	}
	for i := 1; i < len(got)-1; i++ {
		if got[i] != '*' {
			t.Fatalf("mask middle must be stars: %q", got)
		}
	}
}

func TestSubmitAndRealNameStatus(t *testing.T) {
	b := NewBusinessStateStore(newIsolatedRuntimeStore(t))
	cfg := RealNameSettingsConfig{Enabled: true}

	// 格式非法拒绝
	if _, err := b.SubmitRealName(1, "张三", "123", cfg); err == nil {
		t.Fatal("invalid id must be rejected")
	}
	// 姓名空拒绝
	if _, err := b.SubmitRealName(1, "", "110101199003076114", cfg); err == nil {
		t.Fatal("empty name must be rejected")
	}
	// 合法 → verified，且身份证脱敏不含明文
	rec, err := b.SubmitRealName(1, "张三", "110101199003076114", cfg)
	if err != nil || rec.Status != "verified" {
		t.Fatalf("valid submit should verify: %v %+v", err, rec)
	}
	if rec.IDCardMask == "110101199003076114" {
		t.Fatal("id card must be masked, never stored plaintext in record")
	}
	if _, verified := b.RealNameStatus(1); !verified {
		t.Fatal("user should be verified after submit")
	}
	if _, verified := b.RealNameStatus(2); verified {
		t.Fatal("other user must not be verified")
	}
}

func TestRealNameRequiredGating(t *testing.T) {
	b := NewBusinessStateStore(newIsolatedRuntimeStore(t))
	// 默认关：不强制
	if b.RealNameRequired(1, RealNameSettingsConfig{Enabled: false, Enforce: false}, "first_generate") {
		t.Fatal("disabled must not require")
	}
	// 开启+强制+时机匹配+未实名 → 需要
	enforce := RealNameSettingsConfig{Enabled: true, Enforce: true, EnforceAt: "first_generate"}
	if !b.RealNameRequired(1, enforce, "first_generate") {
		t.Fatal("enforced + unverified must require")
	}
	// 时机不匹配 → 不拦
	if b.RealNameRequired(1, enforce, "withdraw") {
		t.Fatal("non-matching stage must not require")
	}
	// 实名后 → 不再需要
	_, _ = b.SubmitRealName(1, "张三", "110101199003076114", enforce)
	if b.RealNameRequired(1, enforce, "first_generate") {
		t.Fatal("verified user must not be required")
	}
}
