package app

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type pilotBridge struct {
	calls, checks atomic.Int32
	result        string
	days          int
}

func (b *pilotBridge) Settings() spec.ChannelSettings {
	return spec.ChannelSettings{Account: "trial", Channels: []string{"phone", "sms", "email", "wechat"}, RetentionDays: b.days}
}
func (b *pilotBridge) Send(_ context.Context, in spec.DeliveryInput) spec.DeliveryView {
	b.calls.Add(1)
	return spec.DeliveryView{State: b.result, Receipt: in.ID.String()}
}
func (b *pilotBridge) Lookup(_ context.Context, id uuid.UUID) spec.DeliveryView {
	b.checks.Add(1)
	return spec.DeliveryView{State: "sent", Receipt: id.String()}
}

type pilotTest struct {
	*salesTest
	bridge                              *pilotBridge
	biz, person, phone, sms, link, line string
}

func newPilotTest(t *testing.T) *pilotTest {
	b := &pilotBridge{result: "sent", days: 3}
	d := &pilotTest{salesTest: salesTestWithBridge(t, nil, b), bridge: b}
	d.biz = d.business("PC01", "甲方")
	d.line = d.salesTest.line("处方")
	d.person = d.create("people", gin.H{"orgID": d.iam.org, "name": "联系人", "source": "本人"})
	d.link = d.create("people/"+d.person+"/affiliations", gin.H{"businessID": d.biz, "department": "运营", "title": "负责人", "startDate": "2020-01-01", "evidence": "确认"})
	d.phone = d.create("people/"+d.person+"/contacts", gin.H{"channel": "phone", "value": "000-1234", "purpose": "demo", "source": "本人同意", "expiresAt": time.Now().Add(7 * 24 * time.Hour)})
	d.sms = d.create("people/"+d.person+"/contacts", gin.H{"channel": "sms", "value": "000-1234", "purpose": "demo", "source": "同意短信", "expiresAt": time.Now().Add(7 * 24 * time.Hour)})
	return d
}

const comm = "communication/"
const rules = "automation/rules"

func postPilot[T any](d *pilotTest, user, path string, in gin.H) T {
	d.t.Helper()
	var v T
	if err := json.Unmarshal(d.call(user, "POST", path, in, 200), &v); err != nil {
		d.t.Fatal(err)
	}
	return v
}
func (d *pilotTest) input(key string) gin.H {
	return gin.H{"businessID": d.biz, "contactID": d.phone, "purpose": "demo", "channel": "phone", "externalID": key, "account": "trial", "dueAt": time.Now().Add(-time.Minute)}
}
func pilotAction(v int64, action string) gin.H {
	return gin.H{"version": v, "action": action, "note": "核对试点"}
}
func session(id uuid.UUID) string { return comm + "sessions/" + id.String() }
func (d *pilotTest) tick() {
	d.t.Helper()
	if err := d.pilot.Tick(context.Background()); err != nil {
		d.t.Fatal(err)
	}
}
func TestPilotS06Postgres(t *testing.T) {
	d := newPilotTest(t)
	q := gin.H{"value": "000-1234", "purpose": "demo"}
	if list := postPilot[[]response.CallerView](d, "a", comm+"callers", q); len(list) != 1 || list[0].ContactID.String() != d.phone {
		t.Fatal(list)
	}
	if list := postPilot[[]response.CallerView](d, "other", comm+"callers", q); len(list) != 0 {
		t.Fatal(list)
	}
	d.call("b", "POST", comm+"callers", q, 403)
	in := d.input("inbound")
	call := postPilot[response.Communication](d, "a", comm+"inbound", in)
	path := session(call.ID)
	if postPilot[response.Communication](d, "a", comm+"inbound", in).ID != call.ID {
		t.Fatal("duplicate inbound")
	}
	d.call("other", "GET", path, nil, 404)
	audio := gin.H{"audio": []byte("synthetic"), "consent": "授权单 1"}
	d.bridge.days = 0
	d.call("a", "POST", path+"/recording", audio, 412)
	d.bridge.days = 3
	postPilot[response.RecordingView](d, "a", path+"/recording", audio)
	postPilot[response.RecordingView](d, "a", path+"/transcripts", gin.H{"state": "failed", "text": "服务超时", "version": 1})
	postPilot[response.RecordingView](d, "a", path+"/transcripts", gin.H{"state": "manual", "text": "客户承诺：下周演示", "version": 2})
	if v := salesRead[response.RecordingView](d.salesTest, "a", path+"/playback"); string(v.Audio) != "synthetic" || v.Transcript != "" {
		t.Fatal(v)
	}
	d.call("a", "GET", path+"/export", nil, 403)
	if v := getResource[response.RecordingView](d.directoryTest, path+"/export"); v.Transcript != "客户承诺：下周演示" {
		t.Fatal(v)
	}
	draft := gin.H{"content": "下周演示", "promise": "安排演示", "promisorID": d.person}
	v := postPilot[response.CallSummary](d, "a", path+"/summaries", gin.H{"content": "下周演示", "fromTranscript": true})
	if v.TranscriptVersion != 3 || v.PromisorID == nil || v.PromisorID.String() != d.person || v.DueAt != nil || v.Promise != "下周演示" {
		t.Fatal(v)
	}
	if got := salesRead[response.CallSummary](d.salesTest, "a", comm+"summaries/"+v.ID.String()); got.ID != v.ID || got.Content != v.Content {
		t.Fatal(got)
	}
	d.call("other", "GET", comm+"summaries/"+v.ID.String(), nil, 404)
	review := comm + "summaries/" + v.ID.String() + "/decisions"
	decision := pilotAction(1, "approve")
	d.call("admin", "POST", review, decision, 400)
	if tasks := getResource[response.ListPage[response.SalesTask]](d.directoryTest, "actions"); tasks.Total != 0 {
		t.Fatal(tasks)
	}
	decision["dueAt"] = time.Now().Add(7 * 24 * time.Hour)
	if approved := postPilot[response.CallSummary](d, "admin", review, decision); approved.TaskID == nil || approved.State != "approved" {
		t.Fatal(approved)
	}
	d.call("admin", "POST", review, decision, 409)
	postPilot[response.RecordingView](d, "a", path+"/erase", pilotAction(3, "erase"))
	d.call("a", "GET", path+"/playback", nil, 404)
	second := postPilot[response.Communication](d, "a", comm+"inbound", d.input("second"))
	summary := postPilot[response.CallSummary](d, "a", session(second.ID)+"/summaries", draft)
	if rejected := postPilot[response.CallSummary](d, "admin", comm+"summaries/"+summary.ID.String()+"/decisions", pilotAction(1, "reject")); rejected.TaskID != nil {
		t.Fatal(rejected)
	}
	if tasks := getResource[response.ListPage[response.SalesTask]](d.directoryTest, "actions"); tasks.Total != 1 {
		t.Fatal(tasks)
	}
}
func TestPilotDeliveryPostgres(t *testing.T) {
	d := newPilotTest(t)
	in := d.input("outbound")
	call := postPilot[response.Communication](d, "a", comm+"calls", in)
	if second := postPilot[response.Communication](d, "a", comm+"calls", in); second.ID != call.ID {
		t.Fatal(second)
	}
	path := session(call.ID)
	d.bridge.result = "unknown"
	body, _ := json.Marshal(pilotAction(1, "send"))
	codes := make(chan int, 4)
	for range 4 {
		go func() { codes <- crmCall(d.h, "a", "crm/"+path+"/dispatch", string(body)).Code }()
	}
	success := 0
	for range 4 {
		switch code := <-codes; code {
		case 200:
			success++
		case 409:
		default:
			t.Fatal(code)
		}
	}
	v := salesRead[response.Communication](d.salesTest, "a", path)
	if success != 1 || v.State != "unknown" || d.bridge.calls.Load() != 1 {
		t.Fatal(v, success)
	}
	d.iam.disabled.Store(true)
	d.call("admin", "POST", "responsibilities/release-inactive", gin.H{"ownerID": d.iam.a}, 200)
	d.iam.disabled.Store(false)
	d.call("a", "POST", path+"/dispatch", pilotAction(v.Version, "retry"), 409)
	d.tick()
	done := postPilot[response.Communication](d, "a", path+"/reconcile", pilotAction(v.Version, "reconcile"))
	if done.State != "sent" || d.bridge.calls.Load() != 1 || d.bridge.checks.Load() != 1 {
		t.Fatal(done)
	}
	reply := d.input("reply")
	reply["parentID"] = call.ID
	reply["channel"] = "sms"
	reply["body"] = "已约演示"
	d.call("a", "POST", comm+"replies", reply, 404)
	reply["contactID"] = d.sms
	msg := postPilot[response.Communication](d, "a", comm+"replies", reply)
	target := session(msg.ID)
	d.call("a", "POST", target+"/dispatch", pilotAction(1, "send"), 409)
	d.call("a", "POST", target+"/reviews", pilotAction(1, "approve"), 403)
	postPilot[response.Communication](d, "admin", target+"/reviews", pilotAction(1, "approve"))
	d.iam.disabled.Store(true)
	d.tick()
	d.iam.disabled.Store(false)
	if d.bridge.calls.Load() != 1 {
		t.Fatal("disabled owner sent")
	}
	d.bridge.result = "sent"
	d.tick()
	d.tick()
	if delivered := salesRead[response.Communication](d.salesTest, "a", target); delivered.State != "sent" || d.bridge.calls.Load() != 2 {
		t.Fatal(delivered)
	}
}
func TestPilotRevocationPostgres(t *testing.T) {
	for _, why := range []string{"refused", "departure", "takeover"} {
		t.Run(why, func(t *testing.T) {
			d := newPilotTest(t)
			call := postPilot[response.Communication](d, "a", comm+"calls", d.input(why))
			path := session(call.ID)
			switch why {
			case "refused":
				d.call("admin", "PUT", "contacts/"+d.phone+"/preference", gin.H{"refused": true, "version": 1}, 200)
			case "departure":
				d.call("admin", "POST", "affiliations/"+d.link+"/end", gin.H{"endDate": "2024-02-01"}, 200)
			default:
				d.call("a", "POST", path+"/stop", pilotAction(1, "takeover"), 200)
			}
			d.tick()
			v := salesRead[response.Communication](d.salesTest, "a", path)
			if v.State != "cancelled" || v.Result != why || d.bridge.calls.Load() != 0 {
				t.Fatal(v)
			}
			d.call("a", "POST", path+"/dispatch", pilotAction(1, "send"), 409)
		})
	}
}

func TestPilotFailedDispatchPostgres(t *testing.T) {
	d := newPilotTest(t)
	bad := d.input("unknown")
	bad["account"] = "unverified"
	d.call("a", "POST", comm+"calls", bad, 412)
	in := d.input("scheduled")
	in["dueAt"] = time.Now().Add(time.Hour)
	future := postPilot[response.Communication](d, "a", comm+"calls", in)
	d.call("a", "POST", session(future.ID)+"/dispatch", pilotAction(1, "send"), 409)
	d.tick()
	if d.bridge.calls.Load() != 0 {
		t.Fatal("early dispatch")
	}
	v := postPilot[response.Communication](d, "a", comm+"calls", d.input("retry"))
	d.bridge.result = "failed"
	for _, action := range []string{"send", "retry", "retry"} {
		v = postPilot[response.Communication](d, "a", session(v.ID)+"/dispatch", pilotAction(v.Version, action))
		if v.State != "failed" {
			t.Fatal(v)
		}
		d.tick()
	}
	d.call("a", "POST", session(v.ID)+"/dispatch", pilotAction(v.Version, "retry"), 409)
	if d.bridge.calls.Load() != 3 {
		t.Fatal(d.bridge.calls.Load())
	}
}

func TestPilotRetentionPostgres(t *testing.T) {
	d := newPilotTest(t)
	call := postPilot[response.Communication](d, "a", comm+"inbound", d.input("retention"))
	path := session(call.ID)
	postPilot[response.RecordingView](d, "a", path+"/recording", gin.H{"audio": []byte("synthetic"), "consent": "许可"})
	d.call("other", "GET", path+"/playback", nil, 404)
	d.call("other", "GET", path+"/export", nil, 404)
	if err := d.db.Exec("UPDATE crm_call_recordings SET expires_at=now() WHERE communication_id=?", call.ID).Error; err != nil {
		t.Fatal(err)
	}
	d.call("a", "GET", path+"/playback", nil, 404)
	d.tick()
	var n int64
	if err := d.db.Table("crm_call_recordings").Count(&n).Error; err != nil || n != 0 {
		t.Fatal(n, err)
	}
	d.call("a", "GET", path, nil, 200)
}
