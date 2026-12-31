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

const intelRoot = "intelligence/"

type intelTest struct {
	*salesTest
	lineID, source string
}

func newIntelTest(t *testing.T) *intelTest {
	d := &intelTest{salesTest: newSalesTest(t)}
	d.lineID = d.line("处方")
	d.source = d.newSource("city.example", "official")
	return d
}

func (d *intelTest) newSource(host, kind string) string {
	d.t.Helper()
	return d.create(intelRoot+"sources", gin.H{"orgID": d.iam.org, "name": "模拟来源", "host": host, "kind": kind, "license": "公开可引用"})
}

func (d *intelTest) article(rev int) gin.H {
	id := fmt.Sprintf("document-%d", rev)
	return gin.H{"sourceID": d.source, "externalID": id, "issuer": "某市管理局", "documentNo": "市办 2026-01", "link": "https://city.example/" + id,
		"title": "药店处方流转", "body": fmt.Sprintf("处方流转试点 第%d版", rev), "kind": "formal", "original": true, "revision": rev, "lineID": d.lineID,
		"region": "永州市", "keywords": []string{"处方流转", "试点"}, "publishedAt": "2025-01-01T00:00:00Z", "effectiveAt": "2025-02-01T00:00:00Z"}
}

func (d *intelTest) record(in gin.H) response.IntelReceiptView {
	d.t.Helper()
	var v response.IntelReceiptView
	if err := json.Unmarshal(d.call("admin", "POST", intelRoot+"articles", in, 200), &v); err != nil || v.EventID == uuid.Nil || v.ArticleID == uuid.Nil {
		d.t.Fatal(v, err)
	}
	return v
}

func (d *intelTest) pause(code, city, reason, line, actor string) string {
	d.t.Helper()
	biz := d.create("businesses", gin.H{"orgID": d.iam.org, "code": code, "name": "样本" + code, "address": "湖南省" + city + "合成地址", "evidence": "登记"})
	id := d.opp(actor, biz, line)
	d.call(actor, "POST", "opportunities/"+id+"/actions", gin.H{"version": 1, "action": "pause", "note": reason, "reviewAt": time.Now().AddDate(0, 1, 0)}, 200)
	return id
}

func (d *intelTest) subscribe(actor, region, industry string) string {
	d.t.Helper()
	return d.add(actor, intelRoot+"subscriptions", gin.H{"orgID": d.iam.org, "sourceID": d.source, "lineID": d.lineID,
		"industry": industry, "keywords": []string{"试点", "试点"}, "region": region})
}

func (d *intelTest) inbox(actor string) response.ListPage[response.IntelNotice] {
	d.t.Helper()
	return salesRead[response.ListPage[response.IntelNotice]](d.salesTest, actor, intelRoot+"notices")
}

func intelPublish(v ...response.IntelImpact) gin.H {
	var targets []gin.H
	for _, x := range v {
		targets = append(targets, gin.H{"opportunityID": x.OpportunityID, "opportunityVersion": x.OpportunityVersion,
			"assignmentVersion": x.AssignmentVersion, "businessVersion": x.BusinessVersion})
	}
	return gin.H{"version": 1, "action": "publish", "note": "人工核对原文与辖区", "targets": targets}
}

func TestIntelS05Postgres(t *testing.T) {
	d := newIntelTest(t)
	ref := d.newSource("news.example", "reference")
	var event uuid.UUID
	for i := range 3 {
		in := d.article(1)
		key := fmt.Sprintf("copy-%d", i)
		in["externalID"], in["link"], in["sourceID"], in["original"] = key, "https://news.example/"+key, ref, false
		in["documentNo"], in["title"] = " 市办  2026-01 ", fmt.Sprintf("新消息%d", i)
		receipt := d.record(in)
		if receipt.EditionID != nil || i > 0 && receipt.EventID != event {
			t.Fatal(receipt)
		}
		event = receipt.EventID
	}
	path := intelRoot + "events/" + event.String()
	if v := getResource[response.IntelEventView](d.directoryTest, path); len(v.Editions) != 0 || v.CurrentID != nil {
		t.Fatal(v)
	}
	r := d.record(d.article(1))
	if r.EventID != event || r.EditionID == nil || d.record(d.article(1)).ArticleID != r.ArticleID {
		t.Fatal(r)
	}
	if v := getResource[response.ListPage[response.IntelArticle]](d.directoryTest, path+"/articles?pageSize=2"); v.Total != 4 || !v.IsHasMore {
		t.Fatal(v)
	}
	if v := getResource[response.ListPage[response.IntelEvent]](d.directoryTest, intelRoot+"events?region=永州市&search=市办&lineID="+d.lineID); v.Total != 1 {
		t.Fatal(v)
	}
	d.call("other", "GET", path, nil, 404)
	if v := salesRead[response.ListPage[response.IntelEvent]](d.salesTest, "other", intelRoot+"events"); v.Total != 0 {
		t.Fatal(v)
	}
	opp := d.pause("P-01", "永州市", "等待处方流转细则", d.lineID, "a")
	d.pause("P-02", "长沙市", "等待处方流转细则", d.lineID, "a")
	d.pause("P-03", "永州市", "预算不足", d.lineID, "a")
	d.pause("P-04", "永州市", "等待处方流转", d.line("其他"), "a")
	d.opp("a", d.business("P-05", "未暂停"), d.lineID)
	d.subscribe("a", "永州市", "药店")
	sub := d.subscribe("b", "永州市", "处方")
	d.subscribe("a", "永州市", "处方")
	d.subscribe("admin", "永州市", "其他行业")
	d.subscribe("admin", "长沙市", "药店")
	edition := intelRoot + "editions/" + r.EditionID.String()
	page := getResource[response.ListPage[response.IntelImpact]](d.directoryTest, edition+"/candidates")
	if page.Total != 1 || page.Items[0].OpportunityID.String() != opp || page.Items[0].Keyword != "处方流转" || page.Items[0].ReviewAt == nil {
		t.Fatal(page)
	}
	if d.inbox("a").Total != 0 {
		t.Fatal("提前通知")
	}
	decision := intelPublish(page.Items...)
	d.call("b", "POST", edition+"/decisions", decision, 403)
	d.call("other", "POST", edition+"/decisions", decision, 404)
	d.call("admin", "POST", edition+"/decisions", decision, 200)
	d.call("admin", "POST", edition+"/decisions", decision, 409)
	if d.inbox("a").Total != 1 || d.inbox("b").Total != 1 || d.inbox("admin").Total != 0 {
		t.Fatal("订阅与主责通知去重失败")
	}
	for actor, want := range map[string]int64{"a": 1, "b": 0, "other": 0} {
		impacts := salesRead[response.ListPage[response.IntelImpact]](d.salesTest, actor, edition+"/impacts")
		if impacts.Total != want {
			t.Fatal(actor, impacts)
		}
	}
	if p := salesRead[response.OpportunityView](d.salesTest, "a", "opportunities/"+opp); p.Opportunity.State != "paused" || p.Opportunity.Version != 2 {
		t.Fatal("发布改变商机")
	}
	read := intelRoot + "notices/" + d.inbox("a").Items[0].ID.String() + "/read"
	d.call("b", "POST", read, nil, 409)
	d.call("a", "POST", read, nil, 200)
	first := d.inbox("a").Items[0].ReadAt
	d.call("a", "POST", read, nil, 200)
	if first == nil || !first.Equal(*d.inbox("a").Items[0].ReadAt) {
		t.Fatal("回执重试")
	}
	d.call("a", "POST", intelRoot+"subscriptions/"+sub+"/cancel", nil, 409)
	d.call("b", "POST", intelRoot+"subscriptions/"+sub+"/cancel", nil, 200)
	r2 := d.record(d.article(2))
	if r2.EventID != event || *r2.EditionID == *r.EditionID {
		t.Fatal(r2)
	}
	view := getResource[response.IntelEventView](d.directoryTest, path)
	if len(view.Editions) != 2 || *view.CurrentID != *r.EditionID {
		t.Fatal(view)
	}
	decisionPath := intelRoot + "editions/" + r2.EditionID.String() + "/decisions"
	d.call("admin", "POST", decisionPath, intelPublish(), 200)
	view = getResource[response.IntelEventView](d.directoryTest, path)
	if *view.CurrentID != *r2.EditionID || len(view.Decisions) != 2 || d.inbox("b").Total != 1 || d.inbox("a").Total != 2 {
		t.Fatal(view)
	}
	d.call("admin", "POST", edition+"/decisions", gin.H{"action": "withdraw", "version": 2, "note": "原文撤回"}, 200)
	if d.inbox("b").Total != 2 || d.inbox("b").Items[0].Action != "withdraw" {
		t.Fatal("退订后遗漏撤回")
	}
	if *getResource[response.IntelEventView](d.directoryTest, path).CurrentID != *r2.EditionID {
		t.Fatal("撤回旧版影响新版")
	}
}
