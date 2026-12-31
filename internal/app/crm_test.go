package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"go.uber.org/fx"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/whxwfx/hxgoai-scaffold/config"
	"github.com/whxwfx/hxgoai-scaffold/internal/app/migrates"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi"
	v1 "github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo/persistent/store"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
	"github.com/whxwfx/hxgoai-scaffold/pkg/httpserver"
)

func TestCRMGraph(t *testing.T) {
	if err := fx.ValidateApp(fx.NopLogger, fxModules(t.Context(), &config.Config{}, &Container{})); err != nil {
		t.Fatal(err)
	}
}

type testIAM struct {
	a, b, admin, other, org uuid.UUID
	disabled                atomic.Bool
}

func newTestIAM() *testIAM {
	return &testIAM{a: uuid.New(), b: uuid.New(), admin: uuid.New(), other: uuid.New(), org: uuid.New()}
}

func (iam *testIAM) GetSession(_ context.Context, token string, _ spec.ClientMeta) (spec.SessionView, error) {
	id := map[string]uuid.UUID{"a": iam.a, "b": iam.b, "admin": iam.admin, "other": iam.other, "weak": iam.admin, "restricted": iam.admin, "degraded": iam.admin}[token]
	v := spec.SessionView{UserID: id, SessionID: uuid.New(), Active: id != uuid.Nil && (id != iam.a || !iam.disabled.Load()), StrongAuthAt: time.Now().Add(-time.Minute), SameNetwork: token != "weak", Degraded: token == "degraded"}
	if token == "restricted" {
		v.Restricted = "reset"
	}
	return v, nil
}

func (iam *testIAM) GetPolicy(_ context.Context, q spec.PolicyQuery) (spec.PolicyView, error) {
	if q.UserID == iam.admin {
		return spec.PolicyView{Allowed: true, Scopes: []string{"org_tree"}, OrgIDs: []uuid.UUID{iam.org}}, nil
	}
	if q.UserID == iam.other {
		return spec.PolicyView{Allowed: true, Scopes: []string{"org"}, OrgIDs: []uuid.UUID{iam.other}}, nil
	}
	return spec.PolicyView{Allowed: true, Scopes: []string{"self"}}, nil
}

func (iam *testIAM) GetProfile(_ context.Context, id uuid.UUID) (spec.ProfileView, error) {
	return spec.ProfileView{Application: "crm", DisplayName: id.String(), Permissions: []string{}}, nil
}

func (iam *testIAM) IsActive(_ context.Context, id uuid.UUID) (bool, error) {
	if id == iam.other {
		return false, ecode.E("iam", ecode.ErrCodeIAMUnavailable, "", nil)
	}
	return id == iam.admin || id == iam.b || (id == iam.a && !iam.disabled.Load()), nil
}

func crmRouter(iam *testIAM, db *gorm.DB) http.Handler {
	engine := gin.New()
	engine.Use(httpserver.RequestID)
	writer := store.NewResponsibilityWriter(db)
	ctrl := v1.New(nil, nil, nil, usecase.NewAccess(iam, iam), usecase.NewResponsibilityLookup(store.NewResponsibilityReader(db)), usecase.NewResponsibilityManagement(writer, iam), usecase.NewReceipt(writer), nil, nil, nil, nil, nil, nil, nil, nil, nil, usecase.NewCurrentProfile(iam, iam), nil)
	restapi.NewRouter(engine, ctrl)
	return engine
}

func crmCall(h http.Handler, token, path, body string) *httptest.ResponseRecorder {
	method := http.MethodGet
	if body != "" {
		method = http.MethodPost
	}
	r := httptest.NewRequest(method, "/api/v1/"+path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	r.Header.Set("X-Request-ID", "crm-request")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func crmRequest(t *testing.T, h http.Handler, token, path, body string, status int) json.RawMessage {
	t.Helper()
	rec := crmCall(h, token, path, body)
	var result response.Response[json.RawMessage]
	if rec.Code != status || json.Unmarshal(rec.Body.Bytes(), &result) != nil || (result.Code == 200) != (status == 200) {
		t.Fatalf("%s %s: want %d got %d %s", token, path, status, rec.Code, rec.Body.String())
	}
	return result.Data
}

const records = "crm/responsibilities"

func TestCRMGates(t *testing.T) {
	iam := newTestIAM()
	h := crmRouter(iam, nil)
	for _, path := range []string{"crm/me", records, "events/health", "tasks"} {
		crmRequest(t, h, "", path, "", 401)
	}
	crmRequest(t, h, "restricted", "crm/me", "", 403)
	crmRequest(t, h, "degraded", "crm/me", "", 503)
	crmRequest(t, h, "a", "tasks", "", 403)
	crmRequest(t, h, "weak", records, "{}", 403)
	crmRequest(t, h, "a", records, "{}", 403)
	crmRequest(t, h, "admin", records, "{\"actorID\":\"forged\"}", 400)
	crmRequest(t, h, "admin", records+"?pageSize=101", "", 400)
	crmRequest(t, h, "admin", records+"?status=invalid", "", 400)
	crmRequest(t, h, "admin", records+"/release-inactive", fmt.Sprintf(`{"ownerID":%q}`, iam.a), 412)
	crmRequest(t, h, "admin", records+"/release-inactive", fmt.Sprintf(`{"ownerID":%q}`, iam.other), 503)
	crmRequest(t, h, "a", "crm/me", "", 200)
	iam.disabled.Store(true)
	crmRequest(t, h, "a", "crm/me", "", 401)
}

// 在独立 schema 上运行实际迁移，不复用其他测试或现有应用的数据。
func crmTestDB(t *testing.T, existingUsers bool) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("IAM_TEST_DSN")
	if dsn == "" {
		if os.Getenv("IAM_TEST_REQUIRE_DB") != "" {
			t.Fatal("IAM_TEST_DSN missing")
		}
		t.Skip("set IAM_TEST_DSN to run PostgreSQL integration tests")
	}
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := "crm_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	cfg.RuntimeParams["search_path"] = schema
	cfg.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	pool := stdlib.OpenDB(*cfg)
	t.Cleanup(func() { pool.Close() })
	if _, err := pool.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Error(err)
		}
	})
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: pool}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("MIGRATIONS_DIR", "")
	if existingUsers {
		if err := db.Exec("CREATE TABLE users (id uuid PRIMARY KEY)").Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := migrates.Migrate(db); err != nil {
		t.Fatal(err)
	}
	if applied, _, err := migrates.Apply(db); err != nil || len(applied) != 0 {
		t.Fatalf("replay %v: %v", applied, err)
	}
	return db
}

func TestCRMHandOverPostgres(t *testing.T) {
	db := crmTestDB(t, false)
	iam := newTestIAM()
	h := crmRouter(iam, db)
	call := func(token, path, body string, status int) json.RawMessage {
		t.Helper()
		return crmRequest(t, h, token, path, body, status)
	}
	list := func(token, filter string, total int64) []response.Responsibility {
		t.Helper()
		var page response.ListPage[response.Responsibility]
		if err := json.Unmarshal(call(token, records+filter, "", 200), &page); err != nil || page.Total != total || int64(len(page.Items)) != total {
			t.Fatalf("list %v: %+v", err, page)
		}
		return page.Items
	}
	register := func(org uuid.UUID) string {
		return fmt.Sprintf(`{"resourceType":"contract","resourceID":%q,"orgID":%q,"ownerID":%q}`, uuid.New(), org, iam.a)
	}
	body := register(iam.org)
	var row response.ResponsibilityID
	if err := json.Unmarshal(call("admin", records, body, 200), &row); err != nil {
		t.Fatal(err)
	}
	call("admin", records, body, 409)
	call("other", records, register(iam.other), 200)
	list("a", "", 2)
	list("admin", "?ownerID="+iam.a.String(), 1)
	list("b", "", 0)
	path := records + "/" + row.ID.String()
	call("other", path+"/history", "", 404)
	iam.disabled.Store(true)
	call("a", records, "", 401)
	call("admin", records, register(iam.org), 412)
	for _, expected := range []string{`{"count":1}`, `{"count":0}`} {
		got := call("admin", records+"/release-inactive", fmt.Sprintf(`{"ownerID":%q}`, iam.a), 200)
		if string(got) != expected {
			t.Fatalf("release: %s", got)
		}
	}
	list("other", "?status=assigned", 1)
	pooled := list("admin", "?status=unassigned", 1)[0]
	if pooled.OwnerID != nil || pooled.Version != 2 {
		t.Fatalf("pool %+v", pooled)
	}
	transfer := func(org uuid.UUID) string { return fmt.Sprintf(`{"version":2,"orgID":%q,"ownerID":%q}`, org, iam.b) }
	call("admin", path+"/transfer", transfer(iam.other), 403)
	call("other", path+"/transfer", transfer(iam.other), 409)
	call("admin", path+"/transfer", transfer(iam.org), 200)
	call("admin", path+"/transfer", transfer(iam.org), 409)
	list("b", "?status=pending", 1)
	call("admin", path+"/accept", `{"version":3}`, 409)
	statuses := make(chan int, 2)
	for range 2 {
		go func() { statuses <- crmCall(h, "b", path+"/accept", `{"version":3}`).Code }()
	}
	first, second := <-statuses, <-statuses
	if !(first == 200 && second == 409 || first == 409 && second == 200) {
		t.Fatalf("concurrent receipts: %d %d", first, second)
	}
	assigned := list("b", "?status=assigned", 1)[0]
	if assigned.CreatedBy != iam.admin || assigned.Version != 4 || assigned.OwnerID == nil || *assigned.OwnerID != iam.b {
		t.Fatalf("receipt %+v", assigned)
	}
	var history response.ListPage[response.ResponsibilityChange]
	if err := json.Unmarshal(call("admin", path+"/history", "", 200), &history); err != nil || history.Total != 4 {
		t.Fatalf("history %v %+v", err, history)
	}
	for i, action := range []string{"accept", "transfer", "release", "register"} {
		v := history.Items[i]
		if v.Action != action || v.RequestID != "crm-request" || v.Version != int64(4-i) {
			t.Fatalf("history %+v", v)
		}
	}
	if history.Items[0].ActorID != iam.b || *history.Items[3].OwnerID != iam.a {
		t.Fatal("lost original owner or receipt author")
	}
	// 审计插入失败必须回滚整个业务变更。
	writer := store.NewResponsibilityWriter(db)
	_, err := writer.ClearOwner(t.Context(), spec.AccessScope{ActorID: iam.admin, All: true, RequestID: strings.Repeat("x", 65)}, iam.b)
	if err == nil {
		t.Fatal("invalid audit unexpectedly succeeded")
	}
	list("b", "?status=assigned", 1)
	cooperation := fmt.Sprintf(`{"resourceType":"cooperation","resourceID":%q,"orgID":%q,"ownerID":%q}`, uuid.New(), iam.org, iam.b)
	call("admin", records, cooperation, 200)
	call("admin", records, cooperation, 409)
}

func TestCRMLegacyUsersPostgres(t *testing.T) {
	db := crmTestDB(t, true)
	for _, table := range []string{"catalog_entries", "scheduled_tasks", "crm_responsibilities", "crm_responsibility_changes"} {
		if !db.Migrator().HasTable(table) {
			t.Fatalf("missing %s", table)
		}
	}
}

// 原始登记人也是负责人。转出后，即使他仍有原部门的权限也无法看见转入部门的资料。
func TestCRMCrossOrgPostgres(t *testing.T) {
	db := crmTestDB(t, false)
	iam := newTestIAM()
	ctx := t.Context()
	manager := usecase.NewResponsibilityManagement(store.NewResponsibilityWriter(db), iam)
	lookup := usecase.NewResponsibilityLookup(store.NewResponsibilityReader(db))
	author := spec.AccessScope{ActorID: iam.a, OrgIDs: []uuid.UUID{iam.org}, RequestID: "register"}
	id, err := manager.Register(ctx, author, spec.RegisterResponsibilityInput{
		ResourceType: "task", ResourceID: uuid.New(), OrgID: iam.org, OwnerID: iam.a,
	})
	if err != nil {
		t.Fatal(err)
	}
	supervisor := spec.AccessScope{ActorID: iam.admin, OrgIDs: []uuid.UUID{iam.org, iam.other}, RequestID: "transfer"}
	if err := manager.Transfer(ctx, supervisor, spec.TransferInput{ID: id, Version: 1, OwnerID: iam.b, OrgID: iam.other}); err != nil {
		t.Fatal(err)
	}
	q := spec.ResponsibilityQuery{PageQuery: *spec.NewPageQuery(1, 10)}
	old, err := lookup.List(ctx, author, q)
	if err != nil || old.Total != 0 {
		t.Fatalf("source department still has access: %v", err)
	}
	if _, err := lookup.History(ctx, author, id, q.PageQuery); ecode.CodeOf(err) != ecode.ErrCodeNotFound {
		t.Fatal("source department can see history")
	}
	dest := spec.AccessScope{ActorID: iam.b, OrgIDs: []uuid.UUID{iam.other}, RequestID: "accept"}
	if err := usecase.NewReceipt(store.NewResponsibilityWriter(db)).Accept(ctx, dest, id, 2); err != nil {
		t.Fatal(err)
	}
	visible, err := lookup.History(ctx, dest, id, q.PageQuery)
	if err != nil || visible.Total != 2 {
		t.Fatalf("unexpected destination history: %v %+v", err, visible)
	}
	rows, err := lookup.List(ctx, dest, q)
	if err != nil || len(rows.Items) != 1 || rows.Items[0].CreatedBy != iam.a {
		t.Fatal("author changed during transfer")
	}
}
