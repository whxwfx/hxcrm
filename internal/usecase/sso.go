package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/service"
)

type SSO interface {
	Start() (spec.LoginView, error)
	Complete(context.Context, string, string, string) (spec.AppTokensView, error)
	Refresh(context.Context, string) (spec.AppTokensView, error)
	Logout(context.Context, string, string) error
}

func NewSSO(s repo.AppSessions, loginURL, clientID, redirect string) SSO {
	return service.NewSSO(s, loginURL, clientID, redirect)
}

type CurrentProfile interface {
	Current(context.Context, uuid.UUID) (spec.ProfileView, error)
}

func NewCurrentProfile(p repo.ProfileReader, policies repo.PolicyReader) CurrentProfile {
	return service.NewCurrentProfile(p, policies)
}
