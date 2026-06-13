package app

import "strings"

type LoginRequest struct {
	Email        string `json:"email"`
	Mobile       string `json:"mobile"`
	Password     string `json:"password"`
	Nickname     string `json:"nickname,omitempty"`
	CaptchaToken string `json:"captcha_token,omitempty"`
	InviteCode   string `json:"invite_code,omitempty"` // 注册时携带的推荐邀请码（用于分销绑定）
}

type LoginUser struct {
	ID       int64    `json:"id"`
	Nickname string   `json:"nickname"`
	Roles    []string `json:"roles"`
}

type LoginResult struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresIn    int       `json:"expires_in"`
	User         LoginUser `json:"user"`
}

type PasswordResetRequest struct {
	Account      string `json:"account"`
	Email        string `json:"email"`
	Mobile       string `json:"mobile"`
	Token        string `json:"token"`
	Password     string `json:"password"`
	CaptchaToken string `json:"captcha_token,omitempty"`
}

func MockLoginResult() LoginResult {
	return LoginResult{
		AccessToken:  adminAccessToken(),
		RefreshToken: "dev-refresh-token",
		ExpiresIn:    7200,
		User: LoginUser{
			ID:       1,
			Nickname: "平台管理员",
			Roles:    []string{"admin", "super_admin"},
		},
	}
}

func MockUserLoginResult() LoginResult {
	return LoginResult{
		AccessToken:  userAccessToken(),
		RefreshToken: "dev-user-refresh-token",
		ExpiresIn:    7200,
		User: LoginUser{
			ID:       2,
			Nickname: "普通用户",
			Roles:    []string{"user"},
		},
	}
}

func DefaultAuthContext() AuthContext {
	return AuthContext{
		UserID:   1,
		Nickname: "平台管理员",
		Roles:    []string{"admin", "super_admin"},
	}
}

func DefaultUserAuthContext() AuthContext {
	return AuthContext{
		UserID:   2,
		Nickname: "普通用户",
		Roles:    []string{"user"},
	}
}

func AuthContextFromToken(token string) (AuthContext, bool) {
	claims, ok := AuthClaimsFromToken(token)
	if ok {
		return AuthContext{UserID: claims.UserID, Nickname: claims.Nickname, Roles: claims.Roles}, true
	}
	return AuthContext{}, false
}

func AuthClaimsFromToken(token string) (userTokenClaims, bool) {
	token = strings.TrimSpace(token)
	if token == "" {
		return userTokenClaims{}, false
	}

	// 优先校验真实签名 token（生产与开发都生效）。
	if claims, err := parseUserToken(token); err == nil {
		roles := claims.Roles
		if len(roles) == 0 {
			roles = []string{"user"}
		}
		claims.Roles = roles
		return claims, true
	}

	// 开发态保留固定 token，便于本地联调（生产 LocalDevAuthEnabled=false 时不生效）。
	if LocalDevAuthEnabled() {
		switch token {
		case adminAccessToken():
			return userTokenClaims{UserID: 1, Nickname: "平台管理员", Roles: []string{"admin", "super_admin"}, TokenVersion: -1}, true
		case userAccessToken():
			return userTokenClaims{UserID: 2, Nickname: "普通用户", Roles: []string{"user"}, TokenVersion: -1}, true
		}
	}

	return userTokenClaims{}, false
}

func adminAccessToken() string {
	return envOr("DEV_ADMIN_ACCESS_TOKEN", "dev-access-token")
}

func userAccessToken() string {
	return envOr("DEV_USER_ACCESS_TOKEN", "dev-user-token")
}
