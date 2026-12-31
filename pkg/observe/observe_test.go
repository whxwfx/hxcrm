package observe

import "testing"

func TestHooksAreNoopUntilSet(t *testing.T) {
	Audit("login.success", "success")
	Login("success")
	var gotType, gotResult, gotLogin string
	SetAudit(func(eventType, result string) { gotType, gotResult = eventType, result })
	SetLogin(func(result string) { gotLogin = result })
	Audit("refresh.reuse", "failure")
	Login("blocked")
	if gotType != "refresh.reuse" || gotResult != "failure" || gotLogin != "blocked" {
		t.Fatalf("type=%q result=%q login=%q", gotType, gotResult, gotLogin)
	}
}
