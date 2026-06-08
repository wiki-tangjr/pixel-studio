package app

import (
	"fmt"
	"strings"
	"time"
)

// 实名认证（M6）：可配置二要素（姓名+身份证号），默认关；后台可开并选强制时机（注册/首次生成/提现前）。
// 真实二要素核验需对接第三方（阿里云实人/聚合数据）；未配供应商时做身份证格式+校验位验证（自助声明级）。

// UserRealNameRecord 用户实名记录（身份证号脱敏存储，绝不明文回传前端）。
type UserRealNameRecord struct {
	UserID     int64     `json:"user_id"`
	RealName   string    `json:"real_name"`
	IDCardMask string    `json:"id_card_mask"` // 脱敏：仅留前 1 后 1，如 4**************X
	Status     string    `json:"status"`       // verified / failed
	Provider   string    `json:"provider"`
	VerifiedAt time.Time `json:"verified_at"`
}

// RealNameVerifier 第三方二要素核验适配器接口。
type RealNameVerifier interface {
	Verify(name, idCard string) (bool, error)
	Name() string
}

func resolveRealNameVerifier(cfg RealNameSettingsConfig) RealNameVerifier {
	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	if provider == "" || strings.TrimSpace(cfg.AccessKey) == "" || strings.TrimSpace(cfg.SecretKey) == "" {
		return nil
	}
	switch provider {
	case "aliyun", "juhe":
		return &placeholderRealNameVerifier{provider: provider}
	default:
		return nil
	}
}

// placeholderRealNameVerifier 第三方核验占位：待后台填密钥后在 Verify 内实现真实二要素 API 调用。
type placeholderRealNameVerifier struct{ provider string }

func (v *placeholderRealNameVerifier) Name() string { return v.provider }
func (v *placeholderRealNameVerifier) Verify(name, idCard string) (bool, error) {
	// TODO(接入): 调用第三方姓名+身份证二要素核验 API；当前占位放行（仅占位阶段）。
	return true, nil
}

// validChineseIDCard 校验 18 位身份证号格式与校验位（GB11643 mod-11-2）。
func validChineseIDCard(id string) bool {
	id = strings.ToUpper(strings.TrimSpace(id))
	if len(id) != 18 {
		return false
	}
	weights := []int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}
	checks := []byte{'1', '0', 'X', '9', '8', '7', '6', '5', '4', '3', '2'}
	sum := 0
	for i := 0; i < 17; i++ {
		if id[i] < '0' || id[i] > '9' {
			return false
		}
		sum += int(id[i]-'0') * weights[i]
	}
	return id[17] == checks[sum%11]
}

func maskIDCard(id string) string {
	id = strings.TrimSpace(id)
	if len(id) < 2 {
		return "****"
	}
	return string(id[0]) + strings.Repeat("*", len(id)-2) + string(id[len(id)-1])
}

// SubmitRealName 提交实名：校验身份证格式+校验位、姓名非空，配置了供应商则做二要素核验，存脱敏记录。
func (s *BusinessStateStore) SubmitRealName(userID int64, name, idCard string, cfg RealNameSettingsConfig) (UserRealNameRecord, error) {
	if userID <= 0 {
		return UserRealNameRecord{}, fmt.Errorf("未登录")
	}
	name = strings.TrimSpace(name)
	idCard = strings.ToUpper(strings.TrimSpace(idCard))
	if name == "" {
		return UserRealNameRecord{}, fmt.Errorf("请填写真实姓名")
	}
	if !validChineseIDCard(idCard) {
		return UserRealNameRecord{}, fmt.Errorf("身份证号格式或校验位不正确")
	}
	provider := ""
	if v := resolveRealNameVerifier(cfg); v != nil {
		ok, err := v.Verify(name, idCard)
		if err != nil {
			return UserRealNameRecord{}, fmt.Errorf("实名核验服务异常，请稍后重试")
		}
		if !ok {
			return UserRealNameRecord{}, fmt.Errorf("姓名与身份证号不匹配")
		}
		provider = v.Name()
	}
	record := UserRealNameRecord{
		UserID:     userID,
		RealName:   name,
		IDCardMask: maskIDCard(idCard),
		Status:     "verified",
		Provider:   provider,
		VerifiedAt: time.Now(),
	}
	_ = s.stateStore.Update(func(state *RuntimeState) {
		for i := range state.UserRealNames {
			if state.UserRealNames[i].UserID == userID {
				state.UserRealNames[i] = record
				return
			}
		}
		state.UserRealNames = append(state.UserRealNames, record)
	})
	return record, nil
}

// RealNameStatus 返回用户实名记录（脱敏）与是否已实名。
func (s *BusinessStateStore) RealNameStatus(userID int64) (UserRealNameRecord, bool) {
	if userID <= 0 {
		return UserRealNameRecord{}, false
	}
	state, err := s.stateStore.Load()
	if err != nil {
		return UserRealNameRecord{}, false
	}
	for _, r := range state.UserRealNames {
		if r.UserID == userID {
			return r, r.Status == "verified"
		}
	}
	return UserRealNameRecord{}, false
}

// RealNameRequired 在指定时机判断是否需先实名：仅当 Enabled+Enforce 且时机匹配且用户未实名时返回 true。
func (s *BusinessStateStore) RealNameRequired(userID int64, cfg RealNameSettingsConfig, at string) bool {
	if !cfg.Enabled || !cfg.Enforce {
		return false
	}
	if strings.TrimSpace(cfg.EnforceAt) != at {
		return false
	}
	_, verified := s.RealNameStatus(userID)
	return !verified
}
