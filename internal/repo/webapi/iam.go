// Package webapi 适配独立业务服务的 HTTP 协议。
package webapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/whxwfx/hxiam/pkg/iamclient"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

// IAM 复用同一 HTTP 客户端。服务凭据仅发送给配置的内部 HTTPS 地址。
type IAM struct {
	base, credential, application, redirect string
	client                                  *http.Client
	sdk                                     *iamclient.Client
	web                                     iamclient.AppClient
}

type IAMOptions struct {
	BaseURL, ServiceID, Audience, Application, TokenIssuer, ClientID, RedirectURI string
	ServiceSecret, ClientSecret                                                   string `json:"-"`
	Transport                                                                     http.RoundTripper
}

func NewIAM(o IAMOptions) (*IAM, error) {
	if o.BaseURL == "" {
		return &IAM{}, nil
	}
	if o.Application == "" {
		return nil, errors.New("missing IAM application")
	}
	const timeout = 2 * time.Second
	sdk, err := iamclient.New(iamclient.Options{
		BaseURL: o.BaseURL, ServiceID: o.ServiceID, ServiceSecret: o.ServiceSecret, Audience: o.Audience, Issuer: o.TokenIssuer,
		TokenAudience: "app:" + o.Application, Timeout: timeout, Transport: o.Transport,
	})
	if err != nil {
		return nil, err
	}
	return &IAM{base: strings.TrimRight(o.BaseURL, "/"), credential: "Bearer " + o.ServiceID + "." + o.ServiceSecret, application: o.Application,
		sdk: sdk, web: iamclient.AppClient{ID: o.ClientID, Secret: o.ClientSecret}, redirect: o.RedirectURI,
		client: &http.Client{Timeout: timeout, Transport: o.Transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func unavailable(err error) error { return ecode.E("IAM", ecode.ErrCodeIAMUnavailable, "", err) }

func post[T any](ctx context.Context, c *IAM, path string, input any) (*T, error) {
	if !strings.HasPrefix(c.base, "https://") {
		return nil, unavailable(errors.New("IAM not configured"))
	}
	body, err := json.Marshal(input)
	if err != nil {
		return nil, unavailable(err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/api/v1/service/"+path, bytes.NewReader(body))
	if err != nil {
		return nil, unavailable(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", c.credential)
	res, err := c.client.Do(req)
	if err != nil {
		return nil, unavailable(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, unavailable(fmt.Errorf("%s returned HTTP %d", path, res.StatusCode))
	}
	const max = 128 << 10
	data, err := io.ReadAll(io.LimitReader(res.Body, max+1))
	if err != nil {
		return nil, unavailable(err)
	}
	var envelope struct {
		Code int
		Data *T
	}
	if len(data) > max || json.Unmarshal(data, &envelope) != nil || envelope.Code != 200 || envelope.Data == nil {
		return nil, unavailable(errors.New("invalid IAM response"))
	}
	return envelope.Data, nil
}

func (c *IAM) GetSession(ctx context.Context, token string, meta spec.ClientMeta) (spec.SessionView, error) {
	if c.sdk == nil {
		return spec.SessionView{}, unavailable(errors.New("IAM not configured"))
	}
	if len(meta.UserAgent) > 2048 {
		meta.UserAgent = ""
	}
	out, err := c.sdk.ValidateSession(ctx, token, iamclient.ClientMeta{IP: meta.IP, RequestID: meta.RequestID, UserAgent: meta.UserAgent})
	if err != nil {
		return spec.SessionView{}, unavailable(err)
	}
	// 未绑定服务会接受中心令牌；CRM 只接收本应用直接签发的客户端会话。
	if !out.Active || out.ClientID == "" || out.Actor != "" {
		return spec.SessionView{}, nil
	}
	return spec.SessionView{Active: true, UserID: uuid.MustParse(out.UserID), SessionID: uuid.MustParse(out.SessionID),
		ClientID: out.ClientID, AuthzVersion: out.AuthzVersion, Restricted: out.Restricted, Degraded: out.Degraded,
		StrongAuthAt: out.StrongAuthAt, StaleCredentials: out.StaleCredentials, SameNetwork: out.SameNetwork}, nil
}

type policyResult struct {
	Allowed *bool
	Scopes  []string
	OrgIDs  []uuid.UUID
	Fields  []struct{ Field, Effect string }
}

func (c *IAM) GetPolicy(ctx context.Context, q spec.PolicyQuery) (spec.PolicyView, error) {
	// IAM Resource 只接受点分资源；应用权限清单中的冒号对象不能代替行与字段策略。
	resource, ok := strings.CutPrefix(q.Object, "crm.")
	if !ok || resource == "" {
		return spec.PolicyView{}, unavailable(errors.New("invalid CRM policy object"))
	}
	out, err := post[policyResult](ctx, c, "authz/policy", map[string]any{
		"userID": q.UserID, "object": c.application + "." + resource, "action": q.Action, "fields": q.Fields,
	})
	if err != nil {
		return spec.PolicyView{}, err
	}
	if out.Allowed == nil {
		return spec.PolicyView{}, unavailable(errors.New("missing IAM decision"))
	}
	if !*out.Allowed {
		return spec.PolicyView{}, nil
	}
	if out.Scopes == nil || out.OrgIDs == nil || len(out.Fields) != len(q.Fields) {
		return spec.PolicyView{}, unavailable(errors.New("incomplete IAM policy"))
	}
	for i, f := range out.Fields {
		if f.Field != q.Fields[i] {
			return spec.PolicyView{}, unavailable(errors.New("unexpected IAM field"))
		}
		// 主责与审计的标识字段不能脱敏后用于交接。任一字段不可读时拒绝整次读取。
		if f.Effect != "allow" {
			return spec.PolicyView{}, nil
		}
	}
	return spec.PolicyView{Allowed: true, Scopes: out.Scopes, OrgIDs: out.OrgIDs}, nil
}

// 缺少 active 或 member 与明确停用必须区分，避免 IAM 故障释放在职人员的业务。
func (c *IAM) profile(ctx context.Context, id uuid.UUID) (spec.ProfileView, bool, error) {
	var empty spec.ProfileView
	type profile struct {
		Active      *bool
		UserID      uuid.UUID
		DisplayName string
	}
	in := map[string]any{"userID": id}
	out, err := post[profile](ctx, c, "users/get", in)
	if err != nil {
		return empty, false, err
	}
	if out.Active == nil || (*out.Active && (out.UserID != id || id == uuid.Nil)) || (!*out.Active && out.UserID != uuid.Nil) {
		return empty, false, unavailable(errors.New("invalid IAM user status"))
	}
	if !*out.Active {
		return empty, false, nil
	}
	type membership struct {
		Member      *bool
		Permissions []string
	}
	app, err := post[membership](ctx, c, "users/permissions", in)
	if err != nil {
		return empty, false, err
	}
	if app.Member == nil || app.Permissions == nil {
		return empty, false, unavailable(errors.New("missing IAM membership"))
	}
	if !*app.Member {
		return empty, false, nil
	}
	return spec.ProfileView{Application: c.application, DisplayName: out.DisplayName, Permissions: app.Permissions}, true, nil
}

func (c *IAM) IsActive(ctx context.Context, id uuid.UUID) (bool, error) {
	_, ok, err := c.profile(ctx, id)
	return ok, err
}

func (c *IAM) GetProfile(ctx context.Context, id uuid.UUID) (spec.ProfileView, error) {
	p, ok, err := c.profile(ctx, id)
	if err != nil {
		return p, err
	}
	if !ok {
		return p, ecode.E("IAM", ecode.ErrCodeForbidden, "", nil)
	}
	return p, nil
}

func ssoError(err error) error {
	if e, ok := errors.AsType[*iamclient.Error](err); ok {
		switch e.Status {
		case 400, 401:
			return ecode.E("SSO", ecode.ErrCodeUnauthorized, "", err)
		case 403:
			return ecode.E("SSO", ecode.ErrCodeForbidden, "", err)
		}
	}
	return unavailable(err)
}

func (c *IAM) tokens(t *iamclient.AppTokens, err error) (spec.AppTokensView, error) {
	if err != nil {
		return spec.AppTokensView{}, ssoError(err)
	}
	id, err := uuid.Parse(t.UserID)
	if err != nil || id == uuid.Nil || t.Application != c.application || t.AccessToken == "" || len(t.AccessToken) > 3800 || t.RefreshToken == "" || len(t.RefreshToken) > 128 || !t.ExpiresAt.After(time.Now()) {
		return spec.AppTokensView{}, unavailable(iamclient.ErrResponse)
	}
	return spec.AppTokensView{AccessToken: t.AccessToken, RefreshToken: t.RefreshToken, ExpiresAt: t.ExpiresAt}, nil
}

func (c *IAM) Exchange(ctx context.Context, ticket, verifier string) (spec.AppTokensView, error) {
	return c.tokens(c.sdk.Exchange(ctx, c.web, ticket, verifier, c.redirect))
}

func (c *IAM) Refresh(ctx context.Context, refresh string) (spec.AppTokensView, error) {
	return c.tokens(c.sdk.Refresh(ctx, c.web, refresh))
}

func (c *IAM) Logout(ctx context.Context, refresh, scope string) error {
	if err := c.sdk.Logout(ctx, c.web, refresh, scope); err != nil {
		return ssoError(err)
	}
	return nil
}
