package middleware

import (
	"context"

	"github.com/asjfoajs/new-api-learning/common"
	"github.com/gin-gonic/gin"
)

func RequestId() func(c *gin.Context) {
	// 生成请求ID
	return func(c *gin.Context) {
		// 生成请求ID
		id := common.GetTimeString() + common.GetRandomString(8) // 时间戳() + 随机字符串
		// 设置请求ID
		c.Set(common.RequestIdKey, id)
		// 设置请求ID到上下文
		ctx := context.WithValue(c.Request.Context(), common.RequestIdKey, id)
		// 设置请求ID到请求
		c.Request = c.Request.WithContext(ctx)
		c.Header(common.RequestIdKey, id)
		c.Next()
	}
}
