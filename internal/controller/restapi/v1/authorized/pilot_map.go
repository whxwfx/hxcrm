package authorized

import (
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func toCommunication(v entity.Communication) response.Communication {
	return response.Communication{
		ID:         v.ID,
		OrgID:      v.OrgID,
		OwnerID:    v.OwnerID,
		BusinessID: v.BusinessID,
		ContactID:  v.ContactID,
		PersonID:   v.PersonID,
		Purpose:    v.Purpose,
		Channel:    v.Channel,
		Account:    v.Account,
		ExternalID: v.ExternalID,
		Direction:  v.Direction,
		ParentID:   v.ParentID,
		RuleID:     v.RuleID,
		Body:       v.Body,
		DueAt:      v.DueAt,
		CreatedAt:  v.CreatedAt,
		RequestID:  v.RequestID,
		State:      v.State,
		Version:    v.Version,
		Attempts:   v.Attempts,
		Result:     v.Result,
		Receipt:    v.Receipt,
		ReviewedBy: v.ReviewedBy,
		UpdatedAt:  v.UpdatedAt,
	}
}
func toCallSummary(v entity.CallSummary) response.CallSummary {
	return response.CallSummary{TranscriptVersion: v.TranscriptVersion,
		ID:              v.ID,
		CommunicationID: v.CommunicationID,
		Content:         v.Content,
		Promise:         v.Promise,
		PromisorID:      v.PromisorID,
		DueAt:           v.DueAt,
		State:           v.State,
		Version:         v.Version,
		ActorID:         v.ActorID,
		RequestID:       v.RequestID,
		CreatedAt:       v.CreatedAt,
		ReviewedBy:      v.ReviewedBy,
		TaskID:          v.TaskID,
	}
}
func toAutomationRule(v entity.AutomationRule) response.AutomationRule {
	return response.AutomationRule{
		ID:            v.ID,
		OrgID:         v.OrgID,
		OwnerID:       v.OwnerID,
		BusinessID:    v.BusinessID,
		LineID:        v.LineID,
		Name:          v.Name,
		Trigger:       v.Trigger,
		SourceID:      v.SourceID,
		OpportunityID: v.OpportunityID,
		Threshold:     v.Threshold,
		StartsAt:      v.StartsAt,
		EndsAt:        v.EndsAt,
		DelayMinutes:  v.DelayMinutes,
		Action:        v.Action,
		Title:         v.Title,
		ContactID:     v.ContactID,
		Purpose:       v.Purpose,
		Channel:       v.Channel,
		Account:       v.Account,
		State:         v.State,
		Version:       v.Version,
		PublisherID:   v.PublisherID,
		ExecutorID:    v.ExecutorID,
		RequestID:     v.RequestID,
		CreatedAt:     v.CreatedAt,
		UpdatedAt:     v.UpdatedAt,
	}
}
func toRuleRun(v entity.RuleRun) response.RuleRun {
	return response.RuleRun{
		ID:              v.ID,
		RuleID:          v.RuleID,
		EventID:         v.EventID,
		BaseID:          v.BaseID,
		Revision:        v.Revision,
		Period:          v.Period,
		BusinessID:      v.BusinessID,
		Action:          v.Action,
		State:           v.State,
		TaskID:          v.TaskID,
		CommunicationID: v.CommunicationID,
		ActorID:         v.ActorID,
		RequestID:       v.RequestID,
		CreatedAt:       v.CreatedAt,
		Version:         v.Version,
	}
}
func toCallerView(v spec.CallerView) response.CallerView {
	return response.CallerView{
		ContactID:  v.ContactID,
		PersonID:   v.PersonID,
		BusinessID: v.BusinessID,
		Name:       v.Name,
	}
}
func toRuleFactView(v spec.RuleFactView) response.RuleFactView {
	return response.RuleFactView{
		EventID:    v.EventID,
		BaseID:     v.BaseID,
		Revision:   v.Revision,
		Period:     v.Period,
		OccurredAt: v.OccurredAt,
		Value:      v.Value,
		Previous:   v.Previous,
		Complete:   v.Complete,
		Matched:    v.Matched,
		Reason:     v.Reason,
	}
}
func toRecordingView(v spec.RecordingView) response.RecordingView {
	return response.RecordingView{
		CommunicationID: v.CommunicationID,
		Audio:           v.Audio,
		Transcript:      v.Transcript,
		State:           v.State,
		Version:         v.Version,
		ExpiresAt:       v.ExpiresAt,
	}
}
