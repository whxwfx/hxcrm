package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/fx"
	"gorm.io/gorm"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi"
	v1 "github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
	"github.com/whxwfx/hxgoai-scaffold/pkg/httpserver"
)

type directoryIAM struct{ *testIAM }

func (s directoryIAM) GetPolicy(ctx context.Context, q spec.PolicyQuery) (spec.PolicyView, error) {
	if q.UserID == s.b && q.Object == "crm.directory" && slices.Equal(q.Fields, []string{"id", "name"}) {
		return spec.PolicyView{Allowed: true, Scopes: []string{"self"}}, nil
	}
	if q.UserID == s.b && q.Object == "crm.relationship" && q.Action == "verify" {
		return spec.PolicyView{}, nil
	}
	if q.UserID == s.b && q.Object == "crm.contact" || q.UserID == s.admin && s.disabled.Load() {
		return spec.PolicyView{}, nil
	}
	if q.UserID == s.a || q.UserID == s.b {
		return spec.PolicyView{Allowed: true, Scopes: []string{"org"}, OrgIDs: []uuid.UUID{s.org}}, nil
	}
	return s.testIAM.GetPolicy(ctx, q)
}

type directoryTest struct {
	t      *testing.T
	h      http.Handler
	db     *gorm.DB
	iam    directoryIAM
	worker usecase.ImportWorker
}

func newDirectoryTest(t *testing.T) *directoryTest {
	d := &directoryTest{t: t, db: crmTestDB(t, false), iam: directoryIAM{newTestIAM()}}
	var ctrl v1.V1
	ctrl.Access = usecase.NewAccess(d.iam, d.iam)
	ctrl.Profile = usecase.NewCurrentProfile(d.iam, d.iam)
	graph := fx.New(fx.NopLogger, fx.Supply(d.db), fx.Provide(func() repo.PolicyReader { return d.iam }, func() repo.UserStatusReader { return d.iam }), provideDirectory(), provideRelations(),
		fx.Populate(&ctrl.Directory, &ctrl.People, &ctrl.Imports, &ctrl.Relations, &d.worker))
	if err := graph.Err(); err != nil {
		t.Fatal(err)
	}
	engine := gin.New()
	engine.Use(httpserver.RequestID)
	restapi.NewRouter(engine, &ctrl)
	d.h = engine
	return d
}

func (d *directoryTest) call(actor, method, path string, body any, status int) json.RawMessage {
	d.t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		d.t.Fatal(err)
	}
	req := httptest.NewRequest(method, "/api/v1/crm/"+path, strings.NewReader(string(data)))
	req.Header.Set("Authorization", "Bearer "+actor)
	res := httptest.NewRecorder()
	d.h.ServeHTTP(res, req)
	var result response.Response[json.RawMessage]
	if err := json.Unmarshal(res.Body.Bytes(), &result); err != nil || res.Code != status || (result.Code == 200) != (status == 200) {
		d.t.Fatalf("%s %s %s expected %d, got %d %.300s", actor, method, path, status, res.Code, res.Body.String())
	}
	return result.Data
}

func (d *directoryTest) create(path string, input any) string {
	d.t.Helper()
	var id response.ResourceID
	if err := json.Unmarshal(d.call("admin", "POST", path, input, 200), &id); err != nil || id.ID == uuid.Nil {
		d.t.Fatalf("id: %v", err)
	}
	return id.ID.String()
}

func getResource[T any](d *directoryTest, path string) T {
	d.t.Helper()
	var v T
	if err := json.Unmarshal(d.call("admin", "GET", path, nil, 200), &v); err != nil {
		d.t.Fatal(err)
	}
	return v
}

func (d *directoryTest) business(code, name string) string {
	d.t.Helper()
	return d.create("businesses", gin.H{"orgID": d.iam.org, "name": name, "code": code, "evidence": "人工核验"})
}

func TestDirectoryS10Postgres(t *testing.T) {
	d := newDirectoryTest(t)
	first, second := d.business("store-01", "旧药店"), d.business("store-02", "旧药店")
	d.call("admin", "POST", "businesses", gin.H{"orgID": d.iam.org, "name": "重号", "code": " STORE-01 ", "evidence": "凭据"}, 409)
	d.call("admin", "POST", "businesses", gin.H{"orgID": d.iam.other, "name": "越区", "evidence": "凭据"}, 403)
	path := "businesses/" + first
	d.call("other", "GET", path, nil, 404)
	d.call("admin", "PATCH", path, gin.H{"version": 1, "name": "新药店", "evidence": "变更记录"}, 200)
	d.call("admin", "PATCH", path, gin.H{"version": 1, "name": "并发写入", "evidence": "凭据"}, 409)
	d.create(path+"/qualifications", gin.H{"kind": "经营许可", "number": "TEST-01", "evidence": "登记凭证", "validFrom": "2022-01-01", "validUntil": "2028-01-01"})
	list := getResource[response.ListPage[response.Business]](d, "businesses?search=旧药店&pageSize=1")
	if list.Total != 2 || !list.IsHasMore {
		t.Fatalf("name lookup %+v", list)
	}
	loc := gin.H{"orgID": d.iam.org, "name": "中心店", "address": "合成样本地址"}
	place := d.create("locations", loc)
	d.create("locations", loc)
	ops := "locations/" + place + "/operations"
	open := gin.H{"businessID": first, "startDate": "2020-01-01", "evidence": "租约"}
	op := d.create(ops, open)
	open["businessID"] = second
	open["startDate"] = "2022-01-01"
	d.call("admin", "POST", ops, open, 409)
	d.call("admin", "POST", "operations/"+op+"/end", gin.H{"endDate": "2019-01-01"}, 409)
	d.call("admin", "POST", "operations/"+op+"/end", gin.H{"endDate": "2022-01-01"}, 200)
	d.create(ops, open)
	d.call("admin", "PATCH", path, gin.H{"version": 2, "cancel": true, "evidence": "注销证据"}, 200)
	for day, want := range map[string]string{"2021-12-31": first, "2022-01-01": second} {
		at := getResource[response.LocationView](d, "locations/"+place+"?on="+day)
		if len(at.Operations) != 1 || at.Operations[0].BusinessID.String() != want {
			t.Fatalf("wrong operator on %s", day)
		}
	}
	history := getResource[response.LocationView](d, "locations/"+place)
	if len(history.Operations) != 2 || history.Operations[1].BusinessID.String() != first || *history.Operations[1].EndDate != "2022-01-01" || history.Operations[0].BusinessID.String() != second {
		t.Fatalf("history %+v", history)
	}
	old := getResource[response.BusinessView](d, path)
	if old.Business.Status != "cancelled" || len(old.Revisions) != 3 || old.Revisions[2].Name != "旧药店" || len(old.Qualifications) != 1 || len(old.Operations) != 1 {
		t.Fatalf("business %+v", old)
	}
}

func TestDirectoryPersonPostgres(t *testing.T) {
	d := newDirectoryTest(t)
	first, second := d.business("CO01", "企业甲"), d.business("CO02", "企业乙")
	person := gin.H{"orgID": d.iam.org, "name": "测试联系人", "source": "本人登记"}
	p1, p2 := d.create("people", person), d.create("people", person)
	base := "people/" + p1
	contacts := base + "/contacts"
	phone := gin.H{"channel": "phone", "value": "000-1234", "purpose": "demo", "source": "本人同意", "expiresAt": time.Now().Add(time.Hour)}
	c1 := d.create(contacts, phone)
	d.create("people/"+p2+"/contacts", phone)
	d.call("b", "GET", contacts+"?purpose=demo", nil, 403)
	d.call("other", "GET", contacts+"?purpose=demo", nil, 404)
	d.call("admin", "GET", contacts, nil, 400)
	if len(getResource[[]response.Contact](d, contacts+"?purpose=sales")) != 0 {
		t.Fatal("purpose leak")
	}
	link := gin.H{"businessID": first, "department": "运营", "title": "负责人", "startDate": "2020-01-01", "evidence": "确认"}
	a1 := d.create(base+"/affiliations", link)
	d.call("admin", "POST", base+"/affiliations", link, 409)
	link["businessID"] = second
	a2 := d.create(base+"/affiliations", link)
	d.create("affiliations/"+a2+"/roles", gin.H{"businessLine": "处方", "role": "决策人", "evidence": "访谈"})
	d.call("admin", "POST", "affiliations/"+a1+"/end", gin.H{"endDate": "2022-02-02"}, 200)
	for on, want := range map[string]int{"2022-02-01": 1, "2022-02-02": 0} {
		b := getResource[response.BusinessView](d, "businesses/"+first+"?on="+on)
		if len(b.Affiliations) != want {
			t.Fatal(b)
		}
	}
	if b := getResource[response.BusinessView](d, "businesses/"+second+"?on=2022-02-02"); len(b.Roles) != 1 {
		t.Fatal(b)
	}
	d.call("admin", "GET", contacts+"?purpose=demo&affiliationID="+a1, nil, 404)
	active := getResource[[]response.Contact](d, contacts+"?purpose=demo&affiliationID="+a2)
	if len(active) != 1 || active[0].Value != "000-1234" {
		t.Fatal("unrelated affiliation lost")
	}
	view := getResource[response.PersonView](d, base)
	if len(view.Affiliations) != 2 || len(view.Roles) != 1 || strings.Contains(string(d.call("b", "GET", base, nil, 200)), "000-1234") {
		t.Fatal("bad person view")
	}
	d.call("admin", "PUT", "contacts/"+c1+"/preference", gin.H{"version": 1, "refused": true}, 200)
	d.call("admin", "POST", contacts, phone, 409)
	d.call("admin", "PUT", "contacts/"+c1+"/preference", gin.H{"version": 2, "refused": false}, 409)
	if !getResource[[]response.Contact](d, contacts+"?purpose=demo")[0].Refused || strings.Contains(string(d.call("admin", "GET", contacts+"?purpose=demo", nil, 200)), "000-1234") {
		t.Fatal("refusal ignored")
	}
	if getResource[[]response.Contact](d, "people/"+p2+"/contacts?purpose=demo")[0].Value != "000-1234" {
		t.Fatal("shared phone merged")
	}
	if p1 == p2 {
		t.Fatal("merged people")
	}
}

// 在独立测试 schema 生成规模样本。测量路由到 PostgreSQL 的列表延迟，不计入外部 IAM 网络耗时。
func TestDirectoryListPilotPostgres(t *testing.T) {
	d := newDirectoryTest(t)
	for _, sql := range []string{
		`INSERT INTO crm_businesses(id,org_id,owner_id,name,code,address,phone,phone_locked,address_locked,status,version,created_at,updated_at)
 SELECT gen_random_uuid(),?,?, '模拟主体'||n,'TEST'||n,'','',false,false,'active',1,now(),now() FROM generate_series(1,20000) n`,
		`INSERT INTO crm_people(id,org_id,owner_id,name,source,created_at)
 SELECT gen_random_uuid(),?,?, '模拟人员'||n,'合成样本',now() FROM generate_series(1,5) n`,
	} {
		if err := d.db.Exec(sql, d.iam.org, d.iam.admin).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := d.db.Exec(`INSERT INTO crm_affiliations(id,person_id,business_id,department,title,start_date,evidence,actor_id,created_at)
 SELECT gen_random_uuid(),p.id,b.id,'运营','专员','2020-01-01','合成样本',b.owner_id,now() FROM crm_businesses b CROSS JOIN crm_people p`).Error; err != nil {
		t.Fatal(err)
	}
	type sample struct {
		elapsed time.Duration
		ok      bool
	}
	results := make(chan sample, 100)
	for range 10 {
		go func() {
			for range 10 {
				start := time.Now()
				r := crmCall(d.h, "admin", "crm/businesses?pageSize=20", "")
				var page response.Response[response.ListPage[response.Business]]
				ok := r.Code == 200 && json.Unmarshal(r.Body.Bytes(), &page) == nil && page.Data.Total == 20000 && len(page.Data.Items) == 20
				results <- sample{time.Since(start), ok}
			}
		}()
	}
	timings := make([]time.Duration, 0, 100)
	for range 100 {
		v := <-results
		if !v.ok {
			t.Error("unexpected list response")
		}
		timings = append(timings, v.elapsed)
	}
	slices.Sort(timings)
	t.Logf("20k businesses, 100k affiliations, 10 concurrent readers: P95=%s", timings[94])
}
