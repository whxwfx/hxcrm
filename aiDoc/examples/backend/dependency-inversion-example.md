# Go 依赖倒置示例

用「读取已发布的目录条目」演示 controller、usecase、repo 和 app 的连接。

下列独立模块 `example.com/catalogdemo` 代码块是最小可拷贝教学版（标准库 HTTP 与 GORM）。仓库中的 Catalog 切片对照 `internal/domain/entity/catalog.go`、`internal/usecase/service/catalog.go`、`internal/repo/persistent/store/catalog.go` 和 `internal/controller/restapi/v1/public/catalog.go`。项目中的 REST、ecode、Fx 接线以 [AIDOC](../../AIDOC.md) 为准。

用例根包提供接口和构造函数，具体实现独立放在 service 子包。仓储的 GORM 实现在独立子包，选择具体实现的代码在组装层。

## 领域类型与数据契约

### internal/domain/entity/catalog.go

```go
package entity

type CatalogEntry struct {
	ID        string
	Title     string
	Published bool
}
```

### internal/domain/spec/catalog.go

```go
package spec

type CatalogEntryQuery struct {
	ID string
}

type CatalogEntryView struct {
	ID    string
	Title string
}
```

### internal/domain/ecode/catalog.go

```go
package ecode

import "errors"

var (
	ErrInvalidCatalogID     = errors.New("invalid catalog entry ID")
	ErrCatalogEntryNotFound = errors.New("catalog entry not found")
)
```

示例以标准库哨兵表达两种可区分的业务错误。项目实现使用已注册的 `ecode` 及其中英文案。

## 仓储接口与用例

### internal/repo/catalog.go

```go
package repo

import (
	"context"

	"example.com/catalogdemo/internal/domain/entity"
)

type CatalogReader interface {
	// FindPublished 在条目不存在或尚未发布时返回 (nil, nil)。
	FindPublished(ctx context.Context, id string) (*entity.CatalogEntry, error)
}
```

### internal/usecase/catalog.go

```go
package usecase

import (
	"context"
	"example.com/catalogdemo/internal/domain/spec"
	"example.com/catalogdemo/internal/repo"
	"example.com/catalogdemo/internal/usecase/service"
)

type CatalogUseCase interface {
	GetCatalogEntry(ctx context.Context, query spec.CatalogEntryQuery) (spec.CatalogEntryView, error)
}

func NewCatalog(entries repo.CatalogReader) CatalogUseCase {
	return service.NewCatalog(entries)
}
```

### internal/usecase/service/catalog.go

```go
package service

import (
	"context"
	"fmt"
	"strings"

	"example.com/catalogdemo/internal/domain/ecode"
	"example.com/catalogdemo/internal/domain/spec"
	"example.com/catalogdemo/internal/repo"
)

type CatalogService struct {
	repo repo.CatalogReader
}

func NewCatalog(entries repo.CatalogReader) *CatalogService {
	return &CatalogService{repo: entries}
}

func (s *CatalogService) GetCatalogEntry(ctx context.Context, query spec.CatalogEntryQuery) (spec.CatalogEntryView, error) {
	id := strings.TrimSpace(query.ID)
	if id == "" {
		return spec.CatalogEntryView{}, ecode.ErrInvalidCatalogID
	}

	entry, err := s.repo.FindPublished(ctx, id)
	if err != nil {
		return spec.CatalogEntryView{}, fmt.Errorf("get catalog entry: %w", err)
	}
	if entry == nil {
		return spec.CatalogEntryView{}, ecode.ErrCatalogEntryNotFound
	}
	return spec.CatalogEntryView{ID: entry.ID, Title: entry.Title}, nil
}
```

## 存储适配器

### internal/repo/persistent/catalog.go

```go
package persistent

import (
	"context"
	"errors"
	"gorm.io/gorm"

	"example.com/catalogdemo/internal/domain/entity"
)

type CatalogStore struct {
	db *gorm.DB
}

func NewCatalogStore(db *gorm.DB) *CatalogStore {
	return &CatalogStore{db: db}
}

func (s *CatalogStore) FindPublished(ctx context.Context, id string) (*entity.CatalogEntry, error) {
	var entry entity.CatalogEntry
	err := s.db.WithContext(ctx).
		Where(map[string]any{"id": id, "published": true}).
		Take(&entry).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &entry, nil
}
```

Store 将 `gorm.ErrRecordNotFound` 转为约定的缺失结果。实际查询需要已连接的 GORM 实例及对应的 `catalog_entries` 表。

## HTTP 适配与组装

### internal/controller/restapi/v1/request/catalog.go

```go
package request

type CatalogEntry struct {
	ID string
}
```

### internal/controller/restapi/v1/response/catalog.go

```go
package response

type CatalogEntry struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Envelope struct {
	Code    int           `json:"code"`
	Message string        `json:"message"`
	Data    *CatalogEntry `json:"data,omitempty"`
}
```

### internal/controller/restapi/v1/public/base/catalog.go

```go
package base

import (
	"encoding/json"
	"errors"
	"net/http"

	"example.com/catalogdemo/internal/controller/restapi/v1/request"
	"example.com/catalogdemo/internal/controller/restapi/v1/response"
	"example.com/catalogdemo/internal/domain/ecode"
	"example.com/catalogdemo/internal/domain/spec"
	"example.com/catalogdemo/internal/usecase"
)

func NewCatalogHandler(catalog usecase.CatalogUseCase) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req := request.CatalogEntry{ID: r.URL.Query().Get("id")}
		view, err := catalog.GetCatalogEntry(r.Context(), spec.CatalogEntryQuery{ID: req.ID})

		status := http.StatusOK
		body := response.Envelope{Code: 200, Message: "ok"}
		switch {
		case errors.Is(err, ecode.ErrInvalidCatalogID):
			status = http.StatusBadRequest
			body = response.Envelope{Code: 10001, Message: "invalid catalog entry ID"}
		case errors.Is(err, ecode.ErrCatalogEntryNotFound):
			status = http.StatusNotFound
			body = response.Envelope{Code: 10002, Message: "catalog entry not found"}
		case err != nil:
			status = http.StatusInternalServerError
			body = response.Envelope{Code: 10003, Message: "internal error"}
		default:
			body.Data = &response.CatalogEntry{ID: view.ID, Title: view.Title}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(body)
	})
}
```

HTTP 状态与示例业务码分别赋值。项目实现应沿用通用响应、中间件和已注册的错误码。

### internal/app/catalog.go

```go
package app

import (
	"gorm.io/gorm"
	"net/http"

	"example.com/catalogdemo/internal/controller/restapi/v1/public/base"
	"example.com/catalogdemo/internal/repo/persistent"
	"example.com/catalogdemo/internal/usecase"
)

func NewCatalogRouter(db *gorm.DB) http.Handler {
	entries := persistent.NewCatalogStore(db)
	catalog := usecase.NewCatalog(entries)
	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/catalog-entry", base.NewCatalogHandler(catalog))
	return mux
}
```

## 用例隔离测试

### internal/usecase/catalog_test.go

```go
package usecase_test

import (
	"context"
	"errors"
	"testing"

	"example.com/catalogdemo/internal/domain/ecode"
	"example.com/catalogdemo/internal/domain/entity"
	"example.com/catalogdemo/internal/domain/spec"
	"example.com/catalogdemo/internal/usecase"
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
		{name: "invalid", id: " ", want: ecode.ErrInvalidCatalogID},
		{name: "missing", id: "entry-1", want: ecode.ErrCatalogEntryNotFound},
		{name: "store failure", id: "entry-1", err: offline, want: offline},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := catalogReaderFunc(func(_ context.Context, id string) (*entity.CatalogEntry, error) {
				if id != "entry-1" {
					t.Fatalf("unexpected repository lookup for %q", id)
				}
				return tc.entry, tc.err
			})
			got, err := usecase.NewCatalog(repo).GetCatalogEntry(context.Background(), spec.CatalogEntryQuery{ID: tc.id})
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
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
```

替换仓储时，改动集中在组装。可用 `go list -deps ./internal/usecase` 核对依赖图，确认其中没有 controller、持久化子包或 SQL 驱动。
