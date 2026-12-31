package app

import (
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
)

func TestSalesMeetingAndActionsPostgres(t *testing.T) {
	d := newSalesTest(t)
	biz := d.business("S-81", "两项目会议")
	left, right := d.opp("a", biz, d.line("处方")), d.opp("b", biz, d.line("长护险"))
	second := salesRead[response.OpportunityView](d, "b", "opportunities/"+right).Opportunity
	path := "responsibilities/" + second.ResponsibilityID.String() + "/members"
	member := gin.H{"version": 1, "userID": d.iam.a}
	d.call("admin", "POST", path, member, 200)
	who := d.create("people", gin.H{"orgID": d.iam.org, "name": "参会人", "source": "登记"})
	now := time.Now().UTC()
	event := d.add("a", "activities", gin.H{"businessID": biz, "kind": "meeting", "summary": "合作计划", "objection": "预算", "opportunityIDs": []string{left, right}, "participants": []string{who}, "occurredAt": now.Add(-time.Hour)})
	detail := "activities/" + event
	file := d.add("a", detail+"/attachments", gin.H{"name": "记录.txt", "purpose": "复核", "content": []byte("minutes"), "expiresAt": now.Add(2 * time.Hour)})
	if data := salesRead[response.AttachmentView](d, "a", "attachments/"+file); string(data.Content) != "minutes" {
		t.Fatal(data)
	}
	meetings := salesRead[response.ListPage[response.ActivityView]](d, "a", "activities?businessID="+biz)
	if meetings.Total != 1 || len(meetings.Items[0].OpportunityIDs) != 2 || len(meetings.Items[0].Attachments) != 1 {
		t.Fatalf("meeting %+v", meetings)
	}
	partial := d.call("b", "GET", detail, nil, 200)
	if strings.Contains(string(partial), left) || strings.Contains(string(partial), "预算") || strings.Contains(string(partial), who) || strings.Contains(string(partial), "记录.txt") || !strings.Contains(string(partial), right) {
		t.Fatal(string(partial))
	}
	d.call("b", "GET", "attachments/"+file, nil, 404)
	if v := salesRead[response.ListPage[response.ActivityView]](d, "b", "activities?opportunityID="+left); v.Total != 0 {
		t.Fatal(v)
	}
	for _, title := range []string{"补充材料", "安排培训"} {
		d.add("a", "actions", gin.H{"kind": "commitment", "businessID": biz, "activityID": event, "title": title, "dueAt": now.Add(time.Hour)})
	}
	tasks := salesRead[response.ListPage[response.SalesTask]](d, "a", "actions?activityID="+event)
	if tasks.Total != 2 {
		t.Fatal(tasks)
	}
	first := "actions/" + tasks.Items[0].ID.String()
	d.call("a", "POST", first+"/status", gin.H{"version": 1, "action": "start"}, 200)
	d.call("a", "POST", first+"/status", gin.H{"version": 2, "action": "complete"}, 200)
	if v := salesRead[response.ListPage[response.SalesTask]](d, "a", "actions?state=open&activityID="+event); v.Total != 1 || v.Items[0].ID != tasks.Items[1].ID {
		t.Fatal(v)
	}
	d.call("a", "POST", "actions/"+tasks.Items[1].ID.String()+"/status", gin.H{"version": 1, "action": "complete"}, 200)
	member["remove"] = true
	d.call("admin", "POST", path, member, 200)
	d.call("a", "GET", "opportunities/"+right, nil, 404)
	d.call("a", "GET", "attachments/"+file, nil, 404)
	d.call("a", "GET", first, nil, 404)
	if n, err := d.reminders.Run(t.Context(), now.Add(3*time.Hour)); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	d.call("admin", "GET", "attachments/"+file, nil, 404)
}

func TestSalesCustomerS09S10Postgres(t *testing.T) {
	d := newSalesTest(t)
	biz := d.business("S-91", "历史客户")
	line := d.line("处方")
	other := d.line("软件")
	body := gin.H{"businessID": biz, "lineID": line, "tier": "A", "ownerID": d.iam.a, "proofType": "historical"}
	d.call("admin", "POST", "customers", body, 400)
	body["evidence"] = "历史收款单"
	d.call("a", "POST", "customers", body, 403)
	customer := d.create("customers", body)
	d.call("admin", "POST", "customers", body, 409)
	p := "customers/" + customer
	d.call("admin", "POST", p+"/actions", gin.H{"version": 1, "action": "verify", "lineID": other, "proofType": "exception", "evidence": "已核准", "note": "新增软件"}, 200)
	d.call("admin", "POST", p+"/actions", gin.H{"version": 2, "action": "pause", "lineID": line, "note": "暂缓"}, 200)
	d.call("admin", "POST", p+"/actions", gin.H{"version": 3, "action": "end", "lineID": other, "note": "终止软件"}, 200)
	v := salesRead[response.CustomerView](d, "a", p)
	if v.Customer.State != "active" || len(v.Lines) != 2 {
		t.Fatal(v)
	}
	d.call("b", "GET", p, nil, 404)
	activity := "activities/" + d.add("a", "activities", gin.H{"businessID": biz, "customerID": customer, "kind": "visit", "summary": "旧活动署名", "occurredAt": time.Now().Add(-time.Hour)})
	d.iam.disabled.Store(true)
	d.call("a", "GET", p, nil, 401)
	d.call("admin", "POST", "responsibilities/release-inactive", gin.H{"ownerID": d.iam.a}, 200)
	d.transfer(v.Customer.ResponsibilityID, 2, d.iam.b)
	d.iam.disabled.Store(false)
	d.call("a", "GET", p, nil, 404)
	d.call("a", "GET", activity, nil, 404)
	if v := salesRead[response.ActivityView](d, "b", activity); v.Activity.AuthorID != d.iam.a || v.Activity.Summary != "旧活动署名" {
		t.Fatal(v)
	}
	d.call("admin", "POST", p+"/actions", gin.H{"version": 4, "action": "end", "lineID": line, "note": "最后一项结束"}, 200)
	d.call("admin", "PATCH", "businesses/"+biz, gin.H{"version": 1, "name": "更名后", "evidence": "原主体"}, 200)
	v = salesRead[response.CustomerView](d, "b", p)
	if v.Customer.State != "historical" || v.Customer.BusinessID.String() != biz || *v.Customer.OwnerID != d.iam.b || len(v.History) != 5 {
		t.Fatal(v)
	}
}

func TestSalesWorkbenchPostgres(t *testing.T) {
	d := newSalesTest(t)
	biz := d.business("S-14", "站内通知")
	now := time.Now().UTC()
	task := d.add("a", "actions", gin.H{"businessID": biz, "kind": "visit", "title": "跟进", "dueAt": now.Add(-time.Minute)})
	v := salesRead[response.SalesTaskView](d, "a", "actions/"+task)
	if !v.Task.Overdue {
		t.Fatal(v)
	}
	d.call("a", "PUT", "reminder-settings", gin.H{"frequency": "off"}, 200)
	if n, err := d.reminders.Run(t.Context(), now); n != 0 || err != nil {
		t.Fatal(n, err)
	}
	d.call("a", "PUT", "reminder-settings", gin.H{"frequency": "daily", "offsetMinutes": 480}, 200)
	pref := salesRead[response.ReminderSetting](d, "a", "reminder-settings")
	if pref.Frequency != "daily" {
		t.Fatal(pref)
	}
	type result struct {
		n   int64
		err error
	}
	ch := make(chan result, 2)
	for range 2 {
		go func() { n, err := d.reminders.Run(t.Context(), now); ch <- result{n, err} }()
	}
	x, y := <-ch, <-ch
	if x.err != nil || y.err != nil || x.n+y.n != 1 {
		t.Fatalf("deliver %d %d %v %v", x.n, y.n, x.err, y.err)
	}
	inbox := salesRead[response.ListPage[response.SalesNotice]](d, "a", "inbox")
	if inbox.Total != 1 {
		t.Fatal(inbox)
	}
	p := "inbox/" + inbox.Items[0].ID.String()
	d.call("b", "GET", p+"/target", nil, 404)
	d.call("a", "GET", p+"/target", nil, 200)
	d.call("a", "POST", p+"/read", nil, 200)
	d.call("a", "POST", p+"/read", nil, 200)
	desk := salesRead[response.WorkbenchView](d, "a", "workbench?overdue=true")
	if desk.Open != 1 || desk.Unread != 0 || desk.Overdue != 1 || desk.Tasks.Total != 1 || desk.Tasks.Items[0].State != "open" {
		t.Fatal(desk)
	}
	if n, err := d.reminders.Run(t.Context(), now.Add(24*time.Hour)); n != 1 || err != nil {
		t.Fatal(n, err)
	}
	d.transfer(v.Task.ResponsibilityID, 1, d.iam.b)
	d.call("a", "GET", p+"/target", nil, 404)
	d.call("a", "GET", "actions/"+task, nil, 404)
	if v := salesRead[response.ListPage[response.SalesNotice]](d, "a", "inbox"); v.Total != 0 {
		t.Fatal(v)
	}
	if n, err := d.reminders.Run(t.Context(), now.Add(25*time.Hour)); n != 1 || err != nil {
		t.Fatal(n, err)
	}
	d.call("b", "POST", "actions/"+task+"/status", gin.H{"version": 1, "action": "complete"}, 200)
	if n, err := d.reminders.Run(t.Context(), now.Add(49*time.Hour)); n != 0 || err != nil {
		t.Fatal(n, err)
	}
}
