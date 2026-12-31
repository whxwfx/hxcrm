package ecode

import (
	"fmt"
	"time"
)

// Locked 放在限流错误里。传输层用 errors.As 读取 Until，用来设置 Retry-After。
type Locked struct{ Until time.Time }

func (l *Locked) Error() string {
	return fmt.Sprintf("locked until %s", l.Until.UTC().Format(time.RFC3339))
}
