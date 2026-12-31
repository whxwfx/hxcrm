package public

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

const (
	flowCookie    = "__Host-hxcrm-flow"
	accessCookie  = "__Host-hxcrm-access"
	refreshCookie = "__Host-hxcrm-refresh"
)

type SSOAPI struct {
	Sessions usecase.SSO
	Origin   string
}

func (a *SSOAPI) Mount(r *gin.RouterGroup) {
	if a == nil || a.Origin == "" {
		return
	}
	g := r.Group("/sso", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Header("Referrer-Policy", "no-referrer")
		if c.Request.Method == http.MethodPost && !a.sameOrigin(c) {
			c.Abort()
			response.Fail(c, ecode.E("SSO", ecode.ErrCodeForbidden, "", nil))
		}
	})
	g.GET("/login", a.login)
	g.GET("/callback", a.callback)
	g.POST("/refresh", a.refresh)
	g.POST("/logout", a.logout)
	r.Use(a.browser)
}

func (a *SSOAPI) sameOrigin(c *gin.Context) bool {
	origins := c.Request.Header.Values("Origin")
	return len(origins) == 1 && origins[0] == a.Origin && c.GetHeader("X-CRM-Request") == "1"
}

// 仅在同源浏览器请求上启用 Cookie。显式 Authorization 即使无效也不回退。
func (a *SSOAPI) browser(c *gin.Context) {
	if len(c.Request.Header.Values("Authorization")) != 0 {
		return
	}
	token, err := c.Cookie(accessCookie)
	if err != nil || token == "" {
		return
	}
	if c.Request.Method != http.MethodGet && !a.sameOrigin(c) {
		c.Abort()
		response.Fail(c, ecode.E("SSO", ecode.ErrCodeForbidden, "", nil))
		return
	}
	c.Request.Header.Set("Authorization", "Bearer "+token)
}

func cookie(c *gin.Context, name, value string, seconds int, mode http.SameSite) {
	http.SetCookie(c.Writer, &http.Cookie{Name: name, Value: value, MaxAge: seconds, Path: "/", Secure: true, HttpOnly: true, SameSite: mode})
}

func save(c *gin.Context, t spec.AppTokensView) {
	cookie(c, accessCookie, t.AccessToken, max(1, int(time.Until(t.ExpiresAt).Seconds())), http.SameSiteLaxMode)
	cookie(c, refreshCookie, t.RefreshToken, 0, http.SameSiteLaxMode)
}

// @Summary 发起 CRM 应用单点登录
// @Tags SSO
// @Success 302 "跳转 IAM"
// @Failure 503 {object} response.Response[any]
// @Router /api/v1/sso/login [get]
func (a *SSOAPI) login(c *gin.Context) {
	flow, err := a.Sessions.Start()
	if err != nil {
		response.Fail(c, err)
		return
	}
	cookie(c, flowCookie, flow.State+"."+flow.Verifier, 600, http.SameSiteLaxMode)
	c.Redirect(http.StatusFound, flow.URL)
}

// @Summary 兑换一次性票据并设置应用 Cookie
// @Tags SSO
// @Param ticket query string true "IAM 票据"
// @Param state query string true "登录关联值"
// @Success 303 "返回 CRM 首页"
// @Failure 401,403,503 {object} response.Response[any]
// @Router /api/v1/sso/callback [get]
func (a *SSOAPI) callback(c *gin.Context) {
	flow, _ := c.Cookie(flowCookie)
	cookie(c, flowCookie, "", -1, http.SameSiteLaxMode)
	t, err := a.Sessions.Complete(c.Request.Context(), flow, c.Query("state"), c.Query("ticket"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	save(c, t)
	c.Redirect(http.StatusSeeOther, "/")
}

// @Summary 轮换 CRM 应用令牌
// @Tags SSO
// @Param X-CRM-Request header string true "1，同源请求"
// @Success 200 {object} response.Response[any]
// @Failure 401,403,503 {object} response.Response[any]
// @Router /api/v1/sso/refresh [post]
func (a *SSOAPI) refresh(c *gin.Context) {
	refresh, _ := c.Cookie(refreshCookie)
	t, err := a.Sessions.Refresh(c.Request.Context(), refresh)
	if err != nil {
		response.Fail(c, err)
		return
	}
	save(c, t)
	response.Success(c, "ok")
}

// @Summary 结束当前客户端、整个应用或中心会话
// @Tags SSO
// @Param X-CRM-Request header string true "1，同源请求"
// @Param scope query string false "默认 client" Enums(client,application,central)
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,503 {object} response.Response[any]
// @Router /api/v1/sso/logout [post]
func (a *SSOAPI) logout(c *gin.Context) {
	refresh, _ := c.Cookie(refreshCookie)
	err := a.Sessions.Logout(c.Request.Context(), refresh, c.DefaultQuery("scope", "client"))
	if ecode.CodeOf(err) != ecode.ErrCodeInvalidRequest {
		for _, name := range []string{accessCookie, refreshCookie, flowCookie} {
			cookie(c, name, "", -1, http.SameSiteLaxMode)
		}
	}
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, "ok")
}
