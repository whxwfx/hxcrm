package app

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
)

func (d *pilotTest) rule(source any) gin.H {
	return gin.H{"orgID": d.iam.org, "lineID": d.line, "businessID": d.biz, "sourceID": source, "name": "下降提醒", "action": "task", "title": "人工核实业务量", "trigger": "decline", "threshold": 30, "startsAt": time.Now().Add(-time.Hour), "endsAt": time.Now().Add(time.Hour)}
}
func (d *pilotTest) metrics() string {
	src := d.create("metric-sources", gin.H{"orgID": d.iam.org, "lineID": d.line, "system": "汇总", "metric": "业务量", "unit": "次", "permission": "P1", "expiresAt": time.Now().AddDate(0, 1, 0)})
	d.create("metric-sources/"+src+"/bindings", gin.H{"externalID": "x", "businessID": d.biz, "evidence": "核对"})
	return src
}
func (d *pilotTest) metric(src, month string, rev, n int, complete bool) {
	d.t.Helper()
	d.call("admin", "POST", "metric-sources/"+src+"/events", gin.H{"eventID": fmt.Sprintf("%s-%d", month, rev), "externalID": "x", "period": month, "value": n, "revision": rev, "complete": complete, "occurredAt": "2024-03-01T10:00:00Z"}, 200)
}
func (d *pilotTest) start(in gin.H) string {
	d.t.Helper()
	r := postPilot[response.AutomationRule](d, "a", rules, in)
	path := rules + "/" + r.ID.String()
	d.call("other", "GET", path, nil, 404)
	d.call("admin", "POST", path+"/reviews", pilotAction(1, "approve"), 409)
	postPilot[response.RuleFactView](d, "a", path+"/simulations", pilotAction(1, "simulate"))
	d.call("a", "POST", path+"/reviews", pilotAction(2, "approve"), 403)
	postPilot[response.AutomationRule](d, "admin", path+"/reviews", pilotAction(2, "approve"))
	d.call("admin", "POST", path+"/activation", pilotAction(3, "activate"), 403)
	postPilot[response.AutomationRule](d, "a", path+"/activation", pilotAction(3, "activate"))
	return path
}

func TestPilotS08Postgres(t *testing.T) {
	d := newPilotTest(t)
	src := d.metrics()
	d.metric(src, "2024-01", 1, 100, true)
	d.metric(src, "2024-02", 1, 50, false)
	in := d.rule(src)
	path := d.start(in)
	d.call("a", "POST", path+"/runs", nil, 409)
	d.metric(src, "2024-02", 2, 90, true)
	d.call("a", "POST", path+"/runs", nil, 409)
	d.metric(src, "2024-02", 3, 60, true)
	d.metric(src, "2024-02", 3, 60, true)
	results := make(chan *response.Response[response.RuleRun], 4)
	for range 4 {
		go func() {
			res := crmCall(d.h, "a", "crm/"+path+"/runs", "{}")
			var v response.Response[response.RuleRun]
			if json.Unmarshal(res.Body.Bytes(), &v) != nil || res.Code != 200 {
				results <- nil
				return
			}
			results <- &v
		}()
	}
	var run response.RuleRun
	for range 4 {
		v := <-results
		if v == nil || v.Data.TaskID == nil || v.Data.Revision != 3 || run.ID != uuid.Nil && v.Data.ID != run.ID {
			t.Fatal(v)
		}
		run = v.Data
	}
	d.tick()
	if rows := salesRead[[]response.RuleRun](d.salesTest, "a", path+"/runs"); len(rows) != 1 {
		t.Fatal(rows)
	}
	actions := salesRead[response.ListPage[response.SalesTask]](d.salesTest, "a", "actions")
	if actions.Total != 1 || actions.Items[0].ID != *run.TaskID {
		t.Fatal(actions)
	}
	undo := "automation/runs/" + run.ID.String() + "/compensation"
	postPilot[response.RuleRun](d, "a", undo, pilotAction(1, "compensate"))
	d.call("a", "POST", undo, pilotAction(1, "compensate"), 409)
	d.tick()
	if tasks := salesRead[response.ListPage[response.SalesTask]](d.salesTest, "a", "actions"); tasks.Total != 1 || tasks.Items[0].State != "cancelled" {
		t.Fatal(tasks)
	}
	in["trigger"] = "task"
	d.call("a", "POST", rules, in, 400)
}
func TestPilotS05Postgres(t *testing.T) {
	d := newPilotTest(t)
	intel := &intelTest{salesTest: d.salesTest, lineID: d.line}
	intel.source = intel.newSource("city.example", "official")
	id := intel.pause("RA1", "永州市", "等待试点", d.line, "a")
	receipt := intel.record(intel.article(1))
	base := intelRoot + "editions/" + receipt.EditionID.String()
	items := getResource[response.ListPage[response.IntelImpact]](d.directoryTest, base+"/candidates").Items
	in := d.rule(receipt.EventID)
	in["businessID"], in["trigger"], in["opportunityID"], in["threshold"], in["title"] = items[0].BusinessID, "policy", id, 0, "复核暂停原因"
	path := d.start(in)
	d.call("a", "POST", path+"/runs", nil, 409)
	d.call("admin", "POST", base+"/decisions", intelPublish(items...), 200)
	d.tick()
	d.tick()
	if runs := salesRead[[]response.RuleRun](d.salesTest, "a", path+"/runs"); len(runs) != 1 || runs[0].EventID != *receipt.EditionID || runs[0].TaskID == nil {
		t.Fatal(runs)
	}
	d.call("admin", "POST", base+"/decisions", pilotAction(2, "withdraw"), 200)
	d.call("a", "POST", path+"/runs", nil, 409)
}
func TestPilotPausePostgres(t *testing.T) {
	d := newPilotTest(t)
	src := d.metrics()
	d.metric(src, "2024-01", 1, 100, true)
	d.metric(src, "2024-02", 1, 60, true)
	in := d.rule(src)
	in["action"], in["contactID"], in["purpose"], in["account"], in["channel"] = "message", d.sms, "demo", "trial", "sms"
	path := d.start(in)
	run := postPilot[response.RuleRun](d, "a", path+"/runs", nil)
	msg := session(*run.CommunicationID)
	d.call("a", "POST", path+"/stop", pilotAction(4, "pause"), 200)
	d.tick()
	if v := salesRead[response.Communication](d.salesTest, "a", msg); v.State != "cancelled" || d.bridge.calls.Load() != 0 {
		t.Fatal(v)
	}
	d.call("a", "POST", path+"/runs", nil, 409)
	d.call("a", "POST", msg+"/dispatch", pilotAction(1, "send"), 409)
	d.call("a", "POST", path+"/stop", pilotAction(5, "disable"), 200)
	path = d.start(in)
	stale := postPilot[response.RuleRun](d, "a", path+"/runs", nil)
	d.metric(src, "2024-02", 2, 100, true)
	d.call("a", "POST", session(*stale.CommunicationID)+"/dispatch", pilotAction(1, "send"), 409)
	d.tick()
	if d.bridge.calls.Load() != 0 {
		t.Fatal("stale metric dispatched")
	}
	d.metric(src, "2024-02", 3, 10, true)
	d.tick()
	d.tick()
	d.tick()
	if d.bridge.calls.Load() != 1 {
		t.Fatal(d.bridge.calls.Load())
	}
}
