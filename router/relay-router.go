package router

import (
	"github.com/asjfoajs/new-api-learning/controller"
	"github.com/asjfoajs/new-api-learning/middleware"
	"github.com/asjfoajs/new-api-learning/types"

	"github.com/gin-gonic/gin"
)

func SetRelayRouter(router *gin.Engine) {
	router.Use(middleware.CORS())
	router.Use(middleware.StatsMiddleware())

	relayV1Router := router.Group("/v1")
	// relayV1Router.Use(middleware.TokenAuth()) // Token 认证
	// relayV1Router.Use(middleware.ModelRequestRateLimit()) // 模型请求限流
	{
		//http router
		httpRouter := relayV1Router.Group("")
		httpRouter.Use(middleware.Distribute()) // 分发=>核心业务逻辑

		// chat related routes
		httpRouter.POST("/completions", func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatOpenAI)
		})
		httpRouter.POST("/chat/completions", func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatOpenAI)
		})
	}
}
