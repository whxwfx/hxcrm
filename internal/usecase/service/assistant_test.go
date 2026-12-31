package service

import (
	"testing"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func TestAssistantRecommendations(t *testing.T) {
	facts := []entity.AdviceEvidence{{Kind: "business"}, {Signal: "verified edge"}, {Signal: "verified edge"}}
	for _, tc := range []struct{ tool, choice, kind string }{
		{"profile", "visit", "visit"}, {"relationship", "introduction", "todo"}, {"policy", "policy", "todo"},
		{"visit", "visit", "visit"}, {"contract", "obligation", "todo"}, {"activity", "follow", "todo"}, {"market", "review", "todo"},
	} {
		v := entity.Advice{Tool: tc.tool, Facts: facts}
		applyRecommendation(&v, spec.AssistantModelView{Refs: []int{2}, Choice: tc.choice})
		if v.Kind != tc.kind || v.Title == "" || v.State != "pending" || ((tc.tool == "policy" || tc.tool == "relationship") && len(v.Refs) != 2) {
			t.Fatal(v)
		}
	}
	for _, bad := range []spec.AssistantModelView{
		{Choice: "review"}, {Choice: "review", Refs: []int{1}}, {Choice: "review", Refs: []int{2, 2}},
		{Choice: "review", Refs: []int{4}}, {Choice: "policy", Refs: []int{2}}, {Choice: "send", Refs: []int{2}},
	} {
		v := entity.Advice{Tool: "activity", Facts: facts, State: "manual"}
		applyRecommendation(&v, bad)
		if v.State != "manual" || v.Failure == "" || v.Title != "" || len(v.Refs) != 0 {
			t.Fatal(bad)
		}
	}
}
