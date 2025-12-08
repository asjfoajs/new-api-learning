package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/asjfoajs/new-api-learning/common"
	"github.com/asjfoajs/new-api-learning/logger"
	"github.com/asjfoajs/new-api-learning/middleware"
	"github.com/asjfoajs/new-api-learning/model"
	"github.com/asjfoajs/new-api-learning/router"
	"github.com/asjfoajs/new-api-learning/service"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载环境变量（可选）
	//_ = godotenv.Load(".env")

	// 初始化环境变量
	//common.InitEnv()

	// 初始化日志
	logger.SetupLogger()

	// 设置 Gin 模式
	if os.Getenv("GIN_MODE") != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建 Gin 服务器
	server := gin.New()

	// 添加 panic 恢复中间件
	server.Use(gin.CustomRecovery(func(c *gin.Context, err any) {
		common.SysLog(fmt.Sprintf("panic detected: %v", err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"message": fmt.Sprintf("Panic detected, error: %v", err),
				"type":    "new_api_panic",
			},
		})
	}))

	// 添加请求 ID 中间件，记得替换成自己请求的request-id
	server.Use(middleware.RequestId())

	// 设置日志中间件
	middleware.SetUpLogger(server)

	// 注册路由（只注册 relay 路由）
	router.SetRelayRouter(server)

	// 获取端口号
	//port := os.Getenv("PORT")
	//if port == "" {
	//	port = strconv.Itoa(*common.Port)
	//}
	port := strconv.Itoa(*common.Port)

	// 启动信息
	common.SysLog(fmt.Sprintf("New API Learning started on port %s", port))
	common.SysLog("Available endpoints:")
	common.SysLog("  POST /v1/completions")
	common.SysLog("  POST /v1/chat/completions")

	//初始化自己写的假数据
	model.InitChannelCache()
	service.InitHttpClient()
	// 启动服务器
	err := server.Run(":" + port)

	if err != nil {
		common.FatalLog("failed to start HTTP server: " + err.Error())
	}
}
