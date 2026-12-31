package service

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

type AssistantAnalysis struct {
	facts    repo.AssistantFacts
	graph    repo.GraphReader
	policies repo.PolicyReader
	model    repo.AssistantModel
	advice   repo.AdviceStore
}

func NewAssistantAnalysis(f repo.AssistantFacts, g repo.GraphReader, p repo.PolicyReader, m repo.AssistantModel, d repo.AdviceStore) *AssistantAnalysis {
	return &AssistantAnalysis{f, g, p, m, d}
}

func (s *AssistantAnalysis) contextFor(ctx context.Context, a spec.AccessScope, in spec.AssistantInput) (*spec.AssistantContextView, []uuid.UUID, error) {
	switch in.Tool {
	case "profile", "visit", "contract", "market", "activity", "policy", "relationship":
	default:
		return nil, nil, invalid()
	}
	if in.SubjectID == uuid.Nil || in.BusinessID == uuid.Nil || in.LineID == uuid.Nil ||
		(in.Tool == "policy") != (in.OpportunityID != nil) || in.OpportunityID != nil && *in.OpportunityID == uuid.Nil {
		return nil, nil, invalid()
	}
	g, err := assistantPermissions(ctx, s.policies, a, in.Tool, false)
	if err != nil {
		return nil, nil, err
	}
	var path []uuid.UUID
	if in.Tool == "relationship" {
		result, err := NewPathLookup(s.graph).Explore(ctx, *g.Relations, spec.PathQuery{
			From: spec.NodeRef{Type: "business", ID: in.BusinessID}, To: spec.NodeRef{Type: "business", ID: in.SubjectID},
			Depth: maxPathDepth, NodeLimit: maxGraphNodes})
		if err != nil {
			return nil, nil, err
		}
		path = result.Path
		if len(path) == 0 {
			return nil, nil, ecode.E("Advice", ecode.ErrCodeNotFound, "", nil)
		}
	}
	v, err := s.facts.Load(ctx, g, in, path)
	return v, path, ecode.Wrap("AssistantFacts", "", err)
}
func (s *AssistantAnalysis) Preview(ctx context.Context, a spec.AccessScope, in spec.AssistantInput) (*spec.AssistantContextView, error) {
	v, _, err := s.contextFor(ctx, a, in)
	return v, err
}

func (s *AssistantAnalysis) Generate(ctx context.Context, a spec.AccessScope, in spec.AssistantInput) (*entity.Advice, error) {
	v, path, err := s.contextFor(ctx, a, in)
	if err != nil {
		return nil, err
	}
	input := spec.AssistantModelInput{Tool: in.Tool}
	for i, f := range v.Facts {
		if i > 0 && f.Signal != "" {
			input.Signals = append(input.Signals, fmt.Sprintf("%d %s", i+1, f.Signal))
		}
	}
	if len(input.Signals) == 0 {
		return nil, stale()
	}
	result := s.model.Suggest(ctx, input)
	item := &entity.Advice{ID: uuid.New(), ActorID: a.ActorID, OrgID: v.OrgID, RequestID: a.RequestID,
		Tool: in.Tool, BusinessID: in.BusinessID, LineID: in.LineID, SubjectID: in.SubjectID, OpportunityID: in.OpportunityID,
		Facts: v.Facts, Path: path, Model: result.Model, Template: result.Template, Tokens: result.Tokens, Steps: result.Steps,
		CostMicros: result.CostMicros, Failure: result.Failure, State: "manual", CreatedAt: time.Now().UTC(), Version: 1}
	if result.Failure == "" {
		applyRecommendation(item, result)
	}
	// 推理期间可能发生撤权或转派。写入前刷新权限，事务内重读关联事实。
	write, err := salesGrant(ctx, s.policies, assistantPolicy(a.ActorID, "generate"))
	if err != nil {
		return nil, err
	}
	write.RequestID = a.RequestID
	write.Read, err = salesGrant(ctx, s.policies, assistantPolicy(a.ActorID, "read"))
	if err != nil {
		return nil, err
	}
	a = *write
	g, err := assistantPermissions(ctx, s.policies, a, in.Tool, false)
	if err != nil {
		return nil, err
	}
	return item, ecode.Wrap("SaveAdvice", "", s.advice.Insert(ctx, g, item))
}

// 编号 1 是主体标识，不能当作行动依据。
func validRefs(facts []entity.AdviceEvidence, refs []int) bool {
	if len(refs) == 0 || len(refs) >= len(facts) {
		return false
	}
	for i, n := range refs {
		if n < 2 || n > len(facts) || facts[n-1].Signal == "" || slices.Contains(refs[:i], n) {
			return false
		}
	}
	return true
}

func applyRecommendation(v *entity.Advice, r spec.AssistantModelView) {
	if !validRefs(v.Facts, r.Refs) {
		v.Failure = "invalid_evidence"
		return
	}
	kind := "todo"
	var title string
	switch {
	case r.Choice == "review":
		title = "核对所引资料并记录下一步"
	case r.Choice == "visit" && (v.Tool == "profile" || v.Tool == "visit"):
		kind, title = "visit", "准备拜访并核对客户需求"
	case r.Choice == "policy" && v.Tool == "policy":
		title = "对照现行政策复核商机暂停原因"
	case r.Choice == "introduction" && v.Tool == "relationship":
		title = "逐边核实引荐意愿和联系授权"
	case r.Choice == "obligation" && v.Tool == "contract":
		title = "核对合同履约节点及未完成事项"
	case r.Choice == "follow" && v.Tool == "activity":
		title = "对照沟通原文核实承诺与异议"
	default:
		v.Failure = "invalid_output"
		return
	}
	v.Refs = r.Refs
	// 政策与匹配原因、路径的各条边必须一同展示。
	if v.Tool == "policy" || v.Tool == "relationship" {
		for n := 2; n <= len(v.Facts); n++ {
			if !slices.Contains(v.Refs, n) {
				v.Refs = append(v.Refs, n)
			}
		}
	}
	v.Kind, v.Title, v.State = kind, title, "pending"
}
