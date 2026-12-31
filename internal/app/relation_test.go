package app

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
)

func relationProof(inferred bool) gin.H {
	return gin.H{"source": "合成凭证", "basis": "登记材料-1", "confidence": 90, "inferred": inferred, "discoveredAt": "2023-01-01T00:00:00Z"}
}
func relationBody(kind, fromType, from, toType, to string) gin.H {
	return gin.H{"kind": kind, "from": gin.H{"type": fromType, "id": from}, "to": gin.H{"type": toType, "id": to}, "startDate": "2020-01-01", "evidence": relationProof(false)}
}
func (d *directoryTest) verified(body gin.H) string {
	d.t.Helper()
	id := d.create("relations", body)
	d.call("a", "POST", "relations/"+id+"/review", gin.H{"version": 1, "decision": "verify", "proofVersion": 1, "note": "核验原始登记"}, 200)
	return id
}

func TestRelationS02Postgres(t *testing.T) {
	d := newDirectoryTest(t)
	left, right := d.business("L1", "甲药店"), d.business("R1", "乙药店")
	person := d.create("people", gin.H{"orgID": d.iam.org, "name": "共同出资人", "source": "登记"})
	for _, id := range []string{left, right} {
		in := relationBody("equity", "person", person, "business", id)
		in["ratioBPS"] = 7500
		d.verified(in)
		d.call("admin", "POST", "relations", in, 409)
	}
	path := "relation-paths?fromType=business&fromID=" + left + "&toType=business&toID=" + right
	graph := getResource[response.PathView](d, path)
	if len(graph.CommonShareholders) != 1 || graph.CommonShareholders[0].ID.String() != person || len(graph.Path) != 2 || len(graph.Edges) != 2 || graph.Truncated {
		t.Fatalf("common shareholder: %+v", graph)
	}
	for _, e := range graph.Edges {
		if e.Relation.Kind != "equity" || *e.Relation.RatioBPS != 7500 || e.Proof.Basis != "登记材料-1" {
			t.Fatal(e)
		}
	}
	in := relationBody("control", "person", person, "business", left)
	in["evidence"] = relationProof(true)
	in["ratioBPS"] = 8000
	d.call("admin", "POST", "relations", in, 400)
	delete(in, "ratioBPS")
	link := "relations/" + d.create("relations", in)
	pending := getResource[response.RelationView](d, link)
	if pending.Relation.State != "pending" || len(getResource[response.PathView](d, path).Edges) != 2 {
		t.Fatal("unverified control exposed")
	}
	review := gin.H{"version": 1, "proofVersion": 1, "decision": "verify", "note": "新证据已核"}
	d.call("a", "POST", link+"/review", review, 400)
	d.call("b", "POST", link+"/review", review, 403)
	direct := relationProof(false)
	direct["basis"] = "实际控制协议"
	direct["discoveredAt"] = "2024-01-01T00:00:00Z"
	d.call("admin", "POST", link+"/evidence", gin.H{"version": 1, "evidence": direct}, 200)
	d.call("a", "POST", link+"/review", review, 409)
	review["version"], review["proofVersion"] = 2, 2
	d.call("a", "POST", link+"/review", review, 200)
	v := getResource[response.RelationView](d, link)
	if len(v.Changes) != 3 || v.Relation.State != "verified" || *v.Relation.ProofVersion != 2 || v.Changes[2].ActorID != d.iam.a || v.Changes[2].RequestID == "" || !v.Changes[0].Evidence.Inferred {
		t.Fatalf("audit %+v", v)
	}
	if len(getResource[response.PathView](d, path).Edges) != 3 {
		t.Fatal("control missing")
	}
	asOf := url.QueryEscape(pending.Changes[0].CreatedAt.Format(time.RFC3339Nano))
	discovered := getResource[response.RelationView](d, link+"?discoveredBy=2023-12-31T00:00:00Z")
	if len(discovered.Changes) != 1 || discovered.Relation.State != "pending" {
		t.Fatalf("future evidence leaked %+v", discovered)
	}
	before := getResource[response.RelationView](d, link+"?asOf="+asOf)
	if len(before.Changes) != 1 || before.Relation.State != "pending" || before.Relation.ProofVersion != nil || len(getResource[response.PathView](d, path+"&asOf="+asOf).Edges) != 2 {
		t.Fatalf("history %+v", before)
	}
	if v := getResource[response.ListPage[response.Relation]](d, "relations?kind=control&state=pending&asOf="+asOf); v.Total != 1 {
		t.Fatal(v)
	}
	if v := getResource[response.PathView](d, path+"&discoveredBy=2022-12-31T00:00:00Z"); len(v.Edges) != 0 {
		t.Fatal("discovery cutoff ignored")
	}
	d.call("a", "POST", link+"/review", gin.H{"version": 3, "decision": "reject", "note": "依据已撤销"}, 200)
	if len(getResource[response.PathView](d, path).Edges) != 2 {
		t.Fatal("rejected relation remained visible")
	}
}

func TestRelationBrandsPostgres(t *testing.T) {
	d := newDirectoryTest(t)
	first, second := d.business("BA", "持有人"), d.business("BB", "加盟方")
	brand := d.create("brands", gin.H{"orgID": d.iam.org, "name": "康宁"})
	if v := getResource[response.Brand](d, "brands/"+brand); v.Name != "康宁" {
		t.Fatal(v)
	}
	if v := getResource[response.ListPage[response.Brand]](d, "brands?search=康"); v.Total != 1 {
		t.Fatal(v)
	}
	d.call("other", "GET", "brands/"+brand, nil, 404)
	d.verified(relationBody("holder", "business", first, "brand", brand))
	in := relationBody("franchise", "business", second, "brand", brand)
	in["participationScope"] = "华东直营一店"
	id := d.verified(in)
	d.call("admin", "POST", "relations/"+id+"/end", gin.H{"version": 2, "endDate": "2024-02-01", "note": "加盟到期"}, 200)
	members := "relations?nodeType=brand&nodeID=" + brand + "&on="
	if v := getResource[response.ListPage[response.Relation]](d, members+"2024-01-31"); v.Total != 2 {
		t.Fatal(v)
	}
	if v := getResource[response.ListPage[response.Relation]](d, members+"2024-02-01"); v.Total != 1 {
		t.Fatal(v)
	}
	in["startDate"] = "2024-02-01"
	d.verified(in)
	d.call("admin", "PATCH", "businesses/"+second, gin.H{"version": 1, "cancel": true, "evidence": "注销登记"}, 200)
	if v := getResource[response.ListPage[response.Relation]](d, members+time.Now().UTC().Format(time.DateOnly)); v.Total != 1 {
		t.Fatal(v)
	}
	if v := getResource[response.ListPage[response.Relation]](d, members+"2024-03-01"); v.Total != 2 {
		t.Fatal(v)
	}
	d.call("admin", "POST", "relations", in, 404)
	other := d.create("brands", gin.H{"orgID": d.iam.org, "name": "第二品牌"})
	for _, kind := range []string{"operator", "license"} {
		d.verified(relationBody(kind, "business", first, "brand", other))
	}
	if v := getResource[response.ListPage[response.Relation]](d, "relations?nodeType=business&nodeID="+first+"&pageSize=2"); v.Total != 3 || !v.IsHasMore {
		t.Fatal(v)
	}
	d.call("admin", "POST", "relations", relationBody("holder", "person", first, "brand", other), 400)
}

func TestRelationS07Postgres(t *testing.T) {
	d := newDirectoryTest(t)
	// b 有部门关系范围，但目录节点仅本人可读。
	own := func(code string) string {
		var res response.ResourceID
		if err := json.Unmarshal(d.call("b", "POST", "businesses", gin.H{"orgID": d.iam.org, "name": code, "code": code, "evidence": "test"}, 200), &res); err != nil {
			t.Fatal(err)
		}
		return res.ID.String()
	}
	left, right, club := own("C1"), own("C2"), own("CLUB")
	hidden := d.business("H1", "受限股东")
	d.verified(relationBody("association", "business", left, "business", club))
	d.verified(relationBody("association", "business", right, "business", club))
	link := d.verified(relationBody("equity", "business", hidden, "business", left))
	d.verified(relationBody("equity", "business", hidden, "business", right))
	d.verified(relationBody("equity", "business", left, "business", hidden))
	path := "relation-paths?fromType=business&fromID=" + left + "&toType=business&toID=" + right
	all := getResource[response.PathView](d, path)
	if len(all.Nodes) != 4 || len(all.Edges) != 5 || len(all.CommonShareholders) != 1 || all.Truncated {
		t.Fatal(all)
	}
	data := d.call("b", "GET", path+"&nodeLimit=3", nil, 200)
	var v response.PathView
	if json.Unmarshal(data, &v) != nil || strings.Contains(string(data), hidden) || strings.Contains(string(data), "受限股东") || len(v.Nodes) != 3 || len(v.Edges) != 2 || len(v.Path) != 2 || len(v.CommonShareholders) != 0 || v.Truncated {
		t.Fatal(string(data))
	}
	d.call("other", "GET", path, nil, 404)
	d.call("b", "GET", "relations/"+link, nil, 404)
	d.call("b", "GET", "relation-paths?fromType=business&fromID="+hidden, nil, 404)
	d.call("b", "POST", "relations", relationBody("control", "business", hidden, "business", left), 404)
	if string(d.call("b", "GET", "relations?kind=equity", nil, 200)) != string(d.call("b", "GET", "relations?kind=control", nil, 200)) {
		t.Fatal("hidden totals")
	}
	if v := getResource[response.PathView](d, path+"&nodeLimit=2"); !v.Truncated || len(v.Nodes) != 2 {
		t.Fatal(v)
	}
	for _, suffix := range []string{"&depth=4", "&nodeLimit=101", "&asOf=bad", "&on=bad"} {
		d.call("admin", "GET", path+suffix, nil, 400)
	}
	d.call("admin", "GET", "relations?nodeType=person", nil, 400)
	d.call("admin", "POST", "relations", relationBody("equity", "business", left, "business", left), 400)
	d.call("admin", "GET", "relations/"+uuid.NewString(), nil, 404)
}
