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

		// // chat related routes
		// httpRouter.POST("/completions", func(c *gin.Context) {
		// 	controller.Relay(c, types.RelayFormatOpenAI)
		// })

		httpRouter.POST("/chat/completions", func(c *gin.Context) {
			chatCompletions(c)
		})
	}
}

// ChatCompletions godoc
// @Summary Chat Completions（OpenAI 兼容）
// @Description 兼容 OpenAI `/v1/chat/completions`，支持流式与非流式聊天补全。
// @Tags Chat
// @Accept json
// @Produce json
// @Param Authorization header string false "可选，Bearer <token>"

// @Param request body map[string]interface{} true "OpenAI ChatCompletion 请求体"
// @Success 200 {object} map[string]interface{} "非流式 JSON 响应"
// @Success 200 {string} string "text/event-stream 流式响应"
// @Router /v1/chat/completions [post]
func chatCompletions(c *gin.Context) {
	controller.Relay(c, types.RelayFormatOpenAI)
}
