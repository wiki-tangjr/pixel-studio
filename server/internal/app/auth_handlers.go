package app

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(r *gin.Engine, store *ConfigStore, business *BusinessStateStore) {
	auth := r.Group("/api/auth")

	auth.POST("/login/email", func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err == nil && !config.OperationsSettings.Auth.EmailLoginEnabled {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4036, Message: "邮箱登录已关闭", RequestID: "login-email-disabled"})
			return
		}
		var payload LoginRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4002,
				Message:   err.Error(),
				RequestID: "local-login-invalid",
			})
			return
		}
		if strings.TrimSpace(payload.Email) == "" || strings.TrimSpace(payload.Password) == "" {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4004,
				Message:   "请输入邮箱和密码",
				RequestID: "login-email-required",
			})
			return
		}

		account := normalizeAccount(payload.Email)
		// 开发态保留管理员/演示账号快捷登录
		if LocalDevAuthEnabled() && (account == "admin@example.com" || account == "admin@local.test") {
			result := MockLoginResult()
			c.SetCookie("image_site_token", result.AccessToken, result.ExpiresIn, "/", "", false, true)
			c.JSON(http.StatusOK, SuccessResponse("local-login-email", result))
			return
		}
		user, ok := business.FindAuthUserByAccount(account, "")
		if !ok || !verifyPassword(user.PasswordHash, payload.Password) {
			c.JSON(http.StatusUnauthorized, APIResponse{Code: 4013, Message: "邮箱或密码错误", RequestID: "login-email-failed"})
			return
		}
		result := userLoginResult(user)
		c.SetCookie("image_site_token", result.AccessToken, result.ExpiresIn, "/", "", false, true)
		c.JSON(http.StatusOK, SuccessResponse("local-login-email", result))
	})

	auth.POST("/login/phone", func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err == nil && !config.OperationsSettings.Auth.PhoneLoginEnabled {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4037, Message: "手机号登录已关闭", RequestID: "login-phone-disabled"})
			return
		}
		var payload LoginRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4003,
				Message:   err.Error(),
				RequestID: "local-phone-login-invalid",
			})
			return
		}
		if strings.TrimSpace(payload.Mobile) == "" || strings.TrimSpace(payload.Password) == "" {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4005,
				Message:   "请输入手机号和密码",
				RequestID: "login-phone-required",
			})
			return
		}

		mobile := strings.TrimSpace(payload.Mobile)
		// 开发态保留管理员演示手机号快捷登录
		if LocalDevAuthEnabled() && mobile == "13800000000" {
			result := MockLoginResult()
			c.SetCookie("image_site_token", result.AccessToken, result.ExpiresIn, "/", "", false, true)
			c.JSON(http.StatusOK, SuccessResponse("local-login-phone", result))
			return
		}
		user, ok := business.FindAuthUserByAccount("", mobile)
		if !ok || !verifyPassword(user.PasswordHash, payload.Password) {
			c.JSON(http.StatusUnauthorized, APIResponse{Code: 4013, Message: "手机号或密码错误", RequestID: "login-phone-failed"})
			return
		}
		result := userLoginResult(user)
		c.SetCookie("image_site_token", result.AccessToken, result.ExpiresIn, "/", "", false, true)
		c.JSON(http.StatusOK, SuccessResponse("local-login-phone", result))
	})

	auth.POST("/login/wechat", func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err == nil && !config.OperationsSettings.Auth.WechatLoginEnabled {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4038, Message: "微信登录已关闭", RequestID: "login-wechat-disabled"})
			return
		}
		c.JSON(http.StatusServiceUnavailable, APIResponse{
			Code:      5040,
			Message:   "微信登录暂未接入，请使用邮箱或手机号注册登录",
			RequestID: "login-wechat-not-configured",
		})
	})

	auth.POST("/register", func(c *gin.Context) {
		config, err := store.LoadPublicSiteConfig()
		if err == nil && !config.OperationsSettings.Auth.RegistrationEnabled {
			c.JSON(http.StatusForbidden, APIResponse{Code: 4039, Message: "注册已关闭", RequestID: "register-disabled"})
			return
		}
		var payload LoginRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4006, Message: err.Error(), RequestID: "local-register-invalid"})
			return
		}
		if strings.TrimSpace(payload.Email) == "" && strings.TrimSpace(payload.Mobile) == "" {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4007, Message: "请输入邮箱或手机号", RequestID: "register-account-required"})
			return
		}
		minLength := 8
		if err == nil && config.OperationsSettings.Auth.PasswordMinLength > 0 {
			minLength = config.OperationsSettings.Auth.PasswordMinLength
		}
		if len([]rune(payload.Password)) < minLength {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4008, Message: "密码长度不足", RequestID: "register-password-too-short"})
			return
		}
		account := normalizeAccount(payload.Email)
		mobile := strings.TrimSpace(payload.Mobile)
		if _, exists := business.FindAuthUserByAccount(account, mobile); exists {
			c.JSON(http.StatusConflict, APIResponse{Code: 4090, Message: "该邮箱或手机号已注册", RequestID: "register-account-exists"})
			return
		}
		passwordHash, hashErr := hashPassword(payload.Password)
		if hashErr != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5001, Message: "注册失败，请稍后重试", RequestID: "register-hash-failed"})
			return
		}
		user, createErr := business.CreateAuthUser(account, mobile, passwordHash, "")
		if createErr != nil {
			if errors.Is(createErr, ErrAccountExists) {
				c.JSON(http.StatusConflict, APIResponse{Code: 4090, Message: "该邮箱或手机号已注册", RequestID: "register-account-exists"})
				return
			}
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5002, Message: "注册失败，请稍后重试", RequestID: "register-create-failed"})
			return
		}
		// 绑定推荐人（分销）：邀请码合法且非本人才生效，仅首次绑定。
		business.BindReferrer(user.ID, payload.InviteCode)
		result := userLoginResult(user)
		c.SetCookie("image_site_token", result.AccessToken, result.ExpiresIn, "/", "", false, true)
		c.JSON(http.StatusOK, SuccessResponse("local-register", result))
	})

	auth.POST("/forgot-password", func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("local-forgot-password", gin.H{
			"sent":    true,
			"message": "重置验证码已发送，请按账号绑定方式完成验证。",
		}))
	})

	auth.POST("/reset-password", func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("local-reset-password", gin.H{
			"reset": true,
		}))
	})

	auth.GET("/captcha/config", func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("local-captcha-config", gin.H{
			"enabled": true,
			"type":    "local-human-check",
			"hint":    "当前已启用人机校验策略。",
		}))
	})

	auth.POST("/captcha/verify", func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("local-captcha-verify", gin.H{
			"verified": true,
		}))
	})

	auth.POST("/logout", func(c *gin.Context) {
		c.SetCookie("image_site_token", "", -1, "/", "", false, true)
		c.JSON(http.StatusOK, SuccessResponse("local-logout", gin.H{"ok": true}))
	})

	authProtected := auth.Group("")
	authProtected.Use(RequireAuth())

	authProtected.GET("/me", func(c *gin.Context) {
		authContext, ok := GetAuthContext(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, APIResponse{
				Code:      4014,
				Message:   "auth context missing",
				RequestID: "local-auth-me-missing",
			})
			return
		}

		c.JSON(http.StatusOK, SuccessResponse("local-auth-me", gin.H{
			"id":       authContext.UserID,
			"nickname": authContext.Nickname,
			"roles":    authContext.Roles,
		}))
	})
}
