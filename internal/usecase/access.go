package usecase

import (
	"context"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/service"
)

type Access interface {
	Authorize(ctx context.Context, token string, meta spec.ClientMeta, object, action string) (spec.AccessScope, error)
}

func NewAccess(sessions repo.SessionReader, policies repo.PolicyReader) Access {
	return service.NewAccess(sessions, policies)
}
