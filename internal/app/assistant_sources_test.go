package app

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
)

func TestAssistantS05Postgres(t *testing.T) {
	d := newIntelTest(t)
	id := d.pause("PA1", "永州市", "等待试点", d.lineID, "a")
	r := d.record(d.article(1))
	path := intelRoot + "editions/" + r.EditionID.String()
	items := getResource[response.ListPage[response.IntelImpact]](d.directoryTest, path+"/candidates").Items
	if len(items) != 1 {
		t.Fatal(items)
	}
	input := evidenceInput("policy", items[0].BusinessID, d.lineID, r.EditionID)
	input["opportunityID"] = id
	d.call("a", "POST", suggestions, input, 404)
	d.call("admin", "POST", path+"/decisions", intelPublish(items...), 200)
	d.call("b", "POST", suggestions, input, 404)
	v := d.advice(suggestions, input)
	if len(v.Facts) != 3 || v.Facts[1].ID != *r.EditionID || v.Facts[2].Detail != "等待试点" {
		t.Fatal(v)
	}
	item := suggestions + "/" + v.ID.String()
	d.advice(item+"/manual", gin.H{"version": 1, "kind": "todo", "title": "核实试点资格", "refs": []int{2, 3}})
	d.call("admin", "POST", path+"/decisions", gin.H{"version": 2, "action": "withdraw", "note": "原文已撤销"}, 200)
	d.call("a", "GET", item, nil, 404)
	d.call("a", "POST", item+"/decisions", confirmAdvice(2), 404)
	if o := salesRead[response.OpportunityView](d.salesTest, "a", "opportunities/"+id); o.Opportunity.State != "paused" || o.Opportunity.Version != 2 {
		t.Fatal(o)
	}
}

func TestAssistantS07Postgres(t *testing.T) {
	d := salesTestWithModel(t, modelFunc(sampleAdvice))
	own := func(name string) string {
		return d.add("b", "businesses", gin.H{"orgID": d.iam.org, "name": name, "code": name, "evidence": "登记"})
	}
	left, right, club := own("AA1"), own("AA2"), own("CLUB")
	line := d.line("处方")
	hidden := d.business("AA3", "受限股东")
	for _, id := range []string{left, right} {
		d.verified(relationBody("equity", "business", hidden, "business", id))
	}
	q := evidenceInput("relationship", left, line, right)
	d.call("b", "POST", suggestions, q, 404)
	for _, id := range []string{left, right} {
		d.verified(relationBody("association", "business", id, "business", club))
	}
	data := d.call("b", "POST", suggestions, q, 200)
	var v response.Advice
	if json.Unmarshal(data, &v) != nil || len(v.Profile) != 2 || len(v.Facts) != 3 || strings.Contains(string(data), hidden) || strings.Contains(string(data), "受限股东") || !strings.Contains(string(data), "CLUB") || v.Profile[0].Source != "合成凭证" {
		t.Fatal(string(data))
	}
	q["subjectID"] = hidden
	d.call("b", "POST", suggestions, q, 404)
}

func TestAssistantActivityVisitPostgres(t *testing.T) {
	d := salesTestWithModel(t, modelFunc(sampleAdvice))
	biz, line := d.business("AC1", "甲方"), d.line("处方")
	id := d.opp("a", biz, line)
	customer := d.create("customers", gin.H{"businessID": biz, "lineID": line, "ownerID": d.iam.a, "tier": "A", "proofType": "exception", "evidence": "批准"})
	visit := evidenceInput("visit", biz, line, customer)
	if v := d.advice(suggestions, visit); !strings.Contains(v.Facts[1].Detail, "待核实") {
		t.Fatal(v)
	}
	event := d.add("a", "activities", gin.H{"businessID": biz, "kind": "meeting", "summary": "下周补资料", "objection": "预算", "opportunityIDs": []string{id}, "occurredAt": time.Now().Add(-time.Hour)})
	if v := d.advice(suggestions, visit); len(v.Facts) != 3 || v.Facts[2].ID.String() != event {
		t.Fatal(v)
	}
	q := evidenceInput("activity", biz, line, event)
	d.call("b", "POST", suggestions, q, 404)
	v := d.advice(suggestions, q)
	if v.Profile[0].Detail != "下周补资料" || v.Facts[2].Detail != "预算" {
		t.Fatal(v)
	}
	d.advice(suggestions+"/"+v.ID.String()+"/decisions", confirmAdvice(1))
	if tasks := salesRead[response.ListPage[response.SalesTask]](d, "a", "actions?activityID="+event); tasks.Total != 1 {
		t.Fatal(tasks)
	}
}

func TestAssistantMarketContractPostgres(t *testing.T) {

	d := newSalesTest(t)
	biz, line := d.business("CM1", "甲方"), d.line("处方")
	now := time.Now().UTC()
	market := gin.H{"orgID": d.iam.org, "lineID": line, "region": "永州", "definition": "直营及加盟", "period": now.Format("2006-01"), "denominatorKnown": false, "targets": []gin.H{{"businessID": biz}}}
	q := evidenceInput("market", biz, line, d.create("market-snapshots", market))
	data := d.call("admin", "POST", "assistant/context", q, 200)
	if !strings.Contains(string(data), "分母未知") {
		t.Fatal(string(data))
	}
	d.call("other", "POST", "assistant/context", q, 404)
	d.call("a", "POST", "assistant/context", q, 403)
	id, supplier := auditContractDraft(d, biz, line)
	q = evidenceInput("contract", biz, line, id)
	d.call("a", "POST", suggestions, q, 404)
	path := "contracts/" + id
	signAuditContract(d, path, biz, supplier)
	if v := d.advice(suggestions, q); !strings.Contains(v.Facts[1].Detail, "按店交付") || v.Facts[1].Version != 4 {
		t.Fatal(v)
	}
}

func auditContractDraft(d *salesTest, biz, line string) (string, string) {
	d.t.Helper()
	now := time.Now().UTC()
	supplier := d.business("CM2", "乙方")
	loc := d.create("locations", gin.H{"orgID": d.iam.org, "name": "分店", "address": "合成地址"})
	d.create("locations/"+loc+"/operations", gin.H{"businessID": biz, "startDate": "2020-01-01", "evidence": "场所登记"})
	product := d.create("products", gin.H{"orgID": d.iam.org, "lineID": line, "name": "处方系统", "currency": "CNY", "unit": "店", "priceCents": 20000})
	quote := d.add("a", "quotes", gin.H{"businessID": biz, "lineID": line, "opportunityID": d.opp("a", biz, line), "note": "试用", "validUntil": now.Add(time.Hour), "items": []gin.H{{"productID": product, "quantity": 1, "unitCents": 20000}}})
	id := d.add("a", "contracts", gin.H{"quoteID": quote, "number": "C-03", "kind": "original", "startAt": now.Add(-time.Hour), "endAt": now.AddDate(1, 0, 0), "terms": "按店交付", "parties": []gin.H{{"businessID": biz, "role": "采购方"}, {"businessID": supplier, "role": "服务方"}}, "locationIDs": []string{loc}})
	return id, supplier
}

func signAuditContract(d *salesTest, path, biz, supplier string) {
	d.t.Helper()
	d.call("a", "POST", path+"/actions", gin.H{"action": "submit", "version": 1, "note": "发起"}, 200)
	d.call("admin", "POST", path+"/reviews", gin.H{"decision": "approve", "version": 2, "note": "价格已核"}, 200)
	d.call("a", "POST", path+"/signatures", gin.H{"version": 3, "signatures": []gin.H{{"businessID": biz, "evidence": "甲方签章"}, {"businessID": supplier, "evidence": "乙方签章"}}}, 200)
}
