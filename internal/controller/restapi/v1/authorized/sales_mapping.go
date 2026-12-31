package authorized

import (
	"time"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func toSalesLine(v entity.SalesLine) response.SalesLine {
	return response.SalesLine{ID: v.ID, OrgID: v.OrgID, Name: v.Name, Sources: v.Sources, Stages: v.Stages, ActorID: v.ActorID, RequestID: v.RequestID, CreatedAt: v.CreatedAt}
}

func toSalesLead(v entity.SalesLead) response.SalesLead {
	return response.SalesLead{ID: v.ID, BusinessID: v.BusinessID, LineID: v.LineID, OrgID: v.OrgID, OwnerID: v.OwnerID, Source: v.Source, BatchID: v.BatchID, RowNo: v.RowNo, State: v.State, Round: v.Round, Assessment: v.Assessment, ResumeWhen: v.ResumeWhen, Version: v.Version, CreatedAt: v.CreatedAt}
}

func toOpportunity(v entity.Opportunity) response.Opportunity {
	return response.Opportunity{ID: v.ID, BusinessID: v.BusinessID, LineID: v.LineID, ResponsibilityID: v.ResponsibilityID, LeadID: v.LeadID, PreviousID: v.PreviousID, Needs: v.Needs, DecisionChain: v.DecisionChain, Stage: v.Stage, State: v.State, NextStep: v.NextStep, AmountCents: v.AmountCents, Probability: v.Probability, ExpectedAt: v.ExpectedAt, ReviewAt: v.ReviewAt, Reason: v.Reason, Evidence: v.Evidence, Version: v.Version, CreatedAt: v.CreatedAt, OwnerID: v.Assignment.OwnerID, OrgID: v.Assignment.OrgID, AssignmentStatus: v.Assignment.Status, AssignmentVersion: v.Assignment.Version}
}

func toCustomer(v entity.Customer) response.Customer {
	return response.Customer{ID: v.ID, BusinessID: v.BusinessID, ResponsibilityID: v.ResponsibilityID, Tier: v.Tier, State: v.State, Version: v.Version, CreatedAt: v.CreatedAt, OwnerID: v.Assignment.OwnerID, OrgID: v.Assignment.OrgID, AssignmentStatus: v.Assignment.Status, AssignmentVersion: v.Assignment.Version}
}

func toCustomerLine(v entity.CustomerLine) response.CustomerLine {
	return response.CustomerLine{CustomerID: v.CustomerID, LineID: v.LineID, State: v.State, ProofType: v.ProofType, Evidence: v.Evidence, UpdatedAt: v.UpdatedAt}
}

func toSalesChange(v entity.SalesChange) response.SalesChange {
	return response.SalesChange{ResourceType: v.ResourceType, ResourceID: v.ResourceID, Version: v.Version, Action: v.Action, State: v.State, Stage: v.Stage, Note: v.Note, ActorID: v.ActorID, RequestID: v.RequestID, CreatedAt: v.CreatedAt}
}

func toActivity(v entity.Activity) response.Activity {
	return response.Activity{ID: v.ID, BusinessID: v.BusinessID, OrgID: v.OrgID, AuthorID: v.OwnerID, Kind: v.Kind, OccurredAt: v.OccurredAt, Summary: v.Summary, Objection: v.Objection, Participants: v.Participants, RequestID: v.RequestID, CreatedAt: v.CreatedAt}
}

func toSalesAttachment(v entity.SalesAttachment) response.SalesAttachment {
	return response.SalesAttachment{ID: v.ID, ActivityID: v.ActivityID, Name: v.Name, Purpose: v.Purpose, ExpiresAt: v.ExpiresAt, ActorID: v.ActorID, RequestID: v.RequestID, CreatedAt: v.CreatedAt}
}

func toSalesTask(v entity.SalesTask) response.SalesTask {
	return response.SalesTask{ID: v.ID, BusinessID: v.BusinessID, ResponsibilityID: v.ResponsibilityID, ActivityID: v.ActivityID, ContactID: v.ContactID, Purpose: v.Purpose, Kind: v.Kind, Title: v.Title, DueAt: v.DueAt, RemindAt: v.RemindAt, State: v.State, Version: v.Version, CreatedAt: v.CreatedAt, OwnerID: v.Assignment.OwnerID, OrgID: v.Assignment.OrgID, AssignmentStatus: v.Assignment.Status, AssignmentVersion: v.Assignment.Version, Overdue: (v.State == "doing" || v.State == "open") && v.DueAt.Before(time.Now())}
}

func toReminderSetting(v entity.ReminderSetting) response.ReminderSetting {
	return response.ReminderSetting{UserID: v.UserID, Frequency: v.Frequency, OffsetMinutes: v.OffsetMinutes, QuietStart: v.QuietStart, QuietEnd: v.QuietEnd, UpdatedAt: v.UpdatedAt}
}

func toSalesNotice(v entity.SalesNotice) response.SalesNotice {
	return response.SalesNotice{ID: v.ID, TaskID: v.TaskID, UserID: v.UserID, Cycle: v.Cycle, CreatedAt: v.CreatedAt, ReadAt: v.ReadAt}
}

func toLeadView(v spec.LeadView) response.LeadView {
	return response.LeadView{Lead: toSalesLead(v.Lead), OpportunityID: v.OpportunityID, History: project(v.History, toSalesChange)}
}
func toOpportunityView(v spec.OpportunityView) response.OpportunityView {
	return response.OpportunityView{Opportunity: toOpportunity(v.Opportunity), Members: v.Members, History: project(v.History, toSalesChange)}
}
func toCustomerView(v spec.CustomerView) response.CustomerView {
	return response.CustomerView{Customer: toCustomer(v.Customer), Lines: project(v.Lines, toCustomerLine), Members: v.Members, History: project(v.History, toSalesChange)}
}
func toActivityView(v spec.ActivityView) response.ActivityView {
	return response.ActivityView{Activity: toActivity(v.Activity), CustomerID: v.CustomerID, OpportunityIDs: v.OpportunityIDs, Attachments: project(v.Attachments, toSalesAttachment), Partial: v.Partial}
}
func toSalesTaskView(v spec.SalesTaskView) response.SalesTaskView {
	return response.SalesTaskView{Task: toSalesTask(v.Task), History: project(v.History, toSalesChange)}
}
func toWorkbenchView(v spec.WorkbenchView) response.WorkbenchView {
	return response.WorkbenchView{Tasks: response.MapResult(v.Tasks, toSalesTask), Overdue: v.Overdue, Today: v.Today, Open: v.Open, Unread: v.Unread}
}
