package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

var Log = logrus.New()

// Logger 请求日志中间件
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		end := time.Now()
		latency := end.Sub(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()

		if raw != "" {
			path = path + "?" + raw
		}

		entry := Log.WithFields(logrus.Fields{
			"status":    statusCode,
			"latency":   latency.String(),
			"client_ip": clientIP,
			"method":    method,
			"path":      path,
		})

		if statusCode >= 500 {
			entry.Error("server error")
		} else if statusCode >= 400 {
			entry.Warn("client error")
		} else {
			entry.Info("request completed")
		}
	}
}

// Recovery 恢复中间件，捕获 panic 并记录日志
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		Log.Errorf("panic recovered: %v", recovered)
		c.AbortWithStatusJSON(500, gin.H{"code": 500, "message": "Internal Server Error"})
	})
}
