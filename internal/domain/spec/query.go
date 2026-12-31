package spec

import (
	"encoding/json"
	"fmt"
)

const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
	MaxPage         = 10000
)

// PageQuery 通用分页查询参数。
type PageQuery struct {
	Page     int    `form:"page" json:"page"`
	PageSize int    `form:"pageSize" json:"pageSize"`
	SortBy   string `form:"sortBy" json:"sortBy,omitempty"`
	Order    string `form:"order" json:"order,omitempty"`
}

// NewPageQuery 创建分页查询。
func NewPageQuery(page, pageSize int) *PageQuery {
	q := &PageQuery{
		Page:     page,
		PageSize: pageSize,
	}
	q.Sanitize()
	return q
}

// Sanitize 修正分页参数。
func (q *PageQuery) Sanitize() {
	if q == nil {
		return
	}

	if q.Page < 1 {
		q.Page = DefaultPage
	}
	if q.Page > MaxPage {
		q.Page = MaxPage
	}

	if q.PageSize < 1 {
		q.PageSize = DefaultPageSize
	}
	if q.PageSize > MaxPageSize {
		q.PageSize = MaxPageSize
	}
}

// Validate 验证分页参数。
func (q *PageQuery) Validate() error {
	if q == nil {
		return ErrInvalidPageQuery
	}

	if q.Page < 1 || q.Page > MaxPage {
		return fmt.Errorf("%w: page must be between 1 and %d", ErrInvalidPageQuery, MaxPage)
	}

	if q.PageSize < 1 || q.PageSize > MaxPageSize {
		return fmt.Errorf("%w: page size must be between 1 and %d", ErrInvalidPageQuery, MaxPageSize)
	}

	return nil
}

// GetLimit 获取查询限制数量。
func (q *PageQuery) GetLimit() int {
	if q == nil || q.PageSize < 1 {
		return DefaultPageSize
	}
	if q.PageSize > MaxPageSize {
		return MaxPageSize
	}
	return q.PageSize
}

// GetOffset 获取查询偏移量。
func (q *PageQuery) GetOffset() int {
	if q == nil || q.Page < 1 || q.PageSize < 1 {
		return 0
	}

	return (q.Page - 1) * q.PageSize
}

// GetHash 获取分页参数哈希。
func (q *PageQuery) GetHash() string {
	if q == nil {
		return fmt.Sprintf("page:%d-size:%d", DefaultPage, DefaultPageSize)
	}

	return fmt.Sprintf("page:%d-size:%d", q.Page, q.PageSize)
}

// String 返回字符串表示。
func (q *PageQuery) String() string {
	if q == nil {
		return "null"
	}

	b, err := json.Marshal(q)
	if err != nil {
		return fmt.Sprintf("error marshaling PageQuery: %v", err)
	}

	return string(b)
}
