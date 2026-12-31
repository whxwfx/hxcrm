package app

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

const suggestions = "assistant/suggestions"

type modelFunc func(spec.AssistantModelInput) spec.AssistantModelView

func (f modelFunc) Suggest(_ context.Context, in spec.AssistantModelInput) spec.AssistantModelView {
	return f(in)
}
func sampleAdvice(in spec.AssistantModelInput) spec.AssistantModelView {
	return spec.AssistantModelView{Choice: "review", Refs: []int{2}, Tokens: 82, CostMicros: 9, Model: "alias", Template: "crm-evidence-v1", Steps: 1}
}
func (d *salesTest) advice(path string, in gin.H) response.Advice {
	d.t.Helper()
	var v response.Advice
	if err := json.Unmarshal(d.call("a", "POST", path, in, 200), &v); err != nil || v.ID == uuid.Nil {
		d.t.Fatal(err, v)
	}
	return v
}
func evidenceInput(tool string, biz any, line string, id any) gin.H {
	return gin.H{"tool": tool, "businessID": biz, "lineID": line, "subjectID": id}
}
func confirmAdvice(version int) gin.H {
	return gin.H{"version": version, "action": "confirm", "note": "核实依据", "dueAt": time.Now().Add(time.Hour)}
}
func TestAssistantApprovalPostgres(t *testing.T) {
	var submitted spec.AssistantModelInput
	d := salesTestWithModel(t, modelFunc(func(in spec.AssistantModelInput) spec.AssistantModelView { submitted = in; return sampleAdvice(in) }))
	biz, line := d.business("AI1", "甲方样本"), d.line("处方")
	opp := d.opp("a", biz, line)
	input := evidenceInput("profile", biz, line, opp)
	d.call("a", "POST", "assistant/context", input, 200)
	d.call("b", "POST", suggestions, input, 404)
	raw, _ := json.Marshal(input)
	denied := crmCall(d.h, "other", "crm/"+suggestions, string(raw))
	if denied.Code != 404 || strings.Contains(denied.Body.String(), "甲方样本") || strings.Contains(denied.Body.String(), "total") || submitted.Tool != "" {
		t.Fatal(denied.Body.String())
	}
	d.call("b", "POST", suggestions, evidenceInput("contract", biz, line, opp), 403)
	v := d.advice(suggestions, input)
	if v.State != "pending" || len(v.Profile) != 1 || v.Profile[0].ID.String() != opp || v.TaskID != nil || v.ActorID != d.iam.a || v.RequestID == "" {
		t.Fatal(v)
	}
	payload, _ := json.Marshal(submitted)
	if submitted.Tool != "profile" || len(submitted.Signals) != 1 || strings.Contains(string(payload), biz) || strings.Contains(string(payload), "甲方") || strings.Contains(string(payload), "新店") {
		t.Fatal(string(payload))
	}
	path := suggestions + "/" + v.ID.String()
	d.call("admin", "GET", path, nil, 404)
	if tasks := salesRead[response.ListPage[response.SalesTask]](d, "a", "actions"); tasks.Total != 0 {
		t.Fatal(tasks)
	}
	d.iam.disabled.Store(true)
	d.call("a", "POST", path+"/decisions", confirmAdvice(1), 401)
	d.iam.disabled.Store(false)
	data, _ := json.Marshal(confirmAdvice(1))
	results := make(chan int, 4)
	for range 4 {
		go func() { results <- crmCall(d.h, "a", "crm/"+path+"/decisions", string(data)).Code }()
	}
	count := 0
	for range 4 {
		switch code := <-results; code {
		case 200:
			count++
		case 409:
		default:
			t.Fatal(code)
		}
	}
	saved := salesRead[response.Advice](d, "a", path)
	tasks := salesRead[response.ListPage[response.SalesTask]](d, "a", "actions")
	if count != 1 || saved.State != "confirmed" || saved.Version != 2 || saved.TaskID == nil || saved.DecidedBy == nil || *saved.DecidedBy != d.iam.a || tasks.Total != 1 || tasks.Items[0].ID != *saved.TaskID || tasks.Items[0].Title != v.Title {
		t.Fatal(count, saved, tasks)
	}
	usage := "assistant/usage?lineID=" + line
	if m := salesRead[response.AdviceUsageView](d, "a", usage); m.Requests != 1 || m.ModelCalls != 1 || m.Tokens != 82 || m.Confirmed != 1 || m.CostPerConfirmedMicros == nil || *m.CostPerConfirmedMicros != 9 {
		t.Fatal(m)
	}
	if m := salesRead[response.AdviceUsageView](d, "other", usage); m.Requests != 0 || m.CostPerConfirmedMicros != nil {
		t.Fatal(m)
	}
	invalidated := d.advice(path+"/decisions", gin.H{"action": "invalidate", "version": 2, "note": "依据错误"})
	if invalidated.State != "invalidated" || invalidated.TaskID == nil || *invalidated.TaskID != *saved.TaskID {
		t.Fatal(invalidated)
	}
	if m := salesRead[response.AdviceUsageView](d, "a", usage); m.Confirmed != 0 || m.CostPerConfirmedMicros != nil {
		t.Fatal(m)
	}
}

func TestAssistantRejectExpiryPostgres(t *testing.T) {
	d := salesTestWithModel(t, modelFunc(sampleAdvice))
	biz, line := d.business("AI2", "甲方"), d.line("处方")
	id := d.opp("a", biz, line)
	input := evidenceInput("profile", biz, line, id)
	path := "opportunities/" + id
	before := d.call("a", "GET", path, nil, 200)
	v := d.advice(suggestions, input)
	decisions := suggestions + "/" + v.ID.String() + "/decisions"
	rejected := d.advice(decisions, gin.H{"action": "reject", "version": 1, "note": "证据不足"})
	if rejected.State != "rejected" || rejected.TaskID != nil || string(d.call("a", "GET", path, nil, 200)) != string(before) {
		t.Fatal(rejected)
	}
	d.call("a", "POST", decisions, confirmAdvice(2), 409)
	v = d.advice(suggestions, input)
	item := suggestions + "/" + v.ID.String()
	d.call("a", "POST", path+"/actions", gin.H{"version": 1, "action": "advance", "stage": "demo", "nextStep": "谈判"}, 200)
	if expired := salesRead[response.Advice](d, "a", item); expired.State != "expired" || len(expired.Facts) > 0 || expired.Title != "" {
		t.Fatal(expired)
	}
	d.call("a", "POST", item+"/decisions", confirmAdvice(1), 409)
	current := d.advice(suggestions, input)
	o := salesRead[response.OpportunityView](d, "a", path).Opportunity
	d.transfer(o.ResponsibilityID, 1, d.iam.b)
	item = suggestions + "/" + current.ID.String()
	d.call("a", "GET", item, nil, 404)
	d.call("a", "POST", item+"/decisions", confirmAdvice(1), 404)
	d.call("b", "GET", item, nil, 404)
	if tasks := salesRead[response.ListPage[response.SalesTask]](d, "admin", "actions"); tasks.Total != 0 {
		t.Fatal(tasks)
	}
}

func TestAssistantManualPostgres(t *testing.T) {
	d := newSalesTest(t)
	biz, line := d.business("AI3", "甲方"), d.line("处方")
	id := d.opp("a", biz, line)
	input := evidenceInput("profile", biz, line, id)
	v := d.advice(suggestions, input)
	if v.State != "manual" || v.Failure != "unconfigured" || v.Steps != 0 {
		t.Fatal(v)
	}
	path := suggestions + "/" + v.ID.String()
	d.call("a", "POST", path+"/decisions", confirmAdvice(1), 409)
	manual := gin.H{"version": 1, "kind": "visit", "title": "核对上门时间"}
	for _, refs := range [][]int{{1}, {3}, {2, 2}, {}} {
		manual["refs"] = refs
		d.call("a", "POST", path+"/manual", manual, 400)
	}
	manual["refs"] = []int{2}
	pending := d.advice(path+"/manual", manual)
	if !pending.Manual || pending.State != "pending" || pending.TaskID != nil {
		t.Fatal(pending)
	}
	confirm := confirmAdvice(2)
	d.add("a", "actions", gin.H{"businessID": biz, "kind": "visit", "title": "已约", "dueAt": confirm["dueAt"]})
	d.call("a", "POST", path+"/decisions", confirm, 409)
	confirm["dueAt"] = time.Now().Add(3 * time.Hour)
	if out := d.advice(path+"/decisions", confirm); out.TaskID == nil || !out.Manual || out.Failure != "unconfigured" {
		t.Fatal(out)
	}
	input["actorID"] = d.iam.b
	d.call("a", "POST", suggestions, input, 400)
}

func TestAssistantDuringInferencePostgres(t *testing.T) {
	var change func()
	d := salesTestWithModel(t, modelFunc(func(in spec.AssistantModelInput) spec.AssistantModelView {
		if change != nil {
			change()
			return sampleAdvice(in)
		}
		return spec.AssistantModelView{Model: "alias", Template: "crm-evidence-v1", Failure: "timeout", Steps: 1}
	}))
	biz, line := d.business("AI4", "乙方"), d.line("处方")
	id := d.opp("a", biz, line)
	input := evidenceInput("profile", biz, line, id)
	change = func() {
		d.call("a", "POST", "opportunities/"+id+"/actions", gin.H{"version": 1, "action": "advance", "stage": "demo", "nextStep": "演示"}, 200)
	}
	d.call("a", "POST", suggestions, input, 409)
	change = nil
	item := d.advice(suggestions, input)
	if item.Failure != "timeout" || item.State != "manual" || item.TaskID != nil || item.Facts[1].Version != 2 {
		t.Fatal(item)
	}
	usage := salesRead[response.AdviceUsageView](d, "a", "assistant/usage?lineID="+line)
	if usage.Requests != 1 || usage.ModelCalls != 1 || usage.Confirmed != 0 {
		t.Fatal(usage)
	}
}
