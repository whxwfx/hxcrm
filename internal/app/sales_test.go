package app

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/fx"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi"
	v1 "github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo/persistent/store"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo/webapi"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
	"github.com/whxwfx/hxgoai-scaffold/pkg/httpserver"
)

type salesIAM struct{ directoryIAM }

func (i salesIAM) GetPolicy(ctx context.Context, q spec.PolicyQuery) (spec.PolicyView, error) {
	if q.UserID == i.admin {
		return i.testIAM.GetPolicy(ctx, q)
	}
	if q.Object == "crm.import" && q.UserID == i.b && q.Action == "read" {
		return spec.PolicyView{}, nil
	}
	if q.Object == "crm.assistant" && q.UserID == i.a && q.Action == "use_relationship" {
		return spec.PolicyView{Allowed: true, Scopes: []string{"self"}}, nil
	}
	if q.Object == "crm.communication" && q.UserID == i.a && (q.Action == "export" || q.Action == "review") {
		return spec.PolicyView{}, nil
	}
	if q.Object == "crm.assistant" && q.UserID == i.b && q.Action == "use_contract" {
		return spec.PolicyView{}, nil
	}
	if q.Object == "crm.intelligence" && q.UserID == i.b && (q.Action == "publish" || q.Action == "configure") {
		return spec.PolicyView{}, nil
	}
	if q.Object == "crm.commerce" && q.UserID == i.b {
		return spec.PolicyView{Allowed: true, Scopes: []string{"self"}}, nil
	}
	if q.Object == "crm.sales" && (q.UserID == i.a || q.UserID == i.b) {
		if q.Action == "allocate" || q.Action == "certify" {
			return spec.PolicyView{}, nil
		}
		return spec.PolicyView{Allowed: true, Scopes: []string{"self"}}, nil
	}
	return i.directoryIAM.GetPolicy(ctx, q)
}

type salesTest struct {
	*directoryTest
	reminders usecase.ReminderWorker
	pilot     usecase.PilotWorker
}

func newSalesTest(t *testing.T) *salesTest { return salesTestWithModel(t, nil) }
func salesTestWithModel(t *testing.T, model repo.AssistantModel) *salesTest {
	return salesTestWithBridge(t, model, &webapi.ChannelBridge{})
}
func salesTestWithBridge(t *testing.T, model repo.AssistantModel, bridge repo.ChannelBridge) *salesTest {
	if model == nil {
		model = webapi.NewHXGoAI("", "", "", 0, 0, 0)
	}
	d := &salesTest{directoryTest: &directoryTest{t: t, db: crmTestDB(t, false), iam: directoryIAM{newTestIAM()}}}
	iam := salesIAM{d.iam}
	writer := store.NewResponsibilityWriter(d.db)
	ctrl := v1.V1{Access: usecase.NewAccess(iam, iam), Lookup: nil}
	graph := fx.New(fx.NopLogger, fx.Supply(d.db), fx.Provide(func() repo.PolicyReader { return iam }, func() repo.UserStatusReader { return iam }), provideSales(), provideCommerce(), provideIntelligence(), fx.Provide(func() repo.AssistantModel { return model }), provideAssistant(), fx.Provide(func() repo.ChannelBridge { return bridge }), providePilot(), provideRelations(), provideDirectory(), fx.Populate(&ctrl.Directory, &ctrl.People, &ctrl.Imports, &ctrl.Sales, &ctrl.Commerce, &ctrl.Intelligence, &ctrl.Assistant, &ctrl.Pilot, &d.pilot, &ctrl.Relations, &d.worker, &d.reminders))
	if err := graph.Err(); err != nil {
		t.Fatal(err)
	}
	full := v1.New(nil, nil, nil, ctrl.Access, usecase.NewResponsibilityLookup(store.NewResponsibilityReader(d.db)), usecase.NewResponsibilityManagement(writer, iam), usecase.NewReceipt(writer), ctrl.Directory, ctrl.People, ctrl.Imports, ctrl.Relations, ctrl.Sales, ctrl.Commerce, ctrl.Intelligence, ctrl.Assistant, ctrl.Pilot, usecase.NewCurrentProfile(iam, iam), nil)
	engine := gin.New()
	engine.Use(httpserver.RequestID)
	restapi.NewRouter(engine, full)
	d.h = engine
	return d
}
func (d *salesTest) line(name string) string {
	d.t.Helper()
	return d.create("sales-lines", gin.H{"orgID": d.iam.org, "name": name, "sources": []string{"名单", "拜访"}})
}
func (d *salesTest) add(actor, path string, in gin.H) string {
	d.t.Helper()
	var v response.ResourceID
	if err := json.Unmarshal(d.call(actor, "POST", path, in, 200), &v); err != nil || v.ID == uuid.Nil {
		d.t.Fatal(path, err)
	}
	return v.ID.String()
}
func salesRead[T any](d *salesTest, actor, path string) T {
	d.t.Helper()
	var v T
	if err := json.Unmarshal(d.call(actor, "GET", path, nil, 200), &v); err != nil {
		d.t.Fatal(err)
	}
	return v
}
func (d *salesTest) opp(actor, business, line string) string {
	d.t.Helper()
	return d.add(actor, "opportunities", gin.H{"businessID": business, "lineID": line, "needs": "新店接入", "decisionChain": "店长确认", "nextStep": "演示"})
}
func (d *salesTest) transfer(r uuid.UUID, v int, owner uuid.UUID) {
	d.t.Helper()
	d.call("admin", "POST", "responsibilities/"+r.String()+"/transfer", gin.H{"version": v, "orgID": d.iam.org, "ownerID": owner}, 200)
	d.call("b", "POST", "responsibilities/"+r.String()+"/accept", gin.H{"version": v + 1}, 200)
}

func TestSalesS03ConversionPostgres(t *testing.T) {
	d := newSalesTest(t)
	line := d.line("处方")
	batch := d.preview(d.source(), []gin.H{{"名称": "益民药店", "代码": "S-31"}})
	d.commit(batch)
	row := salesRead[response.ListPage[response.ImportRow]](d, "admin", batch+"/rows").Items[0]
	in := gin.H{"businessID": row.BusinessID, "lineID": line, "source": "名单", "batchID": strings.TrimPrefix(batch, "imports/"), "rowNo": 1}
	d.call("b", "POST", "leads", in, 403)
	lead := "leads/" + d.create("leads", in)
	d.call("admin", "POST", "leads", in, 409)
	d.call("other", "GET", lead, nil, 404)
	d.call("a", "POST", lead+"/actions", gin.H{"version": 1, "action": "claim"}, 200)
	d.call("b", "GET", lead, nil, 404)
	d.call("a", "POST", lead+"/actions", gin.H{"version": 2, "action": "assess", "note": "有意向"}, 200)
	convert := gin.H{"version": 3, "needs": "医保接入", "nextStep": "拜访", "decisionChain": "负责人审议"}
	data, _ := json.Marshal(convert)
	results := make(chan string, 2)
	for range 2 {
		go func() {
			r := crmCall(d.h, "a", "crm/"+lead+"/convert", string(data))
			var res response.Response[response.ResourceID]
			if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &res) != nil {
				results <- r.Body.String()
				return
			}
			results <- res.Data.ID.String()
		}()
	}
	first, second := <-results, <-results
	if _, err := uuid.Parse(first); err != nil || first != second || d.add("a", lead+"/convert", convert) != first {
		t.Fatal(first, second)
	}
	l := salesRead[response.LeadView](d, "a", lead)
	if l.Lead.State != "converted" || l.OpportunityID == nil || l.OpportunityID.String() != first || *l.Lead.RowNo != 1 || len(l.History) != 4 {
		t.Fatal(l)
	}
	if impact := salesRead[response.RollbackView](d, "admin", batch+"/rollback-impact"); impact.Blocked != 1 {
		t.Fatal(impact)
	}
	if list := salesRead[response.ListPage[response.Opportunity]](d, "admin", "opportunities"); list.Total != 1 || list.Items[0].OwnerID == nil || *list.Items[0].OwnerID != d.iam.a {
		t.Fatal(list)
	}
	if v := salesRead[response.ListPage[response.Customer]](d, "admin", "customers"); v.Total != 0 {
		t.Fatal(v)
	}
}

func TestSalesS04OpportunitiesPostgres(t *testing.T) {
	d := newSalesTest(t)
	biz := d.business("S-41", "双业务")
	first, second := d.line("处方"), d.line("长护险")
	p := "opportunities/" + d.opp("a", biz, first)
	other := "opportunities/" + d.opp("b", biz, second)
	d.call("a", "POST", "opportunities", gin.H{"businessID": biz, "lineID": first, "needs": "重复", "nextStep": "上门"}, 409)
	d.call("b", "GET", p, nil, 404)
	d.call("admin", "POST", p+"/actions", gin.H{"version": 1, "action": "lose", "note": "非协作者"}, 403)
	d.call("a", "POST", p+"/actions", gin.H{"version": 1, "action": "pause", "note": "政策调整"}, 400)
	d.call("a", "POST", p+"/actions", gin.H{"version": 1, "action": "pause", "note": "政策调整", "reviewAt": time.Now().Add(time.Hour)}, 200)
	d.call("b", "POST", other+"/actions", gin.H{"version": 1, "action": "advance", "stage": "demo", "nextStep": "谈判"}, 200)
	if v := salesRead[response.ListPage[response.Opportunity]](d, "admin", "opportunities?state=paused&lineID="+first); v.Total != 1 || v.Items[0].ReviewAt == nil {
		t.Fatal(v)
	}
	if v := salesRead[response.OpportunityView](d, "b", other); v.Opportunity.Stage != "demo" || v.Opportunity.State != "active" {
		t.Fatal(v)
	}
	d.call("a", "POST", p+"/actions", gin.H{"version": 2, "action": "resume", "nextStep": "复访"}, 200)
	d.call("a", "POST", p+"/actions", gin.H{"version": 3, "action": "forecast", "amountCents": 530000, "probability": 75, "expectedAt": time.Now().Add(time.Hour)}, 200)
	d.call("a", "POST", p+"/actions", gin.H{"version": 4, "action": "advance", "stage": "signing", "nextStep": "签约"}, 400)
	d.call("a", "POST", p+"/actions", gin.H{"version": 4, "action": "advance", "stage": "signing", "nextStep": "签约", "note": "已完成演示和谈判"}, 200)
	win := gin.H{"version": 5, "conditions": "符合验收约定", "evidence": "签署凭证-1"}
	d.call("a", "POST", p+"/win", win, 403)
	d.call("admin", "POST", p+"/win", win, 200)
	if v := salesRead[response.OpportunityView](d, "a", p); v.Opportunity.State != "won" || v.Opportunity.AmountCents != 530000 || len(v.History) != 6 {
		t.Fatal(v)
	}
	if v := salesRead[response.ListPage[response.Customer]](d, "admin", "customers"); v.Total != 0 {
		t.Fatal(v)
	}
	d.call("b", "POST", other+"/actions", gin.H{"version": 2, "action": "lose", "note": "预算不足"}, 200)
	restart := gin.H{"version": 3, "needs": "新预算", "nextStep": "确认需求"}
	newID := d.add("b", other+"/restart", restart)
	d.call("b", "POST", other+"/restart", restart, 409)
	if v := salesRead[response.OpportunityView](d, "b", "opportunities/"+newID); v.Opportunity.PreviousID == nil || "opportunities/"+v.Opportunity.PreviousID.String() != other {
		t.Fatal(v)
	}
	if v := salesRead[response.OpportunityView](d, "b", other); v.Opportunity.State != "lost" {
		t.Fatal(v)
	}
}
