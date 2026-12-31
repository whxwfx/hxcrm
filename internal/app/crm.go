package app

import (
	"strings"

	"go.uber.org/fx"

	"github.com/whxwfx/hxgoai-scaffold/config"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/public"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo/persistent/store"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo/webapi"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

func provideCRM() fx.Option {
	return fx.Provide(
		fx.Annotate(func(cfg *config.Config) (*webapi.IAM, error) {
			x := cfg.IAM
			return webapi.NewIAM(webapi.IAMOptions{BaseURL: x.BaseURL, ServiceID: x.ServiceID, ServiceSecret: x.ServiceSecret,
				Application: x.Application, Audience: x.Audience, TokenIssuer: x.TokenIssuer, ClientID: x.ClientID, ClientSecret: x.ClientSecret, RedirectURI: x.RedirectURI})
		}, fx.As(new(repo.SessionReader)), fx.As(new(repo.PolicyReader)), fx.As(new(repo.UserStatusReader)), fx.As(new(repo.AppSessions)), fx.As(new(repo.ProfileReader))),
		usecase.NewCurrentProfile,
		func(cfg *config.Config, s repo.AppSessions) *public.SSOAPI {
			x := cfg.IAM
			return &public.SSOAPI{Origin: strings.TrimSuffix(x.RedirectURI, "/api/v1/sso/callback"), Sessions: usecase.NewSSO(s, x.LoginURL, x.ClientID, x.RedirectURI)}
		},
		fx.Annotate(store.NewResponsibilityReader, fx.As(new(repo.ResponsibilityReader))),
		fx.Annotate(store.NewResponsibilityWriter, fx.As(new(repo.ResponsibilityWriter))),
		usecase.NewAccess, usecase.NewResponsibilityLookup, usecase.NewResponsibilityManagement, usecase.NewReceipt,
	)
}
