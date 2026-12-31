package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo/persistent/store"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

func (d *directoryTest) source() string {
	d.t.Helper()
	return d.create("import-sources", gin.H{"orgID": d.iam.org, "name": "试点名单", "permission": "合成样本", "purpose": "内部测试", "expiresAt": time.Now().Add(time.Hour), "mapping": gin.H{"name": "名称", "code": "代码", "address": "地址", "phone": "电话"}})
}

func (d *directoryTest) preview(src string, rows []gin.H) string {
	d.t.Helper()
	id := d.create("imports/preview", gin.H{"sourceID": src, "collectedAt": time.Now().Add(-time.Minute), "rows": rows})
	return "imports/" + id
}

func (d *directoryTest) step() {
	d.t.Helper()
	processed, err := d.worker.Step(d.t.Context())
	if err != nil || !processed {
		d.t.Fatalf("worker step processed=%t err=%v", processed, err)
	}
}

func (d *directoryTest) commit(path string) {
	d.t.Helper()
	d.call("admin", "POST", path+"/commit", nil, 200)
	d.step()
}

func TestImportReviewRollbackPostgres(t *testing.T) {
	d := newDirectoryTest(t)
	src := d.source()
	d.call("admin", "POST", "imports/preview", gin.H{"sourceID": src, "collectedAt": time.Now().Add(-time.Minute), "rows": []gin.H{{"隐私": "禁止列"}}}, 400)
	id := d.business("S-100", "公司")
	path := d.preview(src, []gin.H{
		{"名称": "公司", "代码": "S-100", "电话": "100"},
		{"名称": "新建", "代码": "S-101"},
		{"名称": "缺码"},
		{"名称": "同码冲突", "代码": "S-102"},
		{"名称": "同码冲突2", "代码": "S-102"},
		{"名称": "后续手改", "代码": "S-103"},
		{"名称": "后续引用", "代码": "S-104"},
		{"名称": "无效", "代码": "%"},
	})
	d.call("other", "GET", path+"/rows", nil, 404)
	d.call("other", "POST", path+"/commit", nil, 409)
	if v := getResource[response.ImportView](d, path); v.Batch.State != "preview" || v.Counts["review"] != 3 || v.Counts["create"] != 3 || v.Counts["update"] != 1 || v.Counts["failed"] != 1 {
		t.Fatalf("plan %+v", v)
	}
	d.commit(path)
	d.call("admin", "POST", path+"/commit", nil, 409)
	if getResource[response.BusinessView](d, "businesses/"+id).Business.Phone != "100" {
		t.Fatal("empty field not filled")
	}
	review := gin.H{"rowNo": 3, "decision": "link", "businessID": id, "version": 2, "evidence": "对应主体已核验"}
	d.call("admin", "POST", path+"/review", review, 403)
	d.call("a", "POST", path+"/review", review, 200)
	d.call("a", "POST", path+"/review", review, 409)
	rows := getResource[response.ListPage[response.ImportRow]](d, path+"/rows")
	if len(rows.Items) != 8 || rows.Items[2].ReviewedBy == nil || *rows.Items[2].ReviewedBy != d.iam.a || rows.Items[2].Result != "skip" {
		t.Fatalf("review %+v", rows.Items)
	}
	d.call("admin", "PATCH", "businesses/"+rows.Items[5].BusinessID.String(), gin.H{"version": 1, "phone": "人工确认", "evidence": "核实"}, 200)
	d.create("businesses/"+rows.Items[6].BusinessID.String()+"/qualifications", gin.H{"kind": "资质", "number": "A", "evidence": "test", "validFrom": "2024-01-01"})
	impact := getResource[response.RollbackView](d, path+"/rollback-impact")
	if impact.Affected != 4 || impact.Blocked != 2 || impact.LaterChanges != 1 || impact.Qualifications != 1 {
		t.Fatalf("impact %+v", impact)
	}
	d.call("admin", "POST", path+"/rollback", nil, 200)
	d.call("admin", "POST", path+"/rollback", nil, 409)
	if getResource[response.BusinessView](d, "businesses/"+id).Business.Phone != "" {
		t.Fatal("previous version not restored")
	}
	d.call("admin", "GET", "businesses/"+rows.Items[1].BusinessID.String(), nil, 404)
	if v := getResource[response.ListPage[response.ImportRow]](d, path+"/rows?result=rollback_review"); v.Total != 2 {
		t.Fatal("rollback references not protected")
	}
	if v := getResource[response.BusinessView](d, "businesses/"+rows.Items[5].BusinessID.String()); v.Business.Phone != "人工确认" {
		t.Fatal("manual change lost")
	}
}

func TestImportAuthorizationPostgres(t *testing.T) {
	d := newDirectoryTest(t)
	src := d.source()
	path := d.preview(src, []gin.H{{"名称": "测试", "代码": "T-01"}})
	d.call("admin", "POST", path+"/commit", nil, 200)
	d.iam.disabled.Store(true)
	d.step()
	d.iam.disabled.Store(false)
	if v := getResource[response.ImportView](d, path); v.Batch.State != "paused" || v.Batch.Processed != 0 {
		t.Fatal("revoked job advanced")
	}
	d.business("T-01", "名称变化")
	d.commit(path)
	rows := getResource[response.ListPage[response.ImportRow]](d, path+"/rows")
	if rows.Items[0].Result != "review" || rows.Items[0].Reason != "target_changed" {
		t.Fatal("stale preview applied")
	}
	if err := d.db.Exec("UPDATE crm_import_sources SET expires_at=now()").Error; err != nil {
		t.Fatal(err)
	}
	if len(getResource[response.ListPage[response.ImportRow]](d, path+"/rows").Items[0].Raw) > 0 {
		t.Fatal("expired raw visible")
	}
	if err := d.worker.Cleanup(t.Context()); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := d.db.Table("crm_import_rows").Where("raw <> '{}'::jsonb").Count(&count).Error; err != nil || count != 0 {
		t.Fatal("retention failed")
	}
}

func TestImportS01TwentyThousandPostgres(t *testing.T) {
	d := newDirectoryTest(t)
	src := d.source()
	rows := make([]gin.H, 20000)
	for i := range rows {
		rows[i] = gin.H{"名称": fmt.Sprintf("模拟药店%05d", i), "代码": fmt.Sprintf("TEST%014d", i), "电话": "000"}
	}
	rows[1]["名称"] = rows[0]["名称"]
	rows[19997] = gin.H{"名称": "待补码"}
	rows[19998] = gin.H{"名称": ""}
	rows[19999] = rows[0]
	first := d.preview(src, rows)
	d.commit(first)
	d.call("admin", "POST", first+"/cancel", nil, 200)
	if v := getResource[response.ImportView](d, first); v.Batch.Processed != 500 || v.Batch.State != "paused" || v.Counts["pending"] != 19500 {
		t.Fatalf("cancel %+v", v)
	}
	if ok, err := d.worker.Step(t.Context()); ok || err != nil {
		t.Fatal("cancelled batch progressed")
	}
	d.call("admin", "POST", first+"/commit", nil, 200)
	// 换一个全新 worker 实例，只依赖持久化游标继续。
	d.worker = usecase.NewImportWorker(store.NewImportQueue(d.db), store.NewImportMatcher(d.db), d.iam, d.iam)
	for range 39 {
		d.step()
	}
	check := func(path string, create, skip, review int64) {
		t.Helper()
		v := getResource[response.ImportView](d, path)
		t.Logf("repeat=%t processed=%d counts=%v", v.Repeat, v.Batch.Processed, v.Counts)
		if v.Batch.State != "completed" || v.Batch.Processed != 20000 || v.Counts["create"] != create || v.Counts["skip"] != skip || v.Counts["review"] != review || v.Counts["failed"] != 1 || v.Repeat != (path != first) {
			t.Fatalf("totals %+v", v)
		}
		if v := getResource[response.ListPage[response.Business]](d, "businesses?pageSize=1"); v.Total != 19997 {
			t.Fatalf("businesses %d", v.Total)
		}
		var checked int64
		if err := d.db.Table("crm_import_rows").Where("batch_id=? AND result<>'' AND row_no BETWEEN 1 AND 20000", v.Batch.ID).Count(&checked).Error; err != nil || checked != 20000 {
			t.Fatalf("missing results: %d, %v", checked, err)
		}
	}
	check(first, 19997, 1, 1)
	lead := getResource[response.ListPage[response.ImportRow]](d, first+"/rows?pageSize=1").Items[0]
	business := "businesses/" + lead.BusinessID.String()
	d.call("admin", "PATCH", business, gin.H{"version": 1, "phone": "人工更新", "evidence": "本人核实"}, 200)
	second := d.preview(src, rows)
	d.call("admin", "POST", second+"/commit", nil, 200)
	// 以与生产相同的后台循环完成重导。
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { defer close(done); runImports(ctx, d.worker) }()
	defer func() { cancel(); <-done }()
	deadline := time.Now().Add(2 * time.Minute)
	for {
		v := getResource[response.ImportView](d, second)
		if v.Batch.State == "completed" {
			break
		}
		if v.Batch.State != "processing" || time.Now().After(deadline) {
			b, _ := json.Marshal(v)
			t.Fatalf("batch stalled: %s", b)
		}
		time.Sleep(150 * time.Millisecond)
	}
	check(second, 0, 19997, 2)
	if v := getResource[response.BusinessView](d, business); v.Business.Phone != "人工更新" || len(v.Revisions) != 2 {
		t.Fatal("manual phone overwritten")
	}
}

func TestImportCSVAndConcurrentWorkersPostgres(t *testing.T) {
	d := newDirectoryTest(t)
	src := d.source()
	req := httptest.NewRequest("POST", "/api/v1/crm/imports/preview-csv?sourceID="+src+"&collectedAt=2025-01-01T00:00:00Z", strings.NewReader("名称,代码\n样本一,TEST-001\n样本二,TEST-002\n"))
	req.Header.Set("Authorization", "Bearer admin")
	req.Header.Set("Content-Type", "text/csv")
	res := httptest.NewRecorder()
	d.h.ServeHTTP(res, req)
	var v response.Response[response.ResourceID]
	if res.Code != 200 || json.Unmarshal(res.Body.Bytes(), &v) != nil {
		t.Fatal(res.Body.String())
	}
	path := "imports/" + v.Data.ID.String()
	d.call("admin", "POST", path+"/commit", nil, 200)
	done := make(chan error, 2)
	for range 2 {
		go func() { _, err := d.worker.Step(t.Context()); done <- err }()
	}
	for range 2 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if got := getResource[response.ImportView](d, path); got.Batch.Processed != 2 || got.Counts["create"] != 2 {
		t.Fatalf("concurrent workers: %+v", got)
	}
	second := d.preview(src, []gin.H{{"名称": "更名样本", "代码": "TEST-001"}})
	d.commit(second)
	row := getResource[response.ListPage[response.ImportRow]](d, second+"/rows").Items[0]
	if row.Reason != "name_conflict" || row.BusinessID == nil {
		t.Fatal("missing name conflict")
	}
	d.call("a", "POST", second+"/review", gin.H{"rowNo": 1, "decision": "apply", "businessID": row.BusinessID, "version": 1, "evidence": "人工核实更名"}, 200)
	if got := getResource[response.ListPage[response.Business]](d, "businesses?search=样本一"); got.Total != 1 || got.Items[0].Name != "更名样本" {
		t.Fatal("name history lost")
	}
}
