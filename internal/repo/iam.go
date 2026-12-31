package repo

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type SessionReader interface {
	GetSession(context.Context, string, spec.ClientMeta) (spec.SessionView, error)
}

type PolicyReader interface {
	GetPolicy(context.Context, spec.PolicyQuery) (spec.PolicyView, error)
}

type UserStatusReader interface {
	IsActive(context.Context, uuid.UUID) (bool, error)
}

type ProfileReader interface {
	GetProfile(context.Context, uuid.UUID) (spec.ProfileView, error)
}

type AppSessions interface {
	Exchange(context.Context, string, string) (spec.AppTokensView, error)
	Refresh(context.Context, string) (spec.AppTokensView, error)
	Logout(context.Context, string, string) error
}
