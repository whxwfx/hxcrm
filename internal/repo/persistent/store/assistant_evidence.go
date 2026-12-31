package store

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func policyFacts(tx *gorm.DB, a spec.AccessScope, in spec.AssistantInput) ([]entity.AdviceEvidence, error) {
	var ed entity.IntelEdition
	if err := scopedEditions(tx, a).Where("id=? AND line_id=?", in.SubjectID, in.LineID).Take(&ed).Error; err != nil {
		return nil, err
	}
	var view spec.IntelEventView
	if err := intelRows[entity.IntelEvent](tx, a).Clauses(clause.Locking{Strength: "SHARE"}).Where("id=?", ed.EventID).Take(&view.Event).Error; err != nil {
		return nil, err
	}
	if err := tx.Where("event_id=?", ed.EventID).Find(&view.Editions).Error; err != nil {
		return nil, err
	}
	versions := tx.Model(&entity.IntelEdition{}).Select("id").Where("event_id=?", ed.EventID)
	if err := tx.Where("edition_id IN (?) AND action='withdraw'", versions).Find(&view.Decisions).Error; err != nil {
		return nil, err
	}
	current := view.CurrentAt(time.Now())
	if current == nil || *current != ed.ID || ed.State != "published" {
		return nil, gorm.ErrRecordNotFound
	}
	var article entity.IntelArticle
	if err := tx.Select("source_id", "link").Where("id=? AND event_id=?", ed.ArticleID, ed.EventID).Take(&article).Error; err != nil {
		return nil, err
	}
	if _, err := usableIntelSource(tx, a, article.SourceID); err != nil {
		return nil, err
	}
	// 仅允许人工确认过的影响对象。再次匹配当前暂停原因和地址。
	var impact entity.IntelImpact
	if err := tx.Where("edition_id=? AND business_id=? AND opportunity_id=?", ed.ID, in.BusinessID, in.OpportunityID).Take(&impact).Error; err != nil {
		return nil, err
	}
	var match entity.IntelImpact
	if err := intelMatches(tx, a, ed.ID).Where("o.id=? AND b.id=?", in.OpportunityID, in.BusinessID).
		Clauses(clause.Locking{Strength: "SHARE"}).Take(&match).Error; err != nil {
		return nil, err
	}
	return []entity.AdviceEvidence{
		{Kind: "policy", ID: ed.ID, Version: ed.Version, Source: view.Event.Issuer + " " + view.Event.DocumentNo + " " + article.Link, Detail: fmt.Sprintf("%s，第 %d 版，辖区 %s", ed.Title, ed.Revision, ed.Region), Signal: "current formal policy with reviewed impact"},
		{Kind: "opportunity", ID: match.OpportunityID, Version: match.OpportunityVersion, AssignmentVersion: match.AssignmentVersion,
			Source: "暂停原因，命中 " + match.Keyword, Detail: match.Reason, Signal: "paused opportunity matching policy"},
	}, nil
}

// 只回读最短可见路径上的边，不把搜索期间访问的其他邻居交给助手。
func pathFacts(tx *gorm.DB, a spec.AccessScope, in spec.AssistantInput, path []uuid.UUID, org uuid.UUID) ([]entity.AdviceEvidence, error) {
	if len(path) == 0 || len(path) > 3 {
		return nil, gorm.ErrRecordNotFound
	}
	day := time.Now().UTC().Truncate(24 * time.Hour)
	node := spec.NodeRef{Type: "business", ID: in.BusinessID}
	var out []entity.AdviceEvidence
	for _, id := range path {
		var r entity.Relation
		if err := relationSnapshot(tx, a, spec.RelationFilter{On: &day}).Clauses(clause.Locking{Strength: "SHARE"}).
			Where("id=? AND org_id=? AND state='verified'", id, org).Take(&r).Error; err != nil {
			return nil, err
		}
		var proof entity.RelationChange
		if err := tx.Where("relation_id=? AND version=? AND NOT inferred AND discovered_at IS NOT NULL", id, r.ProofVersion).Take(&proof).Error; err != nil {
			return nil, err
		}
		from, to := spec.NodeRef{Type: r.FromType, ID: r.FromID}, spec.NodeRef{Type: r.ToType, ID: r.ToID}
		switch node {
		case from:
			node = to
		case to:
			node = from
		default:
			return nil, conflict()
		}
		var names [2]string
		for i, ref := range []spec.NodeRef{from, to} {
			var record entity.DirectoryRecord
			if err := graphNode(tx, a, ref.Type).Clauses(clause.Locking{Strength: "SHARE"}).Select("id,name").Where("id=? AND org_id=?", ref.ID, org).Take(&record).Error; err != nil {
				return nil, err
			}
			names[i] = record.Name
		}
		out = append(out, entity.AdviceEvidence{Kind: "relation", ID: id, Version: r.Version, Source: proof.Source,
			Detail: fmt.Sprintf("%s → %s，%s，凭据版本 %d，%s", names[0], names[1], r.Kind, proof.Version, proof.Basis),
			Signal: "verified edge " + r.Kind})
	}
	if node.Type != "business" || node.ID != in.SubjectID {
		return nil, conflict()
	}
	return out, nil
}
