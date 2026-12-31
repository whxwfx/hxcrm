package authorized

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
)

func badInput(c *gin.Context) {
	response.Fail(c, ecode.E("directory", ecode.ErrCodeInvalidRequest, "", nil))
}

func parsePeriod(c *gin.Context, from string, until *string) (time.Time, *time.Time, bool) {
	start, err := time.Parse(time.DateOnly, from)
	if err != nil {
		badInput(c)
		return time.Time{}, nil, false
	}
	if until == nil {
		return start, nil, true
	}
	end, err := time.Parse(time.DateOnly, *until)
	if err != nil {
		badInput(c)
		return time.Time{}, nil, false
	}
	return start, &end, true
}

func queryDay(c *gin.Context) (*time.Time, bool) {
	if c.Query("on") == "" {
		return nil, true
	}
	day, err := time.Parse(time.DateOnly, c.Query("on"))
	if err != nil {
		badInput(c)
		return nil, false
	}
	return &day, true
}
