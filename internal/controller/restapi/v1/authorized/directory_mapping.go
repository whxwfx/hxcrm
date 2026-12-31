package authorized

import (
	"encoding/json"
	"time"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func project[S, T any](items []S, convert func(S) T) []T {
	result := make([]T, 0, len(items))
	for _, item := range items {
		result = append(result, convert(item))
	}
	return result
}

func optionalDay(day *time.Time) *string {
	if day == nil {
		return nil
	}
	d := day.Format(time.DateOnly)
	return &d
}

func original(data entity.JSONB) map[string]string {
	var fields map[string]string
	if len(data) > 0 {
		_ = json.Unmarshal(data, &fields)
	}
	return fields
}

func toBusiness(v entity.Business) response.Business {
	return response.Business{
		ID:        v.ID,
		OrgID:     v.OrgID,
		OwnerID:   v.OwnerID,
		Name:      v.Name,
		CreatedAt: v.CreatedAt,
		Code:      v.Code,
		Address:   v.Address,
		Phone:     v.Phone,
		Status:    v.Status,
		Version:   v.Version,
	}
}

func toBusinessRevision(v entity.BusinessRevision) response.BusinessRevision {
	return response.BusinessRevision{
		Version:   v.Version,
		Name:      v.Name,
		Address:   v.Address,
		Phone:     v.Phone,
		Status:    v.Status,
		Evidence:  v.Evidence,
		ActorID:   v.ActorID,
		RequestID: v.RequestID,
		BatchID:   v.BatchID,
		RowNo:     v.RowNo,
		CreatedAt: v.CreatedAt,
	}
}

func toQualification(v entity.Qualification) response.Qualification {
	return response.Qualification{
		ID:         v.ID,
		Kind:       v.Kind,
		Number:     v.Number,
		Evidence:   v.Evidence,
		ValidFrom:  v.ValidFrom.Format(time.DateOnly),
		ValidUntil: optionalDay(v.ValidUntil),
		ActorID:    v.ActorID,
	}
}

func toLocation(v entity.Location) response.Location {
	return response.Location{
		ID:        v.ID,
		OrgID:     v.OrgID,
		OwnerID:   v.OwnerID,
		Name:      v.Name,
		CreatedAt: v.CreatedAt,
		Address:   v.Address,
	}
}

func toOperation(v entity.Operation) response.Operation {
	return response.Operation{
		ID:         v.ID,
		BusinessID: v.BusinessID,
		StartDate:  v.StartDate.Format(time.DateOnly),
		EndDate:    optionalDay(v.EndDate),
		Evidence:   v.Evidence,
		ActorID:    v.ActorID,
		EndedBy:    v.EndedBy,
		LocationID: v.LocationID,
	}
}

func toPerson(v entity.Person) response.Person {
	return response.Person{
		ID:        v.ID,
		OrgID:     v.OrgID,
		OwnerID:   v.OwnerID,
		Name:      v.Name,
		CreatedAt: v.CreatedAt,
		Source:    v.Source,
	}
}

func toAffiliation(v entity.Affiliation) response.Affiliation {
	return response.Affiliation{
		ID:         v.ID,
		BusinessID: v.BusinessID,
		StartDate:  v.StartDate.Format(time.DateOnly),
		EndDate:    optionalDay(v.EndDate),
		Evidence:   v.Evidence,
		ActorID:    v.ActorID,
		EndedBy:    v.EndedBy,
		PersonID:   v.PersonID,
		Department: v.Department,
		Title:      v.Title,
	}
}

func toDecisionRole(v entity.DecisionRole) response.DecisionRole {
	return response.DecisionRole{
		ID:            v.ID,
		AffiliationID: v.AffiliationID,
		BusinessLine:  v.BusinessLine,
		Role:          v.Role,
		Evidence:      v.Evidence,
		ActorID:       v.ActorID,
	}
}

func toContact(v entity.Contact) response.Contact {
	return response.Contact{
		ID:        v.ID,
		Channel:   v.Channel,
		Value:     v.Value,
		Source:    v.Source,
		Purpose:   v.Purpose,
		Preferred: v.Preferred,
		Refused:   v.Refused,
		ExpiresAt: v.ExpiresAt,
		Version:   v.Version,
	}
}

func toImportSource(v entity.ImportSource) response.ImportSource {
	return response.ImportSource{
		ID:         v.ID,
		OrgID:      v.OrgID,
		OwnerID:    v.OwnerID,
		Name:       v.Name,
		CreatedAt:  v.CreatedAt,
		Permission: v.Permission,
		Purpose:    v.Purpose,
		Mapping:    original(v.Mapping),
		ExpiresAt:  v.ExpiresAt,
	}
}

func toImportBatch(v entity.ImportBatch) response.ImportBatch {
	return response.ImportBatch{
		ID:           v.ID,
		OrgID:        v.OrgID,
		OwnerID:      v.OwnerID,
		SourceID:     v.SourceID,
		Fingerprint:  v.Fingerprint,
		CollectedAt:  v.CollectedAt,
		CreatedAt:    v.CreatedAt,
		UpdatedAt:    v.UpdatedAt,
		State:        v.State,
		Total:        v.Total,
		Processed:    v.Processed,
		Message:      v.Message,
		RequestID:    v.RequestID,
		RolledBackBy: v.RolledBackBy,
	}
}

func toImportRow(v entity.ImportRow) response.ImportRow {
	return response.ImportRow{
		RowNo:           v.RowNo,
		Raw:             original(v.Raw),
		Fingerprint:     v.Fingerprint,
		Plan:            v.Plan,
		Result:          v.Result,
		Reason:          v.Reason,
		BusinessID:      v.BusinessID,
		ExpectedVersion: v.ExpectedVersion,
		WrittenVersion:  v.WrittenVersion,
		ReviewedBy:      v.ReviewedBy,
		Decision:        v.Decision,
		ReviewNote:      v.ReviewNote,
		ReviewedAt:      v.ReviewedAt,
		Rollback:        v.Rollback,
	}
}

func toRollbackView(v spec.RollbackView) response.RollbackView {
	return response.RollbackView{
		Affected:       v.Affected,
		LaterChanges:   v.LaterChanges,
		Qualifications: v.Qualifications,
		Operations:     v.Operations,
		Affiliations:   v.Affiliations,

		Blocked: v.Blocked,
	}
}

func toBusinessView(v spec.BusinessView) response.BusinessView {
	return response.BusinessView{
		Business:       toBusiness(v.Business),
		Revisions:      project(v.Revisions, toBusinessRevision),
		Qualifications: project(v.Qualifications, toQualification),
		Operations:     project(v.Operations, toOperation),
		Affiliations:   project(v.Affiliations, toAffiliation),
		Roles:          project(v.Roles, toDecisionRole),
	}
}

func toLocationView(v spec.LocationView) response.LocationView {
	return response.LocationView{
		Location:   toLocation(v.Location),
		Operations: project(v.Operations, toOperation),
	}
}

func toPersonView(v spec.PersonView) response.PersonView {
	return response.PersonView{
		Person:       toPerson(v.Person),
		Affiliations: project(v.Affiliations, toAffiliation),
		Roles:        project(v.Roles, toDecisionRole),
	}
}

func toImportView(v spec.ImportView) response.ImportView {
	return response.ImportView{
		Batch:  toImportBatch(v.Batch),
		Counts: v.Counts,
		Repeat: v.Repeat,
	}
}
