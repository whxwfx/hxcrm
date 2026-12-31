package service

import (
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

type LineCatalog struct{ lines repo.SalesLineStore }

func NewLineCatalog(lines repo.SalesLineStore) *LineCatalog { return &LineCatalog{lines} }

type LeadLookup struct{ leads repo.LeadStore }

func NewLeadLookup(leads repo.LeadStore) *LeadLookup { return &LeadLookup{leads} }

type LeadEditor struct {
	policies repo.PolicyReader
	leads    repo.LeadStore
	lines    repo.SalesLineStore
	users    repo.UserStatusReader
}

func NewLeadEditor(leads repo.LeadStore, lines repo.SalesLineStore, users repo.UserStatusReader, policies repo.PolicyReader) *LeadEditor {
	return &LeadEditor{policies, leads, lines, users}
}

type OpportunityLookup struct{ opps repo.OpportunityStore }

func NewOpportunityLookup(opps repo.OpportunityStore) *OpportunityLookup {
	return &OpportunityLookup{opps}
}

type OpportunityCreation struct {
	opps  repo.OpportunityStore
	leads repo.LeadStore
	lines repo.SalesLineStore
}

func NewOpportunityCreation(opps repo.OpportunityStore, leads repo.LeadStore, lines repo.SalesLineStore) *OpportunityCreation {
	return &OpportunityCreation{opps, leads, lines}
}

type OpportunityEditor struct {
	opps  repo.OpportunityStore
	lines repo.SalesLineStore
}

func NewOpportunityEditor(opps repo.OpportunityStore, lines repo.SalesLineStore) *OpportunityEditor {
	return &OpportunityEditor{opps, lines}
}

type CustomerLookup struct{ customers repo.CustomerStore }

func NewCustomerLookup(customers repo.CustomerStore) *CustomerLookup {
	return &CustomerLookup{customers}
}

type CustomerEditor struct {
	policies  repo.PolicyReader
	customers repo.CustomerStore
	users     repo.UserStatusReader
}

func NewCustomerEditor(customers repo.CustomerStore, users repo.UserStatusReader, policies repo.PolicyReader) *CustomerEditor {
	return &CustomerEditor{policies, customers, users}
}

type SalesCollaboration struct {
	members repo.SalesMemberStore
	users   repo.UserStatusReader
}

func NewSalesCollaboration(members repo.SalesMemberStore, users repo.UserStatusReader) *SalesCollaboration {
	return &SalesCollaboration{members, users}
}

type ActivityLookup struct{ activities repo.ActivityStore }

func NewActivityLookup(activities repo.ActivityStore) *ActivityLookup {
	return &ActivityLookup{activities}
}

type ActivityEditor struct{ activities repo.ActivityStore }

func NewActivityEditor(activities repo.ActivityStore) *ActivityEditor {
	return &ActivityEditor{activities}
}

type AttachmentAccess struct{ attachments repo.AttachmentStore }

func NewAttachmentAccess(attachments repo.AttachmentStore) *AttachmentAccess {
	return &AttachmentAccess{attachments}
}

type SalesTaskLookup struct{ tasks repo.SalesTaskStore }

func NewSalesTaskLookup(tasks repo.SalesTaskStore) *SalesTaskLookup { return &SalesTaskLookup{tasks} }

type SalesTaskEditor struct{ tasks repo.SalesTaskStore }

func NewSalesTaskEditor(tasks repo.SalesTaskStore) *SalesTaskEditor { return &SalesTaskEditor{tasks} }

type Workbench struct {
	desk  repo.WorkbenchStore
	tasks repo.SalesTaskStore
}

func NewWorkbench(desk repo.WorkbenchStore, tasks repo.SalesTaskStore) *Workbench {
	return &Workbench{desk, tasks}
}

type Inbox struct {
	notices repo.NoticeStore
	tasks   repo.SalesTaskStore
}

func NewInbox(notices repo.NoticeStore, tasks repo.SalesTaskStore) *Inbox {
	return &Inbox{notices, tasks}
}

type ReminderWorker struct {
	queue       repo.ReminderStore
	desk        repo.WorkbenchStore
	users       repo.UserStatusReader
	policies    repo.PolicyReader
	attachments repo.AttachmentStore
}

func NewReminderWorker(queue repo.ReminderStore, desk repo.WorkbenchStore, users repo.UserStatusReader, policies repo.PolicyReader, attachments repo.AttachmentStore) *ReminderWorker {
	return &ReminderWorker{queue, desk, users, policies, attachments}
}
