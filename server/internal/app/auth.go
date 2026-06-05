package app

import "strings"

type LoginRequest struct {
	Email    string `json:"email"`
	Mobile   string `json:"mobile"`
	Password string `json:"password"`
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

func LocalLoginResult(req LoginRequest) LoginResult {
	account := strings.ToLower(strings.TrimSpace(req.Email))
	mobile := strings.TrimSpace(req.Mobile)
	if account == "admin@example.com" || account == "admin@local.test" || mobile == "13800000000" {
		return MockLoginResult()
	}
	return MockUserLoginResult()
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
	token = strings.TrimSpace(token)
	if token == "" {
		return AuthContext{}, false
	}

	// 优先校验真实签名 token（生产与开发都生效）。
	if claims, err := parseUserToken(token); err == nil {
		roles := claims.Roles
		if len(roles) == 0 {
			roles = []string{"user"}
		}
		return AuthContext{UserID: claims.UserID, Nickname: claims.Nickname, Roles: roles}, true
	}

	// 开发态保留固定 token，便于本地联调（生产 LocalDevAuthEnabled=false 时不生效）。
	if LocalDevAuthEnabled() {
		switch token {
		case adminAccessToken():
			return DefaultAuthContext(), true
		case userAccessToken():
			return DefaultUserAuthContext(), true
		}
	}

	return AuthContext{}, false
}

func adminAccessToken() string {
	return envOr("DEV_ADMIN_ACCESS_TOKEN", "dev-access-token")
}

func userAccessToken() string {
	return envOr("DEV_USER_ACCESS_TOKEN", "dev-user-token")
}
