package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
)

func TestCommerceS03S04S10Postgres(t *testing.T) {
	d := newSalesTest(t)
	supplier := d.business("B002", "服务方")
	line := d.line("处方")
	biz, opp := auditConversion(t, d, line)
	product := d.create("products", gin.H{"orgID": d.iam.org, "lineID": line, "name": "处方系统", "currency": "CNY", "unit": "店", "priceCents": 20000})
	var locations, operations []string
	for i := range 10 {
		l := d.create("locations", gin.H{"orgID": d.iam.org, "name": fmt.Sprintf("分店%d", i), "address": "合成地址"})
		locations = append(locations, l)
		operations = append(operations, d.create("locations/"+l+"/operations", gin.H{"businessID": biz, "startDate": "2020-01-01", "evidence": "场所登记"}))
	}
	now := time.Now().UTC()
	item := gin.H{"productID": product, "quantity": 10, "unitCents": 20000}
	quote := gin.H{"businessID": biz, "lineID": line, "opportunityID": opp, "validUntil": now.Add(time.Hour), "items": []gin.H{item}, "note": "含安装"}
	q1 := d.add("a", "quotes", quote)
	quote["previousID"] = q1
	item["unitCents"] = 18000
	q2 := d.add("a", "quotes", quote)
	d.call("a", "POST", "quotes", quote, 409)
	if first := salesRead[response.QuoteView](d, "a", "quotes/"+q1); first.Quote.TotalCents != 200000 || first.Items[0].UnitCents != 20000 {
		t.Fatal(first)
	}
	parties := []gin.H{{"businessID": biz, "role": "采购方"}, {"businessID": supplier, "role": "服务方"}}
	draft := gin.H{"quoteID": q2, "number": "C-01", "kind": "original", "startAt": now.Add(-time.Hour), "endAt": now.AddDate(1, 0, 0), "terms": "按店交付", "parties": parties, "locationIDs": locations}
	contract := d.add("a", "contracts", draft)
	path := "contracts/" + contract
	proof := gin.H{"businessID": biz, "lineID": line, "ownerID": d.iam.a, "tier": "A", "proofType": "effective", "evidence": "C-01"}
	d.call("admin", "POST", "customers", proof, 404)
	d.call("other", "GET", path, nil, 404)
	d.call("a", "POST", path+"/actions", gin.H{"action": "submit", "version": 1, "note": "发起"}, 200)
	review := gin.H{"decision": "approve", "version": 2, "note": "价格已核"}
	d.call("a", "POST", path+"/reviews", review, 403)
	d.call("admin", "POST", path+"/reviews", review, 200)
	sig := []gin.H{{"businessID": biz, "evidence": "甲方签章"}, {"businessID": supplier, "evidence": "乙方签章"}}
	d.call("a", "POST", path+"/signatures", gin.H{"version": 3, "signatures": sig[:1]}, 400)
	d.call("a", "POST", path+"/signatures", gin.H{"version": 3, "signatures": sig}, 200)
	d.call("a", "POST", path+"/signatures", gin.H{"version": 4, "signatures": sig}, 409)
	d.call("admin", "POST", "opportunities/"+opp+"/win", gin.H{"version": 4, "conditions": "十店签约", "evidence": "C-01"}, 200)
	d.call("admin", "POST", "customers", proof, 404)
	d.call("a", "POST", path+"/actions", gin.H{"action": "activate", "version": 4, "note": "合同生效"}, 200)
	draft["number"], draft["kind"], draft["previousID"] = "C-01-A", "amendment", contract
	amendment := salesRead[response.ContractView](d, "a", "contracts/"+d.add("a", "contracts", draft))
	if amendment.Contract.PreviousID.String() != contract {
		t.Fatal(amendment)
	}
	proof["businessID"] = supplier
	d.call("admin", "POST", "customers", proof, 404)
	proof["businessID"] = biz
	customer := d.create("customers", proof)
	d.call("admin", "POST", "customers/"+customer+"/actions", gin.H{"action": "verify", "lineID": d.line("护理"), "version": 1, "note": "核对", "proofType": "effective", "evidence": "C-01"}, 404)
	input := gin.H{"customerID": customer, "lineID": line, "scope": "十店", "outstanding": "逐店培训", "locationIDs": locations}
	d.call("a", "POST", "cooperations", input, 409)
	input["contractID"] = contract
	project := "cooperations/" + d.add("a", "cooperations", input)
	d.call("a", "POST", "cooperations", input, 409)
	d.call("other", "GET", project, nil, 404)
	for path, n := range map[string]int{"products": 1, "quotes": 2, "contracts": 2, "cooperations": 1} {
		auditPage(t, d, "a", path, n)
		auditPage(t, d, "other", path, 0)
	}
	version := 1
	act := func(actor, action, location string, status int) {
		t.Helper()
		body := gin.H{"action": action, "version": version, "note": "实施记录"}
		if location != "" {
			body["locationID"] = location
		}
		d.call(actor, "POST", project+"/actions", body, status)
		if status == 200 {
			version++
		}
	}
	act("admin", "install", locations[0], 403)
	act("b", "install", locations[0], 404)
	d.call("b", "GET", path, nil, 404)
	act("a", "live", locations[0], 409)
	d.call("a", "POST", project+"/members", gin.H{"assignmentVersion": 1, "userID": d.iam.b}, 200)
	d.call("b", "GET", project, nil, 200)
	d.call("b", "GET", path, nil, 404)
	d.call("a", "POST", project+"/members", gin.H{"assignmentVersion": 1, "userID": d.iam.b, "remove": true}, 200)
	d.call("b", "GET", project, nil, 404)
	d.call("a", "POST", project+"/members", gin.H{"assignmentVersion": 1, "userID": d.iam.b}, 200)
	for i, l := range locations {
		act("b", "install", l, 200)
		if i < 6 {
			act("a", "train", l, 200)
			act("a", "live", l, 200)
		}
	}
	view := salesRead[response.CooperationView](d, "a", project)
	if view.Live != 6 || view.Cooperation.State != "running" || len(view.Sites) != 10 {
		t.Fatal(view)
	}
	auditParallelLines(t, d, biz, project)
	draft["number"], draft["kind"] = "C-01-R", "renewal"
	draft["startAt"], draft["endAt"] = now.AddDate(1, 0, 0), now.AddDate(2, 0, 0)
	renewal := salesRead[response.ContractView](d, "a", "contracts/"+d.add("a", "contracts", draft))
	if renewal.Contract.PreviousID == nil || renewal.Contract.PreviousID.String() != contract || renewal.Contract.State != "draft" || renewal.Contract.SignedAt != nil {
		t.Fatal(renewal)
	}
	market := gin.H{"orgID": d.iam.org, "lineID": line, "region": "永州", "definition": "直营及加盟", "period": now.Format("2006-01"), "denominatorKnown": true, "targets": []gin.H{{"businessID": biz}}}
	snapshot := "market-snapshots/" + d.create("market-snapshots", market)
	check := func(path string, live, churned int) {
		t.Helper()
		v := salesRead[response.MarketView](d, "admin", path)
		s := v.Summary
		if s.Sample != 1 || s.SignedSites != 10 || s.LiveSites != live || s.Churned != churned || s.Coverage == nil || v.Rows.Items[0].LiveSites != live {
			t.Fatalf("snapshot %+v", v)
		}
	}
	check(snapshot, 6, 0)
	act("a", "pause", "", 200)
	act("b", "live", locations[6], 409)
	act("b", "complaint", "", 200)
	if p := salesRead[response.CooperationView](d, "a", project); p.Cooperation.Outstanding != "逐店培训" {
		t.Fatal(p)
	}
	act("a", "resume", "", 200)
	act("a", "renew", "", 200)
	d.call("admin", "PATCH", "businesses/"+biz, gin.H{"version": 1, "name": "变更后主体", "evidence": "更名"}, 200)
	for i, op := range operations {
		d.call("admin", "POST", "operations/"+op+"/end", gin.H{"endDate": "2024-01-01"}, 200)
		d.create("locations/"+locations[i]+"/operations", gin.H{"businessID": supplier, "startDate": "2024-01-01", "evidence": "转让"})
	}
	act("a", "train", locations[6], 404)
	d.transfer(view.Cooperation.ResponsibilityID, 1, d.iam.b)
	act("a", "terminate", "", 403)
	act("b", "terminate", "", 200)
	act("b", "resume", "", 409)
	d.call("admin", "PATCH", "businesses/"+biz, gin.H{"version": 2, "cancel": true, "evidence": "注销"}, 200)
	final := salesRead[response.ContractView](d, "a", path)
	if final.Contract.TotalCents != 180000 ||
		final.Quote.Quote.Revision != 2 ||
		final.Quote.Items[0].UnitCents != 18000 ||
		len(final.History) != 5 ||
		len(final.Sites) != 10 {
		t.Fatal(final)
	}
	auditOrigin(t, d, final, biz, line)
	for _, p := range final.Parties {
		if p.Signature == "" || p.BusinessID.String() == biz && p.Name != "原签约方" {
			t.Fatal(p)
		}
	}
	hist := salesRead[response.CooperationView](d, "admin", project)
	if hist.Cooperation.State != "terminated" || len(hist.Members) != 0 || hist.Live != 6 || len(hist.History) != version {
		t.Fatal(hist)
	}
	check("market-snapshots/"+d.create("market-snapshots", market), 0, 1)
	check(snapshot, 6, 0)
}
