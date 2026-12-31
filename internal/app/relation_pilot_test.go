package app

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
)

// 两组各一万主体。第一组只连接近邻，第二组跨距不同，三层超过节点上限。
func TestRelationPathPilotPostgres(t *testing.T) {
	d := newDirectoryTest(t)
	if err := d.db.Exec(`INSERT INTO crm_businesses(id,org_id,owner_id,name,code,address,phone,phone_locked,address_locked,status,version,created_at,updated_at)
 SELECT md5(n::text)::uuid,?,?, '合成主体'||n,'B'||n,'','',false,false,'active',1,now(),now() FROM generate_series(0,19999) n`, d.iam.org, d.iam.admin).Error; err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		`INSERT INTO crm_relations(id,org_id,owner_id,from_type,from_id,to_type,to_id,kind,participation_scope,start_date,discovered_at,state,version,proof_version,created_at)
 SELECT gen_random_uuid(),org_id,owner_id,'business',id,'business',
 md5((CASE WHEN n<10000 THEN (n+k)%10000 ELSE 10000+(n+step)%10000 END)::text)::uuid,
 'association','','2020-01-01',now(),'verified',2,1,now()
 FROM (SELECT *,substr(code,2)::int AS n FROM crm_businesses) b CROSS JOIN unnest(ARRAY[1,9,81,729,4317]) WITH ORDINALITY AS offsets(step,k)`,
		`INSERT INTO crm_relation_changes(relation_id,version,action,state,note,source,basis,confidence,inferred,discovered_at,actor_id,request_id,created_at)
 SELECT id,1,'register','pending','','合成样本','成员表',90,false,discovered_at,owner_id,'pilot',created_at FROM crm_relations`,
		`INSERT INTO crm_relation_changes(relation_id,version,action,state,proof_version,note,source,basis,confidence,inferred,actor_id,request_id,created_at)
 SELECT id,2,'verify','verified',1,'已核','','',0,false,owner_id,'pilot',created_at FROM crm_relations`,
		"ANALYZE crm_businesses", "ANALYZE crm_relations", "ANALYZE crm_relation_changes",
	} {
		if err := d.db.Exec(sql).Error; err != nil {
			t.Fatal(err)
		}
	}
	var ids []string
	if err := d.db.Raw("SELECT md5((i+offset_id)::text)::uuid::text FROM generate_series(0,49) i CROSS JOIN unnest(ARRAY[0,10000]) offset_id ORDER BY i,offset_id").Scan(&ids).Error; err != nil || len(ids) != 100 {
		t.Fatalf("pilot ids: %v %d", err, len(ids))
	}
	type sample struct {
		duration      time.Duration
		truncated, ok bool
	}
	results := make(chan sample, 100)
	for worker := range 10 {
		go func() {
			for j := range 10 {
				i := worker*10 + j
				start := time.Now()
				r := crmCall(d.h, "admin", "crm/relation-paths?fromType=business&fromID="+ids[i]+"&depth=3&nodeLimit=100", "")
				var out response.Response[response.PathView]
				ok := r.Code == 200 && json.Unmarshal(r.Body.Bytes(), &out) == nil
				v := out.Data
				ok = ok && len(v.Edges) > 0 && len(v.Edges) <= 300 && (i%2 == 0 && !v.Truncated && len(v.Nodes) == 31 || i%2 == 1 && v.Truncated && len(v.Nodes) == 100)
				results <- sample{time.Since(start), v.Truncated, ok}
			}
		}()
	}
	var times []time.Duration
	truncated, bad := 0, 0
	for range 100 {
		s := <-results
		if !s.ok {
			bad++
		}
		if s.truncated {
			truncated++
		}
		times = append(times, s.duration)
	}
	slices.Sort(times)
	t.Logf("20k businesses, 100k relations, concurrency 10, depth 3, caps 100 nodes / 300 edges, truncated %d/100, p95=%v max=%v", truncated, times[94], times[99])
	if bad != 0 || truncated != 50 {
		t.Fatalf("unexpected graph results: bad=%d truncated=%d", bad, truncated)
	}
}
