package service

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"net/url"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/whxwfx/hxiam/pkg/iamclient"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

type SSO struct {
	sessions                     repo.AppSessions
	loginURL, clientID, redirect string
}

func NewSSO(s repo.AppSessions, loginURL, clientID, redirect string) *SSO {
	return &SSO{s, loginURL, clientID, redirect}
}

func (s *SSO) Start() (spec.LoginView, error) {
	verifier, challenge, err := iamclient.NewVerifier()
	if err != nil {
		return spec.LoginView{}, ecode.E("SSO", ecode.ErrCodeIAMUnavailable, "", err)
	}
	var buf [32]byte
	rand.Read(buf[:])
	state := base64.RawURLEncoding.EncodeToString(buf[:])
	q := url.Values{"client_id": {s.clientID}, "redirect_uri": {s.redirect}, "code_challenge": {challenge}, "state": {state}}
	return spec.LoginView{URL: s.loginURL + "/user/sso?" + q.Encode(), State: state, Verifier: verifier}, nil
}

func (s *SSO) Complete(ctx context.Context, flow, state, ticket string) (spec.AppTokensView, error) {
	expected, verifier, ok := strings.Cut(flow, ".")
	if !ok || len(expected) != 43 || len(verifier) != 43 || subtle.ConstantTimeCompare([]byte(expected), []byte(state)) != 1 || ticket == "" || len(ticket) > 128 {
		return spec.AppTokensView{}, ecode.E("SSO", ecode.ErrCodeUnauthorized, "", nil)
	}
	return s.sessions.Exchange(ctx, ticket, verifier)
}

func (s *SSO) Refresh(ctx context.Context, refresh string) (spec.AppTokensView, error) {
	if refresh == "" || len(refresh) > 128 {
		return spec.AppTokensView{}, ecode.E("SSO", ecode.ErrCodeUnauthorized, "", nil)
	}
	return s.sessions.Refresh(ctx, refresh)
}

func (s *SSO) Logout(ctx context.Context, refresh, scope string) error {
	if !slices.Contains([]string{"client", "application", "central"}, scope) {
		return ecode.E("SSO", ecode.ErrCodeInvalidRequest, "", nil)
	}
	if refresh == "" {
		return ecode.E("SSO", ecode.ErrCodeUnauthorized, "", nil)
	}
	return s.sessions.Logout(ctx, refresh, scope)
}

type CurrentProfile struct {
	profiles repo.ProfileReader
	policies repo.PolicyReader
}

func NewCurrentProfile(p repo.ProfileReader, policies repo.PolicyReader) *CurrentProfile {
	return &CurrentProfile{p, policies}
}

func (s *CurrentProfile) Current(ctx context.Context, id uuid.UUID) (spec.ProfileView, error) {
	p, err := s.profiles.GetProfile(ctx, id)
	if err != nil {
		return spec.ProfileView{}, ecode.Wrap("Current", "", err)
	}
	// 应用清单不包含点分资源。运维入口还要求全局数据范围。
	for _, target := range [][2]string{{"crm.events", "read"}, {"crm.tasks", "read"}, {"crm.tasks", "manage"}} {
		policy, err := s.policies.GetPolicy(ctx, spec.PolicyQuery{UserID: id, Object: target[0], Action: target[1]})
		if err != nil {
			return spec.ProfileView{}, ecode.Wrap("Current", "", err)
		}
		if policy.Allowed && slices.Contains(policy.Scopes, "all") {
			p.Permissions = append(p.Permissions, target[0]+"#"+target[1])
		}
	}
	return p, nil
}
