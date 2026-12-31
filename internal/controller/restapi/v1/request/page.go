package request

import (
	"errors"
	"strconv"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

// 审计游标窗口与页码分页不是同一组数字：缺省 50，上限 200，非法值回退缺省。
const (
	auditLimitDefault = 50
	auditLimitMax     = 200
)

var errInvalidPage = errors.New("invalid_page")

// PageFromValues 解析 page 与 pageSize。非数字和超过上限的值拒绝。
// 空串、零和负数视为未传，缺省为 1 和 20。
func PageFromValues(pageRaw, sizeRaw string) (spec.PageQuery, error) {
	page, err := optionalInt(pageRaw)
	if err != nil {
		return spec.PageQuery{}, errInvalidPage
	}
	size, err := optionalInt(sizeRaw)
	if err != nil {
		return spec.PageQuery{}, errInvalidPage
	}
	return ApplyPage(page, size)
}

// ApplyPage 把已绑定的页码收成查询。超过 MaxPage 或 MaxPageSize 时拒绝，避免静默改小后仍返回成功。
func ApplyPage(page, size int) (spec.PageQuery, error) {
	if page > spec.MaxPage || size > spec.MaxPageSize {
		return spec.PageQuery{}, errInvalidPage
	}
	return *spec.NewPageQuery(page, size), nil
}

// AuditLimit 保留审计接口现有的 limit 语义。
func AuditLimit(raw string) int {
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 || n > auditLimitMax {
		return auditLimitDefault
	}
	return n
}

func optionalInt(raw string) (int, error) {
	if raw == "" {
		return 0, nil
	}
	return strconv.Atoi(raw)
}
