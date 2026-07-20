package v1

import (
	"net/http"

	"aikp-trpg/server/model"
	"aikp-trpg/server/service"

	"github.com/gin-gonic/gin"
)

type AuthAPI struct {
	authService *service.AuthService
}

func NewAuthAPI(authService *service.AuthService) *AuthAPI {
	return &AuthAPI{authService: authService}
}

// Register POST /api/auth/register
func (a *AuthAPI) Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Fail(400, "参数错误: "+err.Error()))
		return
	}

	user, err := a.authService.Register(&req)
	if err != nil {
		c.JSON(http.StatusConflict, model.Fail(409, err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.OkWithMsg("注册成功", user))
}

// Login POST /api/auth/login
func (a *AuthAPI) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Fail(400, "参数错误: "+err.Error()))
		return
	}

	resp, err := a.authService.Login(&req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.Fail(401, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.OkWithMsg("登录成功", resp))
}

// Me GET /api/auth/me  (需 JWT 中间件)
func (a *AuthAPI) Me(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, model.Fail(401, "未登录"))
		return
	}

	user, err := a.authService.GetProfile(userID.(uint))
	if err != nil {
		c.JSON(http.StatusNotFound, model.Fail(404, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.Ok(user))
}
