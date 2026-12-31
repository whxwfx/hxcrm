package app

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
)

func TestCommerceS08Postgres(t *testing.T) {
	d := newSalesTest(t)
	line := d.line("处方量")
	one, two, three := d.business("A101", "=公式样本"), d.business("A102", "连锁二"), d.business("A103", "独立店")
	source := d.create("metric-sources", gin.H{"orgID": d.iam.org, "lineID": line, "system": "处方汇总", "metric": "业务量", "unit": "次", "permission": "授权编号 P1", "expiresAt": time.Now().AddDate(0, 1, 0)})
	base := "metric-sources/" + source
	post := func(path string, in gin.H, out any) {
		t.Helper()
		if err := json.Unmarshal(d.call("admin", "POST", base+path, in, 200), out); err != nil {
			t.Fatal(err)
		}
	}
	event := gin.H{"eventID": "r2", "externalID": "x", "period": "2024-02", "value": 60, "revision": 2, "complete": true, "occurredAt": "2024-03-01T10:00:00.123456789Z"}
	var v response.MetricEvent
	d.call("other", "POST", base+"/events", event, 404)
	post("/events", event, &v)
	if v.State != "unmatched" || v.BindingID != nil {
		t.Fatal(v)
	}
	first := v.ID
	post("/events", event, &v)
	if v.ID != first {
		t.Fatal("replay")
	}
	event["value"] = 61
	d.call("admin", "POST", base+"/events", event, 409)
	event["eventID"] = "r2-other"
	post("/events", event, &v)
	if v.State != "conflict" {
		t.Fatal(v)
	}
	for k, b := range map[string]string{"x": one, "y": two, "z": three} {
		d.create(base+"/bindings", gin.H{"externalID": k, "businessID": b, "evidence": "按登记号逐一核对"})
	}
	d.call("admin", "POST", base+"/bindings", gin.H{"externalID": "x", "businessID": two, "evidence": "覆盖"}, 409)
	send := func(id, key, period string, revision, value int, complete bool) {
		t.Helper()
		event["eventID"], event["externalID"], event["period"], event["revision"], event["value"], event["complete"] = id, key, period, revision, value, complete
		post("/events", event, &v)
		if v.State != "accepted" {
			t.Fatal(v)
		}
	}
	send("r1", "x", "2024-02", 1, 120, true)
	send("base", "x", "2024-01", 1, 100, true)
	send("zero", "y", "2024-01", 1, 0, true)
	send("cur", "y", "2024-02", 1, 0, true)
	send("partial", "z", "2024-02", 1, 5, false)
	var rec response.ReconcileView
	post("/reconcile", gin.H{"period": "2024-02", "expected": 3}, &rec)
	if rec.Current != 2 || rec.Isolated != 1 || rec.Missing != 1 || rec.Total != 60 || rec.Received != 5 || rec.LatestAt == nil {
		t.Fatal(rec)
	}
	history := salesRead[response.ListPage[response.MetricEvent]](d, "admin", base+"/events?period=2024-02&externalID=x&state=accepted")
	if history.Total != 2 || history.Items[0].ID != first || history.Items[0].ResolvedBy == nil || history.Items[1].Value != 120 {
		t.Fatal(history)
	}
	brand := d.create("brands", gin.H{"orgID": d.iam.org, "name": "合成品牌"})
	d.verified(relationBody("operator", "business", one, "brand", brand))
	d.verified(relationBody("franchise", "business", one, "brand", brand))
	d.verified(relationBody("franchise", "business", two, "brand", brand))
	market := gin.H{"orgID": d.iam.org, "lineID": line, "region": "永州", "definition": "连锁加盟及指定企业", "period": "2024-02", "sourceID": source, "baseline": "2024-01", "targets": []gin.H{{"businessID": one, "latitude": 26.1, "longitude": 111.6}, {"businessID": three}}, "brandIDs": []string{brand}}
	path := "market-snapshots/" + d.create("market-snapshots", market)
	d.call("other", "GET", path, nil, 404)
	d.call("other", "GET", path+"/export", nil, 404)
	d.call("a", "GET", path+"/export", nil, 403)
	if list := salesRead[response.ListPage[response.MarketSnapshot]](d, "other", "market-snapshots"); list.Total != 0 {
		t.Fatal(list)
	}
	view := salesRead[response.MarketView](d, "admin", path+"?pageSize=1")
	s := view.Summary
	if s.Sample != 3 ||
		s.Unlocated != 2 ||
		s.Coverage != nil ||
		s.WinRate != nil ||
		s.Conversion != nil ||
		s.Declined != 1 ||
		s.Missing != 1 ||
		s.ZeroBaseline != 1 ||
		view.Rows.Total != 3 ||
		!view.Rows.IsHasMore {
		t.Fatalf("market %+v", s)
	}
	res := crmCall(d.h, "admin", "crm/"+path+"/export", "")
	rows, err := csv.NewReader(res.Body).ReadAll()
	if res.Code != 200 || err != nil || len(rows) != 4 {
		t.Fatal(res.Code, err, rows)
	}
	for i, r := range rows[1:] {
		page := salesRead[response.MarketView](d, "admin", fmt.Sprintf("%s?pageSize=1&page=%d", path, i+1))
		if r[1] != page.Rows.Items[0].BusinessID.String() || r[18] != page.Rows.Items[0].Comparison {
			t.Fatal(r)
		}
		if r[1] == one && (r[2] != "'=公式样本" || r[16] != "60" || r[19] != first.String()) {
			t.Fatal(r)
		}
	}
	send("r3", "x", "2024-02", 3, 150, true)
	next := salesRead[response.MarketView](d, "admin", "market-snapshots/"+d.create("market-snapshots", market))
	if next.Summary.Declined != 0 || salesRead[response.MarketView](d, "admin", path).Summary.Declined != 1 {
		t.Fatal("immutable corrections")
	}
	if err := d.db.Model(&entity.MetricSource{}).Where("id=?", source).Update("expires_at", time.Now().Add(-time.Hour)).Error; err != nil {
		t.Fatal(err)
	}
	d.call("admin", "POST", base+"/events", event, 409)
}
