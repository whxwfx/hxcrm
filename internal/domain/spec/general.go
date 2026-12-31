package spec

import (
	"errors"
)

var (
	ErrInvalidPageQuery = errors.New("invalid page query")
)

// ListResult 通用列表结果。
type ListResult[T any] struct {
	Items []T   `json:"items"`
	Total int64 `json:"total"`
}

// Result 通用分页结果。
type Result[T any] struct {
	*ListResult[T]
	Page      int  `json:"page"`
	PageSize  int  `json:"pageSize"`
	IsHasMore bool `json:"isHasMore"`
	IsHasPrev bool `json:"isHasPrev"`
}

// NewListResult 创建列表结果。
func NewListResult[T any](items []T, total int64) ListResult[T] {
	if items == nil {
		items = make([]T, 0)
	}

	return ListResult[T]{
		Items: items,
		Total: total,
	}
}

// Paginate 创建分页结果。
func Paginate[T any](list *ListResult[T], query *PageQuery) *Result[T] {
	if list == nil {
		list = &ListResult[T]{}
	}

	if list.Items == nil {
		list.Items = make([]T, 0)
	}

	if list.Total < 0 {
		list.Total = 0
	}

	page := DefaultPage
	pageSize := DefaultPageSize

	if query != nil {
		q := *query
		q.Sanitize()
		page = q.Page
		pageSize = q.PageSize
	}

	offset := int64(page-1) * int64(pageSize)
	hasMore := offset+int64(len(list.Items)) < list.Total

	return &Result[T]{
		ListResult: list,
		Page:       page,
		PageSize:   pageSize,
		IsHasMore:  hasMore,
		IsHasPrev:  page > 1,
	}
}

// BatchResultView 批量操作结果。
type BatchResultView struct {
	Total        int64         `json:"total"`
	Succeeded    []string      `json:"succeeded"`
	Failed       []*FailedItem `json:"failed"`
	SuccessCount int           `json:"successCount"`
	ErrorCount   int           `json:"errorCount"`
}

// FailedItem 单个失败项。
type FailedItem struct {
	ID     string `json:"id"`
	Reason string `json:"reason,omitempty"`
}

// NewBatchResult 创建批量操作结果。
func NewBatchResult(succeeded []string, failed []*FailedItem) *BatchResultView {
	if succeeded == nil {
		succeeded = make([]string, 0)
	}

	if failed == nil {
		failed = make([]*FailedItem, 0)
	}

	// 过滤 nil 失败项，确保统计数据一致。
	validFailed := make([]*FailedItem, 0, len(failed))
	for _, item := range failed {
		if item != nil {
			validFailed = append(validFailed, item)
		}
	}

	return &BatchResultView{
		Total:        int64(len(succeeded) + len(validFailed)),
		Succeeded:    succeeded,
		Failed:       validFailed,
		SuccessCount: len(succeeded),
		ErrorCount:   len(validFailed),
	}
}
