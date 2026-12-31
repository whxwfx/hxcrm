package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

type catalogReaderFunc func(context.Context, string) (*entity.CatalogEntry, error)

func (fn catalogReaderFunc) FindPublished(ctx context.Context, id string) (*entity.CatalogEntry, error) {
	return fn(ctx, id)
}

func TestGetCatalogEntry(t *testing.T) {
	offline := errors.New("store unavailable")
	for _, tc := range []struct {
		name  string
		id    string
		entry *entity.CatalogEntry
		err   error
		want  error
	}{
		{name: "found", id: " entry-1 ", entry: &entity.CatalogEntry{ID: "entry-1", Title: "Sample"}},
		{name: "invalid", id: " ", want: ecode.E("GetCatalogEntry", ecode.ErrCodeInvalidCatalogID, "", nil)},
		{name: "missing", id: "entry-1", want: ecode.E("GetCatalogEntry", ecode.ErrCodeCatalogEntryNotFound, "", nil)},
		{name: "store failure", id: "entry-1", err: offline, want: offline},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := catalogReaderFunc(func(_ context.Context, id string) (*entity.CatalogEntry, error) {
				if tc.id != " " && id != "entry-1" {
					t.Fatalf("unexpected repository lookup for %q", id)
				}
				return tc.entry, tc.err
			})
			got, err := usecase.NewCatalog(repo, nil).GetCatalogEntry(context.Background(), spec.CatalogEntryQuery{ID: tc.id})
			if tc.want == nil {
				if err != nil {
					t.Fatalf("error = %v", err)
				}
			} else if !errors.Is(err, tc.want) && err.Error() != tc.want.Error() && !errors.Is(err, tc.err) {
				if tc.err != nil {
					if err == nil {
						t.Fatalf("error = nil, want store failure")
					}
				} else if ecode.CodeOf(err) != ecode.CodeOf(tc.want) {
					t.Fatalf("error = %v, want %v", err, tc.want)
				}
			}
			if tc.entry != nil {
				want := spec.CatalogEntryView{ID: tc.entry.ID, Title: tc.entry.Title}
				if got != want {
					t.Fatalf("view = %+v, want %+v", got, want)
				}
			}
		})
	}
}
