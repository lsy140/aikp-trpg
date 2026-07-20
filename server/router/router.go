package router

import (
	v1 "aikp-trpg/server/api/v1"
	"aikp-trpg/server/config"
	"aikp-trpg/server/middleware"

	"github.com/gin-gonic/gin"
)

type RouterGroup struct {
	AuthAPI *v1.AuthAPI
	Cfg     *config.Config
}

func (rg *RouterGroup) Setup() *gin.Engine {
	r := gin.Default()

	// 健康检查
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 认证路由组
	auth := r.Group("/api/auth")
	{
		auth.POST("/register", rg.AuthAPI.Register)
		auth.POST("/login", rg.AuthAPI.Login)

		protected := auth.Group("")
		protected.Use(middleware.AuthRequired(rg.Cfg))
		{
			protected.GET("/me", rg.AuthAPI.Me)
		}
	}

	return r
}
