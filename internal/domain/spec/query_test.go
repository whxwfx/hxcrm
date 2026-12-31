package spec

import "testing"

func TestPageQuerySanitizeValidateAndPaging(t *testing.T) {
	q := NewPageQuery(0, 0)
	if q.Page != DefaultPage || q.PageSize != DefaultPageSize {
		t.Fatalf("defaults = %+v", q)
	}
	q = &PageQuery{Page: MaxPage + 5, PageSize: MaxPageSize + 5}
	q.Sanitize()
	if q.Page != MaxPage || q.PageSize != MaxPageSize {
		t.Fatalf("clamped = %+v", q)
	}
	if err := (*PageQuery)(nil).Validate(); err == nil {
		t.Fatal("nil query accepted")
	}
	if err := (&PageQuery{Page: 1, PageSize: 20}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (&PageQuery{Page: 0, PageSize: 20}).Validate(); err == nil {
		t.Fatal("page 0 accepted")
	}
	if got := (*PageQuery)(nil).GetLimit(); got != DefaultPageSize {
		t.Fatalf("nil limit = %d", got)
	}
	if got := (&PageQuery{Page: 3, PageSize: 10}).GetOffset(); got != 20 {
		t.Fatalf("offset = %d", got)
	}
	if got := (*PageQuery)(nil).GetHash(); got != "page:1-size:20" {
		t.Fatalf("nil hash = %s", got)
	}
	if got := (*PageQuery)(nil).String(); got != "null" {
		t.Fatalf("nil string = %s", got)
	}
}
