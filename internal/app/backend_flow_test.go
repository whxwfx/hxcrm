package app

import (
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
)

func auditConversion(t *testing.T, d *salesTest, line string) (string, string) {
	t.Helper()
	batch := d.preview(d.source(), []gin.H{{"名称": "原签约方", "代码": "B001"}})
	d.commit(batch)
	row := salesRead[response.ListPage[response.ImportRow]](d, "admin", batch+"/rows").Items[0]
	biz := row.BusinessID.String()
	lead := "leads/" + d.create("leads", gin.H{"businessID": biz, "lineID": line, "source": "名单", "batchID": strings.TrimPrefix(batch, "imports/"), "rowNo": row.RowNo})
	d.call("a", "POST", lead+"/actions", gin.H{"version": 1, "action": "claim"}, 200)
	d.call("a", "POST", lead+"/actions", gin.H{"version": 2, "action": "assess", "note": "十店试用"}, 200)
	opp := d.add("a", lead+"/convert", gin.H{"version": 3, "needs": "接入", "nextStep": "拜访", "decisionChain": "总部确认"})
	for i, stage := range []string{"demo", "negotiation", "signing"} {
		d.add("a", "activities", gin.H{"businessID": biz, "kind": []string{"visit", "meeting", "meeting"}[i], "summary": []string{"拜访", "演示", "谈判"}[i], "opportunityIDs": []string{opp}, "occurredAt": time.Now()})
		d.call("a", "POST", "opportunities/"+opp+"/actions", gin.H{"version": i + 1, "action": "advance", "stage": stage, "nextStep": "总部确认"}, 200)
	}
	return biz, opp
}

func auditOrigin(t *testing.T, d *salesTest, v response.ContractView, biz, line string) {
	t.Helper()
	id := v.Quote.Quote.OpportunityID
	if id == nil {
		t.Fatal("合同报价缺少商机")
	}
	o := salesRead[response.OpportunityView](d, "admin", "opportunities/"+id.String())
	if o.Opportunity.LeadID == nil || o.Opportunity.State != "won" {
		t.Fatal(o)
	}
	timeline := salesRead[response.ListPage[response.ActivityView]](d, "admin", "activities?opportunityID="+id.String()+"&lineID="+line)
	if timeline.Total != 3 || timeline.Items[0].Activity.Summary != "谈判" || timeline.Items[2].Activity.Summary != "拜访" {
		t.Fatal(timeline)
	}
	l := salesRead[response.LeadView](d, "admin", "leads/"+o.Opportunity.LeadID.String()).Lead
	if l.BatchID == nil || l.RowNo == nil {
		t.Fatal(l)
	}
	rows := salesRead[response.ListPage[response.ImportRow]](d, "admin", "imports/"+l.BatchID.String()+"/rows")
	if rows.Total != 1 || rows.Items[0].RowNo != *l.RowNo || rows.Items[0].BusinessID.String() != biz || rows.Items[0].Raw["名称"] != "原签约方" {
		t.Fatal(rows)
	}
}

func auditParallelLines(t *testing.T, d *salesTest, biz, project string) {
	t.Helper()
	care := "opportunities/" + d.opp("b", biz, d.line("长护险"))
	software := "opportunities/" + d.opp("a", biz, d.line("软件"))
	d.call("b", "POST", care+"/actions", gin.H{"version": 1, "action": "pause", "note": "等政策", "reviewAt": time.Now().Add(24 * time.Hour)}, 200)
	d.call("a", "POST", software+"/actions", gin.H{"version": 1, "action": "advance", "stage": "negotiation", "note": "已完成演示", "nextStep": "评审"}, 200)
	a := salesRead[response.OpportunityView](d, "admin", care).Opportunity
	b := salesRead[response.OpportunityView](d, "admin", software).Opportunity
	c := salesRead[response.CooperationView](d, "admin", project)
	if a.State != "paused" || *a.OwnerID != d.iam.b || b.Stage != "negotiation" || *b.OwnerID != d.iam.a || c.Live != 6 || c.Cooperation.State != "running" {
		t.Fatal(a, b, c)
	}
}

func TestAuditContractS09Postgres(t *testing.T) {
	d := newSalesTest(t)
	biz := d.business("C01", "待交接甲方")
	id, supplier := auditContractDraft(d, biz, d.line("处方"))
	path := "contracts/" + id
	signAuditContract(d, path, biz, supplier)
	c := salesRead[response.ContractView](d, "a", path).Contract
	d.iam.disabled.Store(true)
	d.call("a", "GET", path, nil, 401)
	d.call("admin", "POST", "responsibilities/release-inactive", gin.H{"ownerID": d.iam.a}, 200)
	pool := salesRead[response.ListPage[response.Responsibility]](d, "admin", "responsibilities?status=unassigned")
	if pool.Total != 2 {
		t.Fatal(pool)
	}
	for _, r := range pool.Items {
		if r.OwnerID != nil || r.Version != 2 {
			t.Fatal(r)
		}
		p := "responsibilities/" + r.ID.String()
		d.call("admin", "POST", p+"/transfer", gin.H{"version": 2, "ownerID": d.iam.b, "orgID": d.iam.org}, 200)
		if left := salesRead[response.ListPage[response.Responsibility]](d, "admin", "responsibilities?status=pending"); left.Total != 1 || left.Items[0].ID != r.ID {
			t.Fatal(left)
		}
		if r.ID == c.ResponsibilityID {
			d.call("b", "GET", path, nil, 404)
		}
		d.call("b", "POST", p+"/accept", gin.H{"version": 3}, 200)
	}
	if left := salesRead[response.ListPage[response.Responsibility]](d, "admin", "responsibilities?status=pending"); left.Total != 0 {
		t.Fatal(left)
	}
	d.iam.disabled.Store(false)
	activate := gin.H{"version": 4, "action": "activate", "note": "接收后继续履约"}
	d.call("a", "POST", path+"/actions", activate, 403)
	d.call("b", "POST", path+"/actions", activate, 200)
	d.call("b", "POST", path+"/actions", gin.H{"action": "fulfill", "version": 5, "outstanding": "余款待核", "note": "已完成培训"}, 200)
	v := salesRead[response.ContractView](d, "b", path)
	if v.Contract.DrafterID != d.iam.a || *v.Contract.OwnerID != d.iam.b || v.Contract.State != "active" || v.Contract.Outstanding != "余款待核" || v.History[0].ActorID != d.iam.a || v.History[4].ActorID != d.iam.b {
		t.Fatal(v)
	}
}

func TestAuditAssistantGraphBoundsPostgres(t *testing.T) {
	d := newSalesTest(t)
	own := func(code string) string {
		return d.add("a", "businesses", gin.H{"orgID": d.iam.org, "name": code, "code": code, "evidence": "登记"})
	}
	left, right := own("LA1"), own("LA2")
	hidden := d.business("HC1", "非本人协会")
	q := evidenceInput("relationship", left, d.line("处方"), right)
	link := func(to string) {
		for _, from := range []string{left, right} {
			id := d.add("a", "relations", relationBody("association", "business", from, "business", to))
			d.call("admin", "POST", "relations/"+id+"/review", gin.H{"version": 1, "decision": "verify", "proofVersion": 1, "note": "核验"}, 200)
		}
	}
	link(hidden)
	d.call("a", "POST", "assistant/context", q, 404)
	d.call("admin", "POST", "assistant/context", q, 200)
	visible := own("VC1")
	link(visible)
	data := string(d.call("a", "POST", "assistant/context", q, 200))
	if strings.Contains(data, hidden) || strings.Contains(data, "非本人协会") || !strings.Contains(data, "VC1") {
		t.Fatal(data)
	}
}
