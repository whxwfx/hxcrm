package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/request"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

const scopeKey = "crm.access"

func Scope(c *gin.Context) spec.AccessScope { return c.MustGet(scopeKey).(spec.AccessScope) }

func Require(access usecase.Access, object, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		values := c.Request.Header.Values("Authorization")
		var token string
		if len(values) == 1 {
			parts := strings.Fields(values[0])
			if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
				token = parts[1]
			}
		}
		scope, err := access.Authorize(c.Request.Context(), token, request.Meta(c), object, action)
		if err != nil {
			c.Abort()
			if ecode.CodeOf(err) == ecode.ErrCodeUnauthorized {
				c.Header("WWW-Authenticate", "Bearer")
			}
			response.HandleError(c, err)
			return
		}
		c.Set(scopeKey, scope)
		c.Next()
	}
}

func Operations(access usecase.Access, object string) gin.HandlerFunc {
	read, manage := Require(access, object, "read"), Require(access, object, "manage")
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodGet {
			read(c)
			return
		}
		manage(c)
	}
}
