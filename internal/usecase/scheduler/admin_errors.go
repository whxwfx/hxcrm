package scheduler

import (
	"errors"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	pkgtask "github.com/whxwfx/hxgoai-scaffold/pkg/task"
)

func mapSchedulerErr(err error, fallback int) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, pkgtask.ErrTaskExists):
		return ecode.WrapCode("mapSchedulerErr", ecode.ErrCodeTaskAlreadyExists, "", err)
	case errors.Is(err, pkgtask.ErrTaskNotFound):
		return ecode.WrapCode("mapSchedulerErr", ecode.ErrCodeTaskNotFound, "", err)
	case errors.Is(err, pkgtask.ErrSchedule):
		return ecode.WrapCode("mapSchedulerErr", ecode.ErrCodeTaskScheduleInvalid, "", err)
	default:
		return ecode.WrapCode("mapSchedulerErr", ecode.Code(fallback), "", err)
	}
}
