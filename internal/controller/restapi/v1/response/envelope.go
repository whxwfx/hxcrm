package response

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/pkg/i18n"
)

// ListPage 是分页响应。
type ListPage[T any] struct {
	Items     []T   `json:"items"`
	Total     int64 `json:"total"`
	Page      int   `json:"page"`
	PageSize  int   `json:"pageSize"`
	IsHasMore bool  `json:"isHasMore"`
	IsHasPrev bool  `json:"isHasPrev"`
}

// MapResult 把分页结果逐项映射成响应 DTO，保留分页元数据。
func MapResult[T any, R any](src *spec.Result[T], mapper func(T) R) *ListPage[R] {
	if src == nil {
		return nil
	}
	items := make([]R, 0)
	total := int64(0)
	if src.ListResult != nil {
		items = make([]R, 0, len(src.Items))
		for _, item := range src.Items {
			items = append(items, mapper(item))
		}
		total = src.Total
	}
	return &ListPage[R]{
		Items:     items,
		Total:     total,
		Page:      src.Page,
		PageSize:  src.PageSize,
		IsHasMore: src.IsHasMore,
		IsHasPrev: src.IsHasPrev,
	}
}

// Response 通用响应结构。
type Response[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data,omitempty"`
}

// NewResponse 创建一个响应并写入 Gin Context。
func NewResponse[T any](c *gin.Context, httpStatus, bizCode int, msg string, data T) {
	if c.Request != nil {
		c.Header("Content-Language", i18n.From(c.Request.Context()))
	}
	c.Set("biz_code", bizCode)
	c.JSON(httpStatus, Response[T]{
		Code:    bizCode,
		Message: msg,
		Data:    data,
	})
}

// SuccessWithData 创建一个 HTTP 200 的成功响应。
func SuccessWithData[T any](c *gin.Context, msg string, data T) {
	NewResponse(c, http.StatusOK, 200, msg, data)
}

// Success 创建一个无 data 的成功响应。
func Success(c *gin.Context, msg string) {
	NewResponse[any](c, http.StatusOK, 200, msg, nil)
}

// FailUnavailable 按 HTTP 503 写出已登记错误的当前语言文案。会话存储、授权和维护门禁失败时使用。
func FailUnavailable(c *gin.Context, err error) {
	if c == nil || err == nil {
		return
	}
	err = ecode.Adopt(handlerOp(c), err)
	_, msg := Note(c, handlerOp(c), err)
	NewResponse[any](c, http.StatusServiceUnavailable, int(ecode.CodeOf(err)), msg, nil)
}

// Fail 登记原始错误并翻译成 HTTP 状态码和文案。控制层不打印。
func Fail(c *gin.Context, err error) {
	if c == nil || err == nil {
		return
	}
	var locked *ecode.Locked
	if errors.As(err, &locked) {
		if d := int(time.Until(locked.Until).Seconds()) + 1; d > 0 {
			c.Header("Retry-After", strconv.Itoa(d))
		}
	}
	err = ecode.Adopt(handlerOp(c), err)
	status, msg := Note(c, handlerOp(c), err)
	NewResponse[any](c, status, int(ecode.CodeOf(err)), msg, nil)
}

// HandleError 是 Fail 的别名。
func HandleError(c *gin.Context, err error) { Fail(c, err) }

// Note 把错误收成业务错误并交给中间件，返回当前语言的状态码和文案。
func Note(c *gin.Context, op string, err error) (int, string) {
	appErr := ecode.Adopt(op, err)
	if c != nil && appErr != nil {
		c.Set("biz_code", int(ecode.CodeOf(appErr)))
		c.Set("error_op", op)
		_ = c.Error(appErr)
	}
	lang := ""
	if c != nil && c.Request != nil {
		lang = i18n.From(c.Request.Context())
	}
	return ecode.ClientText(appErr, lang)
}

func handlerOp(c *gin.Context) string {
	name := c.HandlerName()
	if i := strings.LastIndex(name, "."); i >= 0 {
		name = name[i+1:]
	}
	if name == "" {
		return "controller"
	}
	return name
}
