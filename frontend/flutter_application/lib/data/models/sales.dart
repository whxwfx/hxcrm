import 'api.dart';

class SalesLine {
  const SalesLine({
    required this.id,
    required this.orgID,
    required this.name,
    required this.sources,
    required this.stages,
    required this.createdAt,
  });

  final String id;
  final String orgID;
  final String name;
  final List<String> sources;
  final List<String> stages;
  final DateTime? createdAt;

  factory SalesLine.fromJson(Map<String, dynamic> json) => SalesLine(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        name: asString(json['name']),
        sources: asStringList(json['sources']),
        stages: asStringList(json['stages']),
        createdAt: asDateTime(json['createdAt']),
      );
}

class SalesLead {
  const SalesLead({
    required this.id,
    required this.businessID,
    required this.lineID,
    required this.orgID,
    this.ownerID,
    required this.source,
    required this.state,
    required this.round,
    required this.assessment,
    required this.resumeWhen,
    required this.version,
    required this.createdAt,
  });

  final String id;
  final String businessID;
  final String lineID;
  final String orgID;
  final String? ownerID;
  final String source;
  final String state;
  final int round;
  final String assessment;
  final String resumeWhen;
  final int version;
  final DateTime? createdAt;

  factory SalesLead.fromJson(Map<String, dynamic> json) => SalesLead(
        id: asString(json['id']),
        businessID: asString(json['businessID']),
        lineID: asString(json['lineID']),
        orgID: asString(json['orgID']),
        ownerID: asStringOrNull(json['ownerID']),
        source: asString(json['source']),
        state: asString(json['state']),
        round: asInt(json['round']),
        assessment: asString(json['assessment']),
        resumeWhen: asString(json['resumeWhen']),
        version: asInt(json['version']),
        createdAt: asDateTime(json['createdAt']),
      );
}

class Opportunity {
  const Opportunity({
    required this.id,
    required this.businessID,
    required this.lineID,
    required this.responsibilityID,
    this.leadID,
    required this.needs,
    required this.decisionChain,
    required this.stage,
    required this.state,
    required this.nextStep,
    required this.amountCents,
    required this.probability,
    this.expectedAt,
    this.reviewAt,
    required this.reason,
    required this.evidence,
    required this.version,
    required this.createdAt,
    this.ownerID,
    required this.orgID,
    required this.assignmentStatus,
    required this.assignmentVersion,
  });

  final String id;
  final String businessID;
  final String lineID;
  final String responsibilityID;
  final String? leadID;
  final String needs;
  final String decisionChain;
  final String stage;
  final String state;
  final String nextStep;
  final int amountCents;
  final int probability;
  final DateTime? expectedAt;
  final DateTime? reviewAt;
  final String reason;
  final String evidence;
  final int version;
  final DateTime? createdAt;
  final String? ownerID;
  final String orgID;
  final String assignmentStatus;
  final int assignmentVersion;

  factory Opportunity.fromJson(Map<String, dynamic> json) => Opportunity(
        id: asString(json['id']),
        businessID: asString(json['businessID']),
        lineID: asString(json['lineID']),
        responsibilityID: asString(json['responsibilityID']),
        leadID: asStringOrNull(json['leadID']),
        needs: asString(json['needs']),
        decisionChain: asString(json['decisionChain']),
        stage: asString(json['stage']),
        state: asString(json['state']),
        nextStep: asString(json['nextStep']),
        amountCents: asInt(json['amountCents']),
        probability: asInt(json['probability']),
        expectedAt: asDateTime(json['expectedAt']),
        reviewAt: asDateTime(json['reviewAt']),
        reason: asString(json['reason']),
        evidence: asString(json['evidence']),
        version: asInt(json['version']),
        createdAt: asDateTime(json['createdAt']),
        ownerID: asStringOrNull(json['ownerID']),
        orgID: asString(json['orgID']),
        assignmentStatus: asString(json['assignmentStatus']),
        assignmentVersion: asInt(json['assignmentVersion']),
      );
}

class Customer {
  const Customer({
    required this.id,
    required this.businessID,
    required this.responsibilityID,
    required this.tier,
    required this.state,
    required this.version,
    required this.createdAt,
    this.ownerID,
    required this.orgID,
    required this.assignmentStatus,
    required this.assignmentVersion,
  });

  final String id;
  final String businessID;
  final String responsibilityID;
  final String tier;
  final String state;
  final int version;
  final DateTime? createdAt;
  final String? ownerID;
  final String orgID;
  final String assignmentStatus;
  final int assignmentVersion;

  factory Customer.fromJson(Map<String, dynamic> json) => Customer(
        id: asString(json['id']),
        businessID: asString(json['businessID']),
        responsibilityID: asString(json['responsibilityID']),
        tier: asString(json['tier']),
        state: asString(json['state']),
        version: asInt(json['version']),
        createdAt: asDateTime(json['createdAt']),
        ownerID: asStringOrNull(json['ownerID']),
        orgID: asString(json['orgID']),
        assignmentStatus: asString(json['assignmentStatus']),
        assignmentVersion: asInt(json['assignmentVersion']),
      );
}

class CustomerLine {
  const CustomerLine({
    required this.customerID,
    required this.lineID,
    required this.state,
    required this.proofType,
    required this.evidence,
    required this.updatedAt,
  });

  final String customerID;
  final String lineID;
  final String state;
  final String proofType;
  final String evidence;
  final DateTime? updatedAt;

  factory CustomerLine.fromJson(Map<String, dynamic> json) => CustomerLine(
        customerID: asString(json['customerID']),
        lineID: asString(json['lineID']),
        state: asString(json['state']),
        proofType: asString(json['proofType']),
        evidence: asString(json['evidence']),
        updatedAt: asDateTime(json['updatedAt']),
      );
}

class SalesChange {
  const SalesChange({
    required this.resourceType,
    required this.resourceID,
    required this.version,
    required this.action,
    required this.state,
    required this.stage,
    required this.note,
    required this.actorID,
    required this.createdAt,
  });

  final String resourceType;
  final String resourceID;
  final int version;
  final String action;
  final String state;
  final String stage;
  final String note;
  final String actorID;
  final DateTime? createdAt;

  factory SalesChange.fromJson(Map<String, dynamic> json) => SalesChange(
        resourceType: asString(json['resourceType']),
        resourceID: asString(json['resourceID']),
        version: asInt(json['version']),
        action: asString(json['action']),
        state: asString(json['state']),
        stage: asString(json['stage']),
        note: asString(json['note']),
        actorID: asString(json['actorID']),
        createdAt: asDateTime(json['createdAt']),
      );
}

class Activity {
  const Activity({
    required this.id,
    required this.businessID,
    required this.orgID,
    required this.authorID,
    required this.kind,
    required this.occurredAt,
    required this.summary,
    required this.objection,
    required this.participants,
    required this.createdAt,
  });

  final String id;
  final String businessID;
  final String orgID;
  final String authorID;
  final String kind;
  final DateTime? occurredAt;
  final String summary;
  final String objection;
  final List<String> participants;
  final DateTime? createdAt;

  factory Activity.fromJson(Map<String, dynamic> json) => Activity(
        id: asString(json['id']),
        businessID: asString(json['businessID']),
        orgID: asString(json['orgID']),
        authorID: asString(json['authorID']),
        kind: asString(json['kind']),
        occurredAt: asDateTime(json['occurredAt']),
        summary: asString(json['summary']),
        objection: asString(json['objection']),
        participants: asStringList(json['participants']),
        createdAt: asDateTime(json['createdAt']),
      );
}

class SalesAttachment {
  const SalesAttachment({
    required this.id,
    required this.activityID,
    required this.name,
    required this.purpose,
    required this.expiresAt,
  });

  final String id;
  final String activityID;
  final String name;
  final String purpose;
  final DateTime? expiresAt;

  factory SalesAttachment.fromJson(Map<String, dynamic> json) => SalesAttachment(
        id: asString(json['id']),
        activityID: asString(json['activityID']),
        name: asString(json['name']),
        purpose: asString(json['purpose']),
        expiresAt: asDateTime(json['expiresAt']),
      );
}

class SalesTask {
  const SalesTask({
    required this.id,
    required this.businessID,
    required this.responsibilityID,
    this.activityID,
    this.contactID,
    required this.purpose,
    required this.kind,
    required this.title,
    required this.dueAt,
    required this.remindAt,
    required this.state,
    required this.version,
    required this.createdAt,
    this.ownerID,
    required this.orgID,
    required this.assignmentStatus,
    required this.assignmentVersion,
    required this.overdue,
  });

  final String id;
  final String businessID;
  final String responsibilityID;
  final String? activityID;
  final String? contactID;
  final String purpose;
  final String kind;
  final String title;
  final DateTime? dueAt;
  final DateTime? remindAt;
  final String state;
  final int version;
  final DateTime? createdAt;
  final String? ownerID;
  final String orgID;
  final String assignmentStatus;
  final int assignmentVersion;
  final bool overdue;

  factory SalesTask.fromJson(Map<String, dynamic> json) => SalesTask(
        id: asString(json['id']),
        businessID: asString(json['businessID']),
        responsibilityID: asString(json['responsibilityID']),
        activityID: asStringOrNull(json['activityID']),
        contactID: asStringOrNull(json['contactID']),
        purpose: asString(json['purpose']),
        kind: asString(json['kind']),
        title: asString(json['title']),
        dueAt: asDateTime(json['dueAt']),
        remindAt: asDateTime(json['remindAt']),
        state: asString(json['state']),
        version: asInt(json['version']),
        createdAt: asDateTime(json['createdAt']),
        ownerID: asStringOrNull(json['ownerID']),
        orgID: asString(json['orgID']),
        assignmentStatus: asString(json['assignmentStatus']),
        assignmentVersion: asInt(json['assignmentVersion']),
        overdue: asBool(json['overdue']),
      );
}

class ReminderSetting {
  const ReminderSetting({
    required this.userID,
    required this.frequency,
    required this.offsetMinutes,
    required this.quietStart,
    required this.quietEnd,
  });

  final String userID;
  final String frequency;
  final int offsetMinutes;
  final int quietStart;
  final int quietEnd;

  factory ReminderSetting.fromJson(Map<String, dynamic> json) => ReminderSetting(
        userID: asString(json['userID']),
        frequency: asString(json['frequency']),
        offsetMinutes: asInt(json['offsetMinutes']),
        quietStart: asInt(json['quietStart']),
        quietEnd: asInt(json['quietEnd']),
      );
}

class SalesNotice {
  const SalesNotice({
    required this.id,
    required this.taskID,
    required this.userID,
    required this.cycle,
    required this.createdAt,
    this.readAt,
  });

  final String id;
  final String taskID;
  final String userID;
  final String cycle;
  final DateTime? createdAt;
  final DateTime? readAt;

  factory SalesNotice.fromJson(Map<String, dynamic> json) => SalesNotice(
        id: asString(json['id']),
        taskID: asString(json['taskID']),
        userID: asString(json['userID']),
        cycle: asString(json['cycle']),
        createdAt: asDateTime(json['createdAt']),
        readAt: asDateTime(json['readAt']),
      );
}

class LeadView {
  const LeadView({
    required this.lead,
    this.opportunityID,
    required this.history,
  });

  final SalesLead lead;
  final String? opportunityID;
  final List<SalesChange> history;

  factory LeadView.fromJson(Map<String, dynamic> json) => LeadView(
        lead: SalesLead.fromJson(asMap(json['lead'])),
        opportunityID: asStringOrNull(json['opportunityID']),
        history: asMapList(json['history']).map(SalesChange.fromJson).toList(),
      );
}

class OpportunityView {
  const OpportunityView({
    required this.opportunity,
    required this.members,
    required this.history,
  });

  final Opportunity opportunity;
  final List<String> members;
  final List<SalesChange> history;

  factory OpportunityView.fromJson(Map<String, dynamic> json) => OpportunityView(
        opportunity: Opportunity.fromJson(asMap(json['opportunity'])),
        members: asStringList(json['members']),
        history: asMapList(json['history']).map(SalesChange.fromJson).toList(),
      );
}

class CustomerView {
  const CustomerView({
    required this.customer,
    required this.lines,
    required this.members,
    required this.history,
  });

  final Customer customer;
  final List<CustomerLine> lines;
  final List<String> members;
  final List<SalesChange> history;

  factory CustomerView.fromJson(Map<String, dynamic> json) => CustomerView(
        customer: Customer.fromJson(asMap(json['customer'])),
        lines: asMapList(json['lines']).map(CustomerLine.fromJson).toList(),
        members: asStringList(json['members']),
        history: asMapList(json['history']).map(SalesChange.fromJson).toList(),
      );
}

class ActivityView {
  const ActivityView({
    required this.activity,
    required this.opportunityIDs,
    this.customerID,
    required this.attachments,
    required this.partial,
  });

  final Activity activity;
  final List<String> opportunityIDs;
  final String? customerID;
  final List<SalesAttachment> attachments;
  final bool partial;

  factory ActivityView.fromJson(Map<String, dynamic> json) => ActivityView(
        activity: Activity.fromJson(asMap(json['activity'])),
        opportunityIDs: asStringList(json['opportunityIDs']),
        customerID: asStringOrNull(json['customerID']),
        attachments:
            asMapList(json['attachments']).map(SalesAttachment.fromJson).toList(),
        partial: asBool(json['partial']),
      );
}

class SalesTaskView {
  const SalesTaskView({required this.task, required this.history});
  final SalesTask task;
  final List<SalesChange> history;
  factory SalesTaskView.fromJson(Map<String, dynamic> json) => SalesTaskView(
        task: SalesTask.fromJson(asMap(json['task'])),
        history: asMapList(json['history']).map(SalesChange.fromJson).toList(),
      );
}

class WorkbenchView {
  const WorkbenchView({
    required this.tasks,
    required this.overdue,
    required this.today,
    required this.open,
    required this.unread,
  });

  final ListPage<SalesTask> tasks;
  final int overdue;
  final int today;
  final int open;
  final int unread;

  factory WorkbenchView.fromJson(Map<String, dynamic> json) => WorkbenchView(
        tasks: ListPage.fromJson(asMap(json['tasks']), SalesTask.fromJson),
        overdue: asInt(json['overdue']),
        today: asInt(json['today']),
        open: asInt(json['open']),
        unread: asInt(json['unread']),
      );
}

class RollbackImpact {
  const RollbackImpact({
    required this.laterChanges,
    required this.qualifications,
    required this.operations,
    required this.affiliations,
    required this.affected,
    required this.blocked,
  });

  final int laterChanges;
  final int qualifications;
  final int operations;
  final int affiliations;
  final int affected;
  final int blocked;

  factory RollbackImpact.fromJson(Map<String, dynamic> json) => RollbackImpact(
        laterChanges: asInt(json['laterChanges']),
        qualifications: asInt(json['qualifications']),
        operations: asInt(json['operations']),
        affiliations: asInt(json['affiliations']),
        affected: asInt(json['affected']),
        blocked: asInt(json['blocked']),
      );
}
