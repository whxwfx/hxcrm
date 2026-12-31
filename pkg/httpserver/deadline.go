package httpserver

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// WithoutWriteDeadline 取消该请求的服务端写截止时间。
// 服务器级 WriteTimeout 从读完请求头起算，覆盖整个处理过程，
// 同步执行的长任务与流式导出因此会被截断；这两类路由单独放开。
// 零值截止时间表示不限制。连接仍受停机流程约束。
func WithoutWriteDeadline() gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := http.NewResponseController(c.Writer).SetWriteDeadline(time.Time{}); err != nil {
			slog.WarnContext(c.Request.Context(), "extend write deadline failed", "error", err)
		}
		c.Next()
	}
}
