package app

import (
	"encoding/json"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/app/migrates"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
)

func TestRelationRollbackConcurrencyPostgres(t *testing.T) {
	d := newDirectoryTest(t)
	if applied, _, err := migrates.Apply(d.db); err != nil || len(applied) != 0 {
		t.Fatalf("migration replay %v %v", applied, err)
	}
	batch := d.preview(d.source(), []gin.H{{"名称": "出资方", "代码": "I-1"}, {"名称": "被投方", "代码": "I-2"}})
	d.commit(batch)
	rows := getResource[response.ListPage[response.ImportRow]](d, batch+"/rows").Items
	body := relationBody("equity", "business", rows[0].BusinessID.String(), "business", rows[1].BusinessID.String())
	run := func(path string, in gin.H) {
		t.Helper()
		data, err := json.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}
		status := make(chan int, 2)
		for range 2 {
			go func() { status <- crmCall(d.h, "admin", "crm/"+path, string(data)).Code }()
		}
		a, b := <-status, <-status
		if !((a == 409 && b == 200) || (b == 409 && a == 200)) {
			t.Fatalf("concurrent %s: %d %d", path, a, b)
		}
	}
	run("relations", body)
	link := "relations/" + getResource[response.ListPage[response.Relation]](d, "relations").Items[0].ID.String()
	run(link+"/review", gin.H{"version": 1, "proofVersion": 1, "decision": "verify", "note": "核过"})
	if v := getResource[response.RelationView](d, link); len(v.Changes) != 2 || v.Relation.Version != 2 {
		t.Fatal(v)
	}
	if impact := getResource[response.RollbackView](d, batch+"/rollback-impact"); impact.Blocked != 2 {
		t.Fatal(impact)
	}
	d.call("admin", "POST", batch+"/rollback", nil, 200)
	d.call("admin", "GET", link, nil, 200)
	if page := getResource[response.ListPage[response.ImportRow]](d, batch+"/rows?result=rollback_review"); page.Total != 2 {
		t.Fatal(page)
	}
}

func TestRelationValidationPostgres(t *testing.T) {
	d := newDirectoryTest(t)
	left, right := d.business("K1", "甲"), d.business("K2", "乙")
	for k, v := range map[string]any{"ratioBPS": 10001, "kind": "holder", "actorID": d.iam.a, "endDate": "2019-12-01", "participationScope": "非法", "evidence": gin.H{}, "startDate": "bad"} {
		in := relationBody("equity", "business", left, "business", right)
		in[k] = v
		d.call("admin", "POST", "relations", in, 400)
	}
	for k, v := range map[string]any{"inferred": nil, "basis": " ", "confidence": 101, "discoveredAt": "2999-01-01T00:00:00Z"} {
		in := relationBody("equity", "business", left, "business", right)
		in["evidence"].(gin.H)[k] = v
		d.call("admin", "POST", "relations", in, 400)
	}
	d.call("invalid", "GET", "relations", nil, 401)
	d.call("restricted", "GET", "relations", nil, 403)
	d.call("degraded", "GET", "relations", nil, 503)
	d.call("admin", "GET", "relations?state=bad", nil, 400)
	d.call("admin", "GET", "relation-paths", nil, 400)
	if v := getResource[response.ListPage[response.Relation]](d, "relations"); v.Total != 0 {
		t.Fatal(v)
	}
}
