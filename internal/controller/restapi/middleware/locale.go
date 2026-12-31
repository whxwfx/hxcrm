package middleware

import (
	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/pkg/i18n"
)

// Locale 按查询参数 lang 或 Accept-Language 写入请求语言。
func Locale() gin.HandlerFunc {
	return func(c *gin.Context) {
		lang := c.Query("lang")
		if lang == "" {
			lang = c.GetHeader("Accept-Language")
		}
		ctx := i18n.With(c.Request.Context(), i18n.Match(lang))
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
