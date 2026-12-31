package app

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
)

func TestAuditInactiveS09Postgres(t *testing.T) {
	d := newPilotTest(t)
	src := d.metrics()
	d.metric(src, "2024-01", 1, 100, true)
	d.metric(src, "2024-02", 1, 50, true)
	path := d.start(d.rule(src))
	call := postPilot[response.Communication](d, "a", comm+"calls", d.input("s09"))
	lead := "leads/" + d.create("leads", gin.H{"businessID": d.biz, "lineID": d.line, "source": "拜访"})
	d.call("a", "POST", lead+"/actions", gin.H{"version": 1, "action": "claim"}, 200)
	batch := "imports/" + d.add("a", "imports/preview", gin.H{"sourceID": d.source(), "collectedAt": time.Now().Add(-time.Minute), "rows": []gin.H{{"名称": "甲店", "代码": "TEST1"}}})
	d.call("a", "POST", batch+"/commit", nil, 200)
	d.iam.disabled.Store(true)
	d.call("a", "GET", lead, nil, 401)
	d.call("other", "POST", "responsibilities/release-inactive", gin.H{"ownerID": d.iam.a}, 200)
	if r := salesRead[response.AutomationRule](d.salesTest, "admin", path); r.State != "active" {
		t.Fatal(r)
	}
	if c := salesRead[response.Communication](d.salesTest, "admin", session(call.ID)); c.State != "queued" {
		t.Fatal(c)
	}
	if l := salesRead[response.LeadView](d.salesTest, "admin", lead); l.Lead.State != "claimed" {
		t.Fatal(l)
	}
	for range 2 {
		d.call("admin", "POST", "responsibilities/release-inactive", gin.H{"ownerID": d.iam.a}, 200)
	}
	d.iam.disabled.Store(false)
	d.tick()
	if d.bridge.calls.Load() != 0 {
		t.Fatal("停用交接后仍然触发外发")
	}
	r := salesRead[response.AutomationRule](d.salesTest, "a", path)
	if r.Version != 5 || r.State != "paused" || r.ExecutorID != nil {
		t.Fatal(r)
	}
	if runs := salesRead[[]response.RuleRun](d.salesTest, "a", path+"/runs"); len(runs) != 0 {
		t.Fatal(runs)
	}
	rows := salesRead[[]response.Communication](d.salesTest, "a", comm+"sessions")
	if len(rows) != 1 || rows[0].ID != call.ID || rows[0].Version != 2 || rows[0].State != "cancelled" {
		t.Fatal(rows)
	}
	if got := salesRead[[]response.Communication](d.salesTest, "other", comm+"sessions"); len(got) != 0 {
		t.Fatal(got)
	}
	l := salesRead[response.LeadView](d.salesTest, "b", lead)
	if l.Lead.State != "open" || l.Lead.Version != 3 || l.Lead.Round != 2 || l.Lead.OwnerID != nil {
		t.Fatal(l)
	}
	d.call("b", "POST", lead+"/actions", gin.H{"version": 3, "action": "claim"}, 200)
	d.call("a", "GET", lead, nil, 404)
	if processed, err := d.worker.Step(t.Context()); err != nil || processed {
		t.Fatal(processed, err)
	}
	d.call("a", "POST", batch+"/commit", nil, 200)
	d.step()
}

func auditPage(t *testing.T, d *salesTest, actor, path string, n int) {
	t.Helper()
	v := salesRead[response.ListPage[json.RawMessage]](d, actor, path+"?pageSize=1")
	if int(v.Total) != n || len(v.Items) != min(n, 1) {
		t.Fatal(path, v)
	}
	if n > 1 {
		next := salesRead[response.ListPage[json.RawMessage]](d, actor, path+"?pageSize=1&page=2")
		if int(next.Total) != n || len(next.Items) != 1 || string(next.Items[0]) == string(v.Items[0]) {
			t.Fatal(path, next)
		}
	}
	d.call(actor, "GET", path+"?pageSize=101", nil, 400)
}

func TestAuditScopedListsPostgres(t *testing.T) {
	d := newPilotTest(t)
	src := d.metrics()
	d.preview(d.source(), []gin.H{{"名称": "药店", "代码": "A01"}})
	d.create("locations", gin.H{"orgID": d.iam.org, "name": "店铺", "address": "合成地址"})
	for _, path := range []string{"locations", "people", "import-sources", "imports", "metric-sources/" + src + "/bindings"} {
		auditPage(t, d.salesTest, "admin", path, 1)
		auditPage(t, d.salesTest, "other", path, 0)
	}
	intel := newIntelTest(t)
	intel.subscribe("a", "永州市", "药店")
	for _, path := range []string{"intelligence/sources", "intelligence/subscriptions"} {
		auditPage(t, intel.salesTest, "a", path, 1)
		auditPage(t, intel.salesTest, "other", path, 0)
	}
}

func TestAuditAffiliationWindowPostgres(t *testing.T) {
	d := newPilotTest(t)
	now := time.Now().UTC()
	end := now.Truncate(24 * time.Hour).Add(48 * time.Hour)
	in := gin.H{"kind": "contact", "businessID": d.biz, "title": "预约演示", "contactID": d.phone, "purpose": "demo", "dueAt": end, "remindAt": now.Add(-time.Hour)}
	task := d.add("a", "actions", in)
	call := d.input("departure")
	call["dueAt"] = end
	pending := postPilot[response.Communication](d, "a", comm+"calls", call)
	d.call("admin", "POST", "affiliations/"+d.link+"/end", gin.H{"endDate": end.Format("2006-01-02")}, 200)
	if got := salesRead[response.Communication](d.salesTest, "a", session(pending.ID)); got.State != "cancelled" {
		t.Fatal(got)
	}
	d.call("a", "POST", "actions", in, 404)
	d.call("a", "POST", "actions/"+task+"/status", gin.H{"action": "start", "version": 1}, 404)
	if n, err := d.reminders.Run(t.Context(), now); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	in["dueAt"] = end.Add(-time.Minute)
	d.add("a", "actions", in)
	if n, err := d.reminders.Run(t.Context(), now); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	d.call("a", "POST", "actions/"+task+"/status", gin.H{"action": "cancel", "version": 1, "note": "离职"}, 200)
}
