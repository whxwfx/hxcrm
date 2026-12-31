package app

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
)

func TestIntelVersionsPostgres(t *testing.T) {
	d := newIntelTest(t)
	first := d.record(d.article(1))
	path := intelRoot + "events/" + first.EventID.String()
	publish := func(v response.IntelReceiptView, status int) {
		t.Helper()
		d.call("admin", "POST", intelRoot+"editions/"+v.EditionID.String()+"/decisions", intelPublish(), status)
	}
	check := func(want *uuid.UUID) {
		t.Helper()
		v := getResource[response.IntelEventView](d.directoryTest, path)
		if (v.CurrentID == nil) != (want == nil) || want != nil && *want != *v.CurrentID {
			t.Fatal(v)
		}
	}
	check(nil)
	publish(first, 200)
	check(first.EditionID)
	consult := d.article(1)
	consult["kind"], consult["externalID"] = "consultation", "draft"
	d.call("admin", "POST", intelRoot+"articles", consult, 400)
	delete(consult, "effectiveAt")
	draft := d.record(consult)
	publish(draft, 200)
	check(first.EditionID)
	late := d.record(d.article(2))
	current := d.record(d.article(3))
	publish(current, 200)
	publish(late, 409)
	check(current.EditionID)
	d.call("admin", "POST", intelRoot+"editions/"+late.EditionID.String()+"/decisions", gin.H{"version": 1, "action": "reject", "note": "已被新版替代"}, 200)
	publish(late, 409)
	future := d.article(4)
	future["effectiveAt"] = time.Now().AddDate(0, 1, 0)
	publish(d.record(future), 200)
	check(current.EditionID)
	d.call("admin", "POST", intelRoot+"editions/"+current.EditionID.String()+"/decisions", gin.H{"version": 2, "action": "withdraw", "note": "发文机关撤销"}, 200)
	check(nil)
	v := getResource[response.IntelEventView](d.directoryTest, path)
	if len(v.Editions) != 5 || len(v.Decisions) != 6 || v.Decisions[0].ActorID != d.iam.admin || v.Decisions[0].RequestID == "" {
		t.Fatal(v)
	}
}

func TestIntelSourceAndReplayPostgres(t *testing.T) {
	d := newIntelTest(t)
	in := d.article(1)
	d.call("other", "POST", intelRoot+"articles", in, 404)
	in["link"] = "https://city.example.invalid/1"
	d.call("admin", "POST", intelRoot+"articles", in, 409)
	in["link"] = "https://city.example@untrusted.example/1"
	d.call("admin", "POST", intelRoot+"articles", in, 400)
	in = d.article(1)
	copy := d.newSource("copy.example", "reference")
	d.call("admin", "POST", intelRoot+"subscriptions", gin.H{"orgID": d.iam.org, "lineID": d.lineID, "sourceID": copy, "industry": "药店", "region": "永州市", "keywords": []string{"试点"}}, 409)
	in["sourceID"], in["link"] = copy, "https://copy.example/doc"
	d.call("admin", "POST", intelRoot+"articles", in, 409)
	r := d.record(d.article(1))
	conflict := d.article(1)
	conflict["body"] = "更改的处方流转试点"
	d.call("admin", "POST", intelRoot+"articles", conflict, 409)
	conflict["externalID"] = "another"
	d.call("admin", "POST", intelRoot+"articles", conflict, 409)
	conflict["documentNo"] = "另一文号"
	conflict["externalID"] = "document-1"
	d.call("admin", "POST", intelRoot+"articles", conflict, 409)
	if v := getResource[response.ListPage[response.IntelEvent]](d.directoryTest, intelRoot+"events"); v.Total != 1 {
		t.Fatal(v)
	}
	if v := getResource[response.ListPage[response.IntelArticle]](d.directoryTest, intelRoot+"events/"+r.EventID.String()+"/articles"); v.Total != 1 || v.Items[0].Body != d.article(1)["body"] {
		t.Fatal(v)
	}
	d.call("b", "POST", intelRoot+"sources/"+d.source+"/disable", nil, 403)
	d.call("admin", "POST", intelRoot+"sources/"+d.source+"/disable", nil, 200)
	d.call("admin", "POST", intelRoot+"articles", d.article(2), 409)
	d.call("admin", "POST", intelRoot+"editions/"+r.EditionID.String()+"/decisions", intelPublish(), 409)
	d.source = d.newSource("city.example", "official")
	if err := d.db.Model(&entity.IntelSource{}).Where("id=?", d.source).Update("expires_at", time.Now().Add(-time.Hour)).Error; err != nil {
		t.Fatal(err)
	}
	d.call("admin", "POST", intelRoot+"articles", d.article(2), 409)
}

func TestIntelStaleAndHandoverPostgres(t *testing.T) {
	d := newIntelTest(t)
	opp := d.pause("HQ1", "永州市", "等待试点", d.lineID, "a")
	d.pause("HQ2", "永州市", "等待试点", d.lineID, "b")
	r := d.record(d.article(1))
	path := intelRoot + "editions/" + r.EditionID.String()
	candidates := func(actor string, n int64) []response.IntelImpact {
		t.Helper()
		p := salesRead[response.ListPage[response.IntelImpact]](d.salesTest, actor, path+"/candidates")
		if p.Total != n {
			t.Fatal(p)
		}
		return p.Items
	}
	items := candidates("a", 1)
	all := candidates("admin", 2)
	d.call("a", "POST", path+"/decisions", intelPublish(all...), 409)
	d.call("admin", "POST", path+"/decisions", intelPublish(items[0], items[0]), 400)
	d.call("admin", "PATCH", "businesses/"+items[0].BusinessID.String(), gin.H{"version": 1, "name": "新名称", "evidence": "登记变更"}, 200)
	d.call("admin", "POST", path+"/decisions", intelPublish(items...), 409)
	if d.inbox("a").Total != 0 || d.inbox("b").Total != 0 {
		t.Fatal("失败事务残留")
	}
	current := candidates("a", 1)
	d.call("admin", "POST", path+"/decisions", intelPublish(current...), 200)
	if d.inbox("a").Total != 1 || d.inbox("b").Total != 0 {
		t.Fatal("通知范围")
	}
	v := salesRead[response.OpportunityView](d.salesTest, "a", "opportunities/"+opp)
	d.transfer(v.Opportunity.ResponsibilityID, 1, d.iam.b)
	for actor, want := range map[string]int64{"a": 0, "b": 1} {
		if p := salesRead[response.ListPage[response.IntelImpact]](d.salesTest, actor, path+"/impacts"); p.Total != want {
			t.Fatal(actor, p)
		}
	}
	d.call("admin", "POST", path+"/decisions", gin.H{"version": 2, "action": "withdraw", "note": "撤回通知"}, 200)
	if d.inbox("a").Total != 2 || d.inbox("b").Total != 1 || d.inbox("b").Items[0].Action != "withdraw" {
		t.Fatal("撤回未覆盖交接双方")
	}
	next := d.record(d.article(2))
	path = intelRoot + "editions/" + next.EditionID.String()
	old := candidates("admin", 2)
	d.call("b", "POST", "opportunities/"+opp+"/actions", gin.H{"version": 2, "action": "resume", "nextStep": "已恢复"}, 200)
	d.call("admin", "POST", path+"/decisions", intelPublish(old...), 409)
	candidates("admin", 1)
}

func TestIntelConcurrentPostgres(t *testing.T) {
	d := newIntelTest(t)
	d.subscribe("a", "永州市", "药店")
	post := func(path string, v gin.H) []*httptest.ResponseRecorder {
		t.Helper()
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		ch := make(chan *httptest.ResponseRecorder, 4)
		for range 4 {
			go func() { ch <- crmCall(d.h, "admin", "crm/"+intelRoot+path, string(data)) }()
		}
		var out []*httptest.ResponseRecorder
		for range 4 {
			out = append(out, <-ch)
		}
		return out
	}
	var edition uuid.UUID
	for _, r := range post("articles", d.article(1)) {
		var result response.Response[response.IntelReceiptView]
		if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &result) != nil || result.Data.EditionID == nil {
			t.Fatal(r.Body.String())
		}
		if edition != uuid.Nil && edition != *result.Data.EditionID {
			t.Fatal("并发重复版本")
		}
		edition = *result.Data.EditionID
	}
	for _, in := range []gin.H{intelPublish(), {"action": "withdraw", "version": 2, "note": "撤回"}} {
		ok := 0
		for _, r := range post("editions/"+edition.String()+"/decisions", in) {
			switch r.Code {
			case 200:
				ok++
			case 409:
			default:
				t.Fatal(r.Body.String())
			}
		}
		if ok != 1 {
			t.Fatal(ok)
		}
	}
	notices := d.inbox("a")
	if notices.Total != 2 || notices.Items[0].Action == notices.Items[1].Action {
		t.Fatal(notices)
	}
}
