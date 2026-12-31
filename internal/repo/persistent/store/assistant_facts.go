package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type AssistantFactsStore struct{ db *gorm.DB }

func NewAssistantFacts(db *gorm.DB) *AssistantFactsStore { return &AssistantFactsStore{db} }

// 预览、模型返回落库和人工确认使用同一组受限事实读取器。
func (s *AssistantFactsStore) Load(ctx context.Context, g spec.AssistantScope, in spec.AssistantInput, path []uuid.UUID) (*spec.AssistantContextView, error) {
	var v *spec.AssistantContextView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		v, err = assistantFacts(tx, g, in, path)
		return err
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	return v, directoryError(err)
}

func assistantFacts(tx *gorm.DB, g spec.AssistantScope, in spec.AssistantInput, path []uuid.UUID) (*spec.AssistantContextView, error) {
	var b entity.Business
	q := businesses(tx, *g.Directory)
	for _, scope := range []*spec.AccessScope{&g.Access, g.Access.Read, g.Tool} {
		if scope != nil {
			q = scoped(q, *scope)
		}
	}
	strength := "SHARE"
	if g.Follow != nil {
		strength = "UPDATE"
	}
	if err := q.Clauses(clause.Locking{Strength: strength}).Where("id=? AND status='active'", in.BusinessID).Take(&b).Error; err != nil {
		return nil, err
	}
	if err := checkLine(tx, b.OrgID, in.LineID); err != nil {
		return nil, err
	}
	v := &spec.AssistantContextView{OrgID: b.OrgID, Facts: []entity.AdviceEvidence{
		{Kind: "business", ID: b.ID, Version: b.Version, Detail: b.Name, Source: "主体登记"},
	}}
	var facts []entity.AdviceEvidence
	var err error
	switch in.Tool {
	case "profile":
		facts, err = opportunityFacts(tx, *g.Sales, in)
	case "relationship":
		facts, err = pathFacts(tx, *g.Relations, in, path, b.OrgID)
	case "policy":
		facts, err = policyFacts(tx, *g.Intel, in)
	case "visit":
		facts, err = visitFacts(tx, *g.Sales, in, b.Address)
	case "activity":
		facts, err = activityFacts(tx, *g.Sales, in)
	case "contract":
		facts, err = contractFacts(tx, *g.Commerce, in)
	case "market":
		facts, err = marketFacts(tx, *g.Market, in)
	default:
		return nil, gorm.ErrRecordNotFound
	}
	if err != nil {
		return nil, err
	}
	if len(facts) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	v.Facts = append(v.Facts, facts...)
	return v, nil
}

func opportunityFacts(tx *gorm.DB, a spec.AccessScope, in spec.AssistantInput) ([]entity.AdviceEvidence, error) {
	var o entity.Opportunity
	err := assignedSales[entity.Opportunity](tx, a).Clauses(clause.Locking{Strength: "SHARE"}).Where("id=? AND business_id=? AND line_id=?", in.SubjectID, in.BusinessID, in.LineID).Take(&o).Error
	if err != nil {
		return nil, err
	}
	if err := lockAssignment(tx, a, o.Assignment); err != nil {
		return nil, err
	}
	detail := fmt.Sprintf("阶段 %s，状态 %s，需求 %s，下一步 %s", o.Stage, o.State, o.Needs, o.NextStep)
	if o.State == "paused" {
		detail += "，暂停原因 " + o.Reason
	}
	return []entity.AdviceEvidence{{Kind: "opportunity", ID: o.ID, Version: o.Version, AssignmentVersion: o.Assignment.Version,
		Source: "商机进度", Detail: detail, Signal: "opportunity " + o.State + " " + o.Stage}}, nil
}

func activityFacts(tx *gorm.DB, a spec.AccessScope, in spec.AssistantInput) ([]entity.AdviceEvidence, error) {
	var v entity.Activity
	// 活动必须有同业务的可见商机关联，多项目会议沿用 M08 全部关联可见规则。
	opps := assignedSales[entity.Opportunity](tx, a).Where("business_id=? AND line_id=?", in.BusinessID, in.LineID).Select("responsibility_id")
	links := tx.Model(&entity.ActivityLink{}).Select("activity_id").Where("responsibility_id IN (?)", opps)
	if err := activities(tx, a, true).Where("id=? AND business_id=? AND id IN (?)", in.SubjectID, in.BusinessID, links).Take(&v).Error; err != nil {
		return nil, err
	}
	// 锁住全部关联的主责，防止会议在确认期间被转交。
	var assignments []entity.Responsibility
	linked := tx.Model(&entity.ActivityLink{}).Select("responsibility_id").Where("activity_id=?", v.ID)
	if err := salesAssignments(tx, a).Clauses(clause.Locking{Strength: "SHARE"}).Where("id IN (?)", linked).Order("id").Find(&assignments).Error; err != nil {
		return nil, err
	}
	var count int64
	if err := linked.Count(&count).Error; err != nil {
		return nil, err
	}
	if count == 0 || int64(len(assignments)) != count {
		return nil, gorm.ErrRecordNotFound
	}
	out := []entity.AdviceEvidence{{Kind: "activity", ID: v.ID, Version: 1, Source: v.OccurredAt.UTC().Format(time.RFC3339), Detail: v.Summary, Signal: "recorded meeting summary"}}
	if v.Objection != "" {
		out = append(out, entity.AdviceEvidence{Kind: "objection", ID: v.ID, Version: 1, Source: "沟通异议", Detail: v.Objection, Signal: "objection recorded"})
	}
	return out, nil
}

func visitFacts(tx *gorm.DB, a spec.AccessScope, in spec.AssistantInput, address string) ([]entity.AdviceEvidence, error) {
	var c entity.Customer
	active := tx.Model(&entity.CustomerLine{}).Select("customer_id").Where("line_id=? AND state='active'", in.LineID)
	if err := assignedSales[entity.Customer](tx, a).Clauses(clause.Locking{Strength: "SHARE"}).Where("id=? AND business_id=? AND id IN (?)", in.SubjectID, in.BusinessID, active).Take(&c).Error; err != nil {
		return nil, err
	}
	if err := lockAssignment(tx, a, c.Assignment); err != nil {
		return nil, err
	}
	out := []entity.AdviceEvidence{{Kind: "customer", ID: c.ID, Version: c.Version, AssignmentVersion: c.Assignment.Version,
		Source: "客户主档", Detail: "级别 " + c.Tier + "，登记地址 " + address, Signal: "active customer"}}
	var last entity.Activity
	opps := assignedSales[entity.Opportunity](tx, a).Select("responsibility_id").Where("business_id=? AND line_id=?", in.BusinessID, in.LineID)
	links := tx.Model(&entity.ActivityLink{}).Select("activity_id").Where("responsibility_id=? OR responsibility_id IN (?)", c.ResponsibilityID, opps)
	r := activities(tx, a, true).Where("business_id=? AND id IN (?)", in.BusinessID, links).Order("occurred_at DESC,id").Limit(1).Find(&last)
	if r.Error != nil {
		return nil, r.Error
	}
	if r.RowsAffected > 0 {
		signal := "recent visible activity"
		if last.OccurredAt.Before(time.Now().AddDate(0, 0, -30)) {
			signal = "last visible activity over 30 days ago"
		}
		out = append(out, entity.AdviceEvidence{Kind: "activity", ID: last.ID, Version: 1, Source: "最近可见跟进", Detail: last.OccurredAt.UTC().Format(time.RFC3339), Signal: signal})
	} else {
		out[0].Detail += "，无可见跟进记录，间隔待核实"
	}
	return out, nil
}

func contractFacts(tx *gorm.DB, a spec.AccessScope, in spec.AssistantInput) ([]entity.AdviceEvidence, error) {
	var c entity.Contract
	if err := contractRows(tx, a).Clauses(clause.Locking{Strength: "SHARE"}).Where("id=? AND business_id=? AND line_id=? AND signed_at IS NOT NULL AND state IN ('active','signed') AND end_at>?", in.SubjectID, in.BusinessID, in.LineID, time.Now()).Take(&c).Error; err != nil {
		return nil, err
	}
	if err := lockAssignment(tx, a, c.Assignment); err != nil {
		return nil, err
	}
	out := []entity.AdviceEvidence{{Kind: "contract", ID: c.ID, Version: c.Version, AssignmentVersion: c.Assignment.Version, Source: c.Number,
		Detail: fmt.Sprintf("截止 %s，条款 %s", c.EndAt.UTC().Format(time.RFC3339), c.Terms), Signal: "signed contract"}}
	if c.Outstanding != "" {
		out = append(out, entity.AdviceEvidence{Kind: "obligation", ID: c.ID, Version: c.Version, Source: "未履约事项", Detail: c.Outstanding, Signal: "open obligation"})
	}
	return out, nil
}

func marketFacts(tx *gorm.DB, a spec.AccessScope, in spec.AssistantInput) ([]entity.AdviceEvidence, error) {
	var snap entity.MarketSnapshot
	if err := snapshots(tx, a).Where("id=? AND line_id=?", in.SubjectID, in.LineID).Take(&snap).Error; err != nil {
		return nil, err
	}
	var row entity.MarketRow
	if err := tx.Where("snapshot_id=? AND business_id=?", snap.ID, in.BusinessID).Take(&row).Error; err != nil {
		return nil, err
	}
	signal := fmt.Sprintf("covered=%t, denominatorKnown=%t", row.Covered, snap.DenominatorKnown)
	detail := fmt.Sprintf("%s，期间 %s，已覆盖 %t，签约场所 %d，上线场所 %d", snap.Definition, snap.Period, row.Covered, row.SignedSites, row.LiveSites)
	if !snap.DenominatorKnown {
		detail += "，分母未知，不能推算市场总量"
	} else {
		var total, covered int64
		err := tx.Model(&entity.MarketRow{}).Select("count(*),count(*) FILTER (WHERE covered)").Where("snapshot_id=?", snap.ID).Row().Scan(&total, &covered)
		if err != nil {
			return nil, err
		}
		detail += fmt.Sprintf("，样本 %d，未覆盖 %d", total, total-covered)
	}
	return []entity.AdviceEvidence{{Kind: "market", ID: snap.ID, Version: 1, Source: snap.Region + " " + snap.CreatedAt.UTC().Format(time.RFC3339),
		Detail: detail, Signal: signal}}, nil
}
