package app

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type AuthContext struct {
	UserID   int64
	Nickname string
	Roles    []string
}

const authContextKey = "auth_context"

func RequireAuth() gin.HandlerFunc {
	return RequireAuthWithStore(nil)
}

func RequireAuthWithStore(store *BusinessStateStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			if cookieToken, err := c.Cookie("image_site_token"); err == nil && cookieToken != "" {
				header = "Bearer " + cookieToken
			}
		}

		if header == "" {
			c.JSON(http.StatusUnauthorized, APIResponse{
				Code:      4010,
				Message:   "missing authorization header",
				RequestID: "auth-required",
			})
			c.Abort()
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer"))
		if token == "" {
			c.JSON(http.StatusUnauthorized, APIResponse{
				Code:      4011,
				Message:   "invalid bearer token",
				RequestID: "auth-invalid-token",
			})
			c.Abort()
			return
		}

		claims, ok := AuthClaimsFromToken(token)
		if !ok {
			c.JSON(http.StatusUnauthorized, APIResponse{
				Code:      4015,
				Message:   "invalid or expired token",
				RequestID: "auth-token-rejected",
			})
			c.Abort()
			return
		}

		if store != nil && claims.TokenVersion >= 0 {
			user, found := store.FindAuthUserByID(claims.UserID)
			if !found || !authUserIsActive(user) {
				c.JSON(http.StatusUnauthorized, APIResponse{
					Code:      4016,
					Message:   "账号已停用，请联系管理员",
					RequestID: "auth-user-disabled",
				})
				c.Abort()
				return
			}
			if user.TokenVersion != claims.TokenVersion {
				c.JSON(http.StatusUnauthorized, APIResponse{
					Code:      4017,
					Message:   "登录状态已失效，请重新登录",
					RequestID: "auth-token-revoked",
				})
				c.Abort()
				return
			}
			claims.Nickname = user.Nickname
			claims.Roles = user.Roles
			if len(claims.Roles) == 0 {
				claims.Roles = []string{"user"}
			}
		}

		authContext := AuthContext{UserID: claims.UserID, Nickname: claims.Nickname, Roles: claims.Roles}
		c.Set(authContextKey, authContext)
		c.Next()
	}
}

func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		value, exists := c.Get(authContextKey)
		if !exists {
			c.JSON(http.StatusUnauthorized, APIResponse{
				Code:      4012,
				Message:   "auth context missing",
				RequestID: "auth-context-missing",
			})
			c.Abort()
			return
		}

		auth, ok := value.(AuthContext)
		if !ok {
			c.JSON(http.StatusUnauthorized, APIResponse{
				Code:      4013,
				Message:   "auth context invalid",
				RequestID: "auth-context-invalid",
			})
			c.Abort()
			return
		}

		if !hasRole(auth.Roles, "admin") {
			c.JSON(http.StatusForbidden, APIResponse{
				Code:      4030,
				Message:   "admin role required",
				RequestID: "admin-required",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func RequireSuperAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		value, exists := c.Get(authContextKey)
		if !exists {
			c.JSON(http.StatusUnauthorized, APIResponse{Code: 4012, Message: "auth context missing", RequestID: "auth-context-missing"})
			c.Abort()
			return
		}

		auth, ok := value.(AuthContext)
		if !ok {
			c.JSON(http.StatusUnauthorized, APIResponse{Code: 4013, Message: "auth context invalid", RequestID: "auth-context-invalid"})
			c.Abort()
			return
		}

		if !hasRole(auth.Roles, "super_admin") && !hasRole(auth.Roles, "root") {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4034, Message: "super admin role required", RequestID: "super-admin-required"})
			c.Abort()
			return
		}

		c.Next()
	}
}

func SetAuthCookie(c *gin.Context, value string, maxAge int) {
	secure := requestIsHTTPS(c)
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "image_site_token",
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func SetGuestTrialCookie(c *gin.Context) {
	secure := requestIsHTTPS(c)
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "image_site_guest_trial_used",
		Value:    "1",
		Path:     "/",
		MaxAge:   86400 * 30,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func requestIsHTTPS(c *gin.Context) bool {
	if c == nil || c.Request == nil {
		return false
	}
	if c.Request.TLS != nil {
		return true
	}
	proto := strings.ToLower(strings.TrimSpace(c.GetHeader("X-Forwarded-Proto")))
	return proto == "https"
}

func IsSuperAdmin(c *gin.Context) bool {
	auth, ok := GetAuthContext(c)
	if !ok {
		return false
	}
	return hasRole(auth.Roles, "super_admin") || hasRole(auth.Roles, "root")
}

func hasRole(roles []string, expected string) bool {
	for _, role := range roles {
		if role == expected {
			return true
		}
	}
	return false
}

func GetAuthContext(c *gin.Context) (AuthContext, bool) {
	value, exists := c.Get(authContextKey)
	if !exists {
		return AuthContext{}, false
	}

	auth, ok := value.(AuthContext)
	return auth, ok
}
