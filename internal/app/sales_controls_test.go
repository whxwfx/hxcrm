package app

import (
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
)

func TestSalesLeadAllocationsPostgres(t *testing.T) {
	d := newSalesTest(t)
	biz := d.business("S-61", "候选")
	line := d.create("sales-lines", gin.H{"orgID": d.iam.org, "name": "软件", "sources": []string{"活动"}, "stages": []string{"needs", "signing"}})
	d.call("admin", "POST", "sales-lines", gin.H{"orgID": d.iam.org, "name": "坏模板", "sources": []string{"活动"}, "stages": []string{"demo", "needs"}}, 400)
	in := gin.H{"businessID": biz, "lineID": line, "source": "未知来源"}
	d.call("a", "POST", "leads", in, 400)
	in["source"] = "活动"
	lead := "leads/" + d.add("a", "leads", in)
	d.call("admin", "POST", lead+"/allocation", gin.H{"version": 1, "ownerID": d.iam.a, "note": "指定"}, 200)
	d.call("a", "POST", lead+"/actions", gin.H{"version": 2, "action": "defer", "note": "预算"}, 400)
	d.call("a", "POST", lead+"/actions", gin.H{"version": 2, "action": "defer", "note": "预算", "resumeWhen": "新预算获批"}, 200)
	d.call("a", "POST", lead+"/actions", gin.H{"version": 3, "action": "resume", "note": "恢复"}, 200)
	d.call("admin", "POST", lead+"/allocation", gin.H{"version": 4, "note": "重新分配"}, 200)
	v := salesRead[response.LeadView](d, "admin", lead)
	if v.Lead.Round != 3 || v.Lead.OwnerID != nil || v.Lead.State != "open" {
		t.Fatal(v)
	}
	responses := make(chan int, 2)
	for _, actor := range []string{"a", "b"} {
		go func() {
			responses <- crmCall(d.h, actor, "crm/"+lead+"/actions", `{"version":5,"action":"claim"}`).Code
		}()
	}
	first, second := <-responses, <-responses
	if first != 200 && second != 200 || first == second || (first != 200 && first != 404 && first != 409) || (second != 200 && second != 404 && second != 409) {
		t.Fatal(first, second)
	}
	v = salesRead[response.LeadView](d, "admin", lead)
	actor := "a"
	if *v.Lead.OwnerID == d.iam.b {
		actor = "b"
	}
	d.call(actor, "POST", lead+"/actions", gin.H{"version": 6, "action": "invalidate", "note": "重复"}, 200)
	p := "opportunities/" + d.opp(actor, biz, line)
	d.call(actor, "POST", p+"/actions", gin.H{"version": 1, "action": "advance", "stage": "demo", "nextStep": "演示"}, 400)
	d.call(actor, "POST", p+"/actions", gin.H{"version": 1, "action": "advance", "stage": "signing", "nextStep": "核实"}, 200)
	d.call("other", "GET", p, nil, 404)
	d.call("admin", "GET", "actions?from=bad", nil, 400)
	d.call("a", "GET", "leads?ownerID=bad", nil, 400)
	d.call("admin", "POST", "activities", gin.H{"actorID": d.iam.b}, 400)
	if list := salesRead[response.ListPage[response.SalesLine]](d, "a", "sales-lines"); list.Total != 1 {
		t.Fatal(list)
	}
	if list := salesRead[response.ListPage[response.SalesLead]](d, "admin", "leads?state=invalid"); list.Total != 1 {
		t.Fatal(list)
	}
}

func TestSalesRefusalAndRevocationPostgres(t *testing.T) {
	d := newSalesTest(t)
	biz := d.business("S-82", "跟进")
	person := d.create("people", gin.H{"orgID": d.iam.org, "name": "联系人", "source": "授权登记"})
	d.create("people/"+person+"/affiliations", gin.H{"businessID": biz, "startDate": "2020-01-01", "title": "负责人", "evidence": "确认"})
	now := time.Now().UTC()
	contact := d.create("people/"+person+"/contacts", gin.H{"channel": "phone", "value": "000-123", "purpose": "demo", "source": "本人同意", "expiresAt": now.Add(24 * time.Hour)})
	in := gin.H{"kind": "contact", "businessID": biz, "title": "演示确认", "contactID": contact, "purpose": "demo", "dueAt": now.Add(time.Hour), "remindAt": now.Add(-time.Minute)}
	d.call("b", "POST", "actions", in, 403)
	task := d.add("a", "actions", in)
	d.iam.disabled.Store(true)
	if n, err := d.reminders.Run(t.Context(), now); n != 0 || err != nil {
		t.Fatal(n, err)
	}
	d.iam.disabled.Store(false)
	d.call("admin", "PUT", "contacts/"+contact+"/preference", gin.H{"version": 1, "refused": true}, 200)
	if n, err := d.reminders.Run(t.Context(), now); n != 0 || err != nil {
		t.Fatal(n, err)
	}
	d.call("a", "POST", "actions", in, 404)
	d.call("a", "POST", "actions/"+task+"/status", gin.H{"version": 1, "action": "complete"}, 404)
	d.call("a", "POST", "actions/"+task+"/status", gin.H{"version": 1, "action": "cancel", "note": "拒联"}, 200)
}
func TestSalesMemberReleasePostgres(t *testing.T) {
	d := newSalesTest(t)
	p := "opportunities/" + d.opp("b", d.business("S-11", "商机"), d.line("软件"))
	v := salesRead[response.OpportunityView](d, "b", p)
	d.call("admin", "POST", "responsibilities/"+v.Opportunity.ResponsibilityID.String()+"/members", gin.H{"version": 1, "userID": d.iam.a}, 200)
	d.call("a", "GET", p, nil, 200)
	d.iam.disabled.Store(true)
	d.call("admin", "POST", "responsibilities/release-inactive", gin.H{"ownerID": d.iam.a}, 200)
	d.iam.disabled.Store(false)
	d.call("a", "GET", p, nil, 404)
	d.call("b", "GET", p, nil, 200)
}
