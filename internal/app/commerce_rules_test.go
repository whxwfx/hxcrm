package app

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
)

func TestCommerceExpiryPostgres(t *testing.T) {
	d := newSalesTest(t)
	biz, other := d.business("P1", "买方"), d.business("P2", "卖方")
	line := d.line("业务")
	product := d.create("products", gin.H{"orgID": d.iam.org, "lineID": line, "name": "终端", "currency": "CNY", "unit": "台", "priceCents": 100})
	item := gin.H{"productID": product, "unitCents": 100, "quantity": int64(1 << 62)}
	quote := gin.H{"businessID": biz, "lineID": line, "note": "报价", "validUntil": time.Now().Add(time.Hour), "items": []gin.H{item}}
	d.call("admin", "POST", "quotes", quote, 400)
	item["quantity"] = 1
	old := d.create("quotes", quote)
	draft := gin.H{"quoteID": old, "number": "001", "kind": "original", "startAt": time.Now(), "endAt": time.Now().AddDate(0, 1, 0), "terms": "测试条款", "parties": []gin.H{{"businessID": biz, "role": "甲方"}, {"businessID": other, "role": "乙方"}}}
	id := d.create("contracts", draft)
	submit := gin.H{"version": 1, "action": "submit", "note": "审批"}
	review := gin.H{"version": 2, "decision": "approve", "note": "同意"}
	d.call("admin", "POST", "contracts/"+id+"/actions", submit, 200)
	d.call("a", "POST", "contracts/"+id+"/reviews", review, 200)
	if err := d.db.Model(&entity.Quote{}).Where("id=?", old).Update("valid_until", time.Now().Add(-time.Minute)).Error; err != nil {
		t.Fatal(err)
	}
	sign := gin.H{"version": 3, "signatures": []gin.H{{"businessID": biz, "evidence": "甲签"}, {"businessID": other, "evidence": "乙签"}}}
	d.call("admin", "POST", "contracts/"+id+"/signatures", sign, 409)
	quote["previousID"] = old
	draft["quoteID"], draft["number"], draft["kind"], draft["previousID"] = d.create("quotes", quote), "002", "revision", id
	path := "contracts/" + d.create("contracts", draft)
	sign["version"] = 1
	d.call("admin", "POST", path+"/signatures", sign, 409)
	d.call("admin", "POST", path+"/actions", submit, 200)
	d.call("a", "POST", path+"/reviews", review, 200)
	sign["version"] = 3
	d.call("admin", "POST", path+"/signatures", sign, 200)
	draft["previousID"], draft["kind"], draft["number"] = strings.TrimPrefix(path, "contracts/"), "renewal", "003"
	d.create("contracts", draft)
	d.call("admin", "POST", path+"/actions", gin.H{"version": 4, "action": "terminate", "note": "提前终止", "outstanding": "待移交"}, 200)
	if v := salesRead[response.ContractView](d, "admin", path); v.Contract.Outstanding != "待移交" ||
		v.Contract.State != "terminated" ||
		v.Contract.PreviousID.String() != id {
		t.Fatal(v)
	}
	if v := salesRead[response.ListPage[response.Contract]](d, "admin", "contracts?businessID="+biz+"&lineID="+line); v.Total != 3 {
		t.Fatal(v)
	}
}

func TestCommerceExceptionAndFunnelPostgres(t *testing.T) {
	d := newSalesTest(t)
	one, two, three := d.business("A01", "甲方"), d.business("B01", "乙方"), d.business("C01", "丙方")
	first, second := d.line("业务1"), d.line("业务2")
	customer := d.create("customers", gin.H{"businessID": one, "lineID": first, "ownerID": d.iam.a, "tier": "A", "proofType": "exception", "evidence": "特批1"})
	change := "customers/" + customer + "/actions"
	d.call("admin", "POST", change, gin.H{"action": "verify", "lineID": second, "version": 1, "proofType": "exception", "evidence": "特批2", "note": "追加业务"}, 200)
	loc := d.create("locations", gin.H{"orgID": d.iam.org, "name": "分店", "address": "某路"})
	d.create("locations/"+loc+"/operations", gin.H{"businessID": one, "startDate": "2020-01-01", "evidence": "登记"})
	create := func(line string) string {
		return "cooperations/" + d.add("a", "cooperations", gin.H{"lineID": line, "customerID": customer, "scope": "试点", "locationIDs": []string{loc}})
	}
	x, y := create(first), create(second)
	d.call("admin", "POST", change, gin.H{"action": "end", "lineID": first, "version": 2, "note": "结束"}, 409)
	d.call("a", "POST", y+"/actions", gin.H{"version": 1, "action": "pause", "note": "暂缓"}, 200)
	for i, action := range []string{"install", "train", "live"} {
		d.call("a", "POST", x+"/actions", gin.H{"version": i + 1, "action": action, "locationID": loc, "note": "实施"}, 200)
	}
	if p := salesRead[response.CooperationView](d, "a", y); p.Cooperation.State != "paused" || p.Live != 0 {
		t.Fatal(p)
	}
	lead := "leads/" + d.create("leads", gin.H{"businessID": one, "lineID": first, "source": "拜访"})
	d.call("a", "POST", lead+"/actions", gin.H{"version": 1, "action": "claim"}, 200)
	d.call("a", "POST", lead+"/actions", gin.H{"version": 2, "action": "assess", "note": "有意向"}, 200)
	win := "opportunities/" + d.add("a", lead+"/convert", gin.H{"version": 3, "needs": "上门", "decisionChain": "负责人", "nextStep": "确认"})
	d.call("a", "POST", win+"/actions", gin.H{"version": 1, "action": "advance", "stage": "signing", "note": "已演示", "nextStep": "签约"}, 200)
	d.call("admin", "POST", win+"/win", gin.H{"version": 2, "conditions": "已核实", "evidence": "凭证"}, 200)
	d.call("a", "POST", "opportunities/"+d.opp("a", two, first)+"/actions", gin.H{"version": 1, "action": "lose", "note": "未成交"}, 200)
	d.call("a", "POST", "opportunities/"+d.opp("a", three, first)+"/actions", gin.H{"version": 1, "action": "pause", "note": "待定", "reviewAt": time.Now().Add(time.Hour)}, 200)
	d.opp("a", three, second)
	market := gin.H{"orgID": d.iam.org, "lineID": first, "region": "永州", "definition": "三家目标", "period": time.Now().UTC().Format("2006-01"), "denominatorKnown": true, "targets": []gin.H{{"businessID": one}, {"businessID": two}, {"businessID": three}}}
	view := salesRead[response.MarketView](d, "admin", "market-snapshots/"+d.create("market-snapshots", market))
	s := view.Summary
	if s.Paused != 1 ||
		s.Won != 1 ||
		s.Lost != 1 ||
		s.Opportunities != 0 ||
		s.Converted != 1 ||
		s.Covered != 1 ||
		s.Signed != 0 ||
		s.WinRate == nil ||
		*s.WinRate != 0.5 ||
		s.Coverage == nil ||
		*s.Coverage != 1.0/3 ||
		s.Conversion == nil ||
		*s.Conversion != 1 {
		t.Fatalf("summary %+v", s)
	}
}

func TestCommerceConcurrentSyncPostgres(t *testing.T) {
	d := newSalesTest(t)
	source := d.create("metric-sources", gin.H{"orgID": d.iam.org, "lineID": d.line("门诊"), "system": "授权系统", "metric": "汇总", "unit": "次", "permission": "授权编号", "expiresAt": time.Now().Add(time.Hour)})
	base := "metric-sources/" + source
	event := gin.H{"eventID": "e", "externalID": "x", "period": "2024-01", "value": 0, "revision": 1, "complete": false, "occurredAt": "2024-03-01T00:00:00Z"}
	event["patient"] = "不允许明细"
	d.call("admin", "POST", base+"/events", event, 400)
	delete(event, "patient")
	data, _ := json.Marshal(event)
	ids := make(chan uuid.UUID, 4)
	for range 4 {
		go func() {
			var v response.Response[response.MetricEvent]
			r := crmCall(d.h, "admin", "crm/"+base+"/events", string(data))
			if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &v) != nil {
				ids <- uuid.Nil
				return
			}
			ids <- v.Data.ID
		}()
	}
	first := <-ids
	for range 3 {
		if id := <-ids; first == uuid.Nil || first != id {
			t.Errorf("idempotence %v %v", first, id)
		}
	}
	if v := salesRead[response.ListPage[response.MetricEvent]](d, "admin", base+"/events"); v.Total != 1 {
		t.Fatal(v)
	}
	if v := salesRead[response.ListPage[response.MetricSource]](d, "admin", "metric-sources"); v.Total != 1 || v.Items[0].LastSyncAt == nil {
		t.Fatal(v)
	}
}
