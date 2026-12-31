import 'api.dart';

class Communication {
  const Communication({
    required this.id,
    required this.orgID,
    required this.businessID,
    required this.contactID,
    required this.personID,
    required this.purpose,
    required this.channel,
    required this.account,
    required this.externalID,
    required this.direction,
    this.parentID,
    required this.body,
    required this.dueAt,
    required this.state,
    required this.version,
    required this.attempts,
    required this.result,
    required this.receipt,
  });
  final String id;
  final String orgID;
  final String businessID;
  final String contactID;
  final String personID;
  final String purpose;
  final String channel;
  final String account;
  final String externalID;
  final String direction;
  final String? parentID;
  final String body;
  final DateTime? dueAt;
  final String state;
  final int version;
  final int attempts;
  final String result;
  final String receipt;
  factory Communication.fromJson(Map<String, dynamic> json) => Communication(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        businessID: asString(json['businessID']),
        contactID: asString(json['contactID']),
        personID: asString(json['personID']),
        purpose: asString(json['purpose']),
        channel: asString(json['channel']),
        account: asString(json['account']),
        externalID: asString(json['externalID']),
        direction: asString(json['direction']),
        parentID: asStringOrNull(json['parentID']),
        body: asString(json['body']),
        dueAt: asDateTime(json['dueAt']),
        state: asString(json['state']),
        version: asInt(json['version']),
        attempts: asInt(json['attempts']),
        result: asString(json['result']),
        receipt: asString(json['receipt']),
      );
}

class CallSummary {
  const CallSummary({
    required this.id,
    required this.communicationID,
    required this.content,
    required this.promise,
    this.promisorID,
    this.dueAt,
    required this.state,
    required this.version,
    this.taskID,
  });
  final String id;
  final String communicationID;
  final String content;
  final String promise;
  final String? promisorID;
  final DateTime? dueAt;
  final String state;
  final int version;
  final String? taskID;
  factory CallSummary.fromJson(Map<String, dynamic> json) => CallSummary(
        id: asString(json['id']),
        communicationID: asString(json['communicationID']),
        content: asString(json['content']),
        promise: asString(json['promise']),
        promisorID: asStringOrNull(json['promisorID']),
        dueAt: asDateTime(json['dueAt']),
        state: asString(json['state']),
        version: asInt(json['version']),
        taskID: asStringOrNull(json['taskID']),
      );
}

class AutomationRule {
  const AutomationRule({
    required this.id,
    required this.orgID,
    required this.businessID,
    required this.lineID,
    required this.name,
    required this.trigger,
    required this.sourceID,
    this.opportunityID,
    required this.threshold,
    required this.action,
    required this.title,
    required this.state,
    required this.version,
  });
  final String id;
  final String orgID;
  final String businessID;
  final String lineID;
  final String name;
  final String trigger;
  final String sourceID;
  final String? opportunityID;
  final int threshold;
  final String action;
  final String title;
  final String state;
  final int version;
  factory AutomationRule.fromJson(Map<String, dynamic> json) => AutomationRule(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        businessID: asString(json['businessID']),
        lineID: asString(json['lineID']),
        name: asString(json['name']),
        trigger: asString(json['trigger']),
        sourceID: asString(json['sourceID']),
        opportunityID: asStringOrNull(json['opportunityID']),
        threshold: asInt(json['threshold']),
        action: asString(json['action']),
        title: asString(json['title']),
        state: asString(json['state']),
        version: asInt(json['version']),
      );
}

class RuleRun {
  const RuleRun({
    required this.id,
    required this.ruleID,
    required this.eventID,
    required this.action,
    required this.state,
    this.taskID,
    this.communicationID,
    required this.version,
  });
  final String id;
  final String ruleID;
  final String eventID;
  final String action;
  final String state;
  final String? taskID;
  final String? communicationID;
  final int version;
  factory RuleRun.fromJson(Map<String, dynamic> json) => RuleRun(
        id: asString(json['id']),
        ruleID: asString(json['ruleID']),
        eventID: asString(json['eventID']),
        action: asString(json['action']),
        state: asString(json['state']),
        taskID: asStringOrNull(json['taskID']),
        communicationID: asStringOrNull(json['communicationID']),
        version: asInt(json['version']),
      );
}

class CallerView {
  const CallerView({
    required this.contactID,
    required this.personID,
    required this.businessID,
    required this.name,
  });
  final String contactID;
  final String personID;
  final String businessID;
  final String name;
  factory CallerView.fromJson(Map<String, dynamic> json) => CallerView(
        contactID: asString(json['contactID']),
        personID: asString(json['personID']),
        businessID: asString(json['businessID']),
        name: asString(json['name']),
      );
}

class RuleFactView {
  const RuleFactView({
    required this.eventID,
    required this.revision,
    required this.period,
    required this.value,
    required this.previous,
    required this.complete,
    required this.matched,
    required this.reason,
  });
  final String eventID;
  final int revision;
  final String period;
  final int value;
  final int previous;
  final bool complete;
  final bool matched;
  final String reason;
  factory RuleFactView.fromJson(Map<String, dynamic> json) => RuleFactView(
        eventID: asString(json['eventID']),
        revision: asInt(json['revision']),
        period: asString(json['period']),
        value: asInt(json['value']),
        previous: asInt(json['previous']),
        complete: asBool(json['complete']),
        matched: asBool(json['matched']),
        reason: asString(json['reason']),
      );
}

class RecordingView {
  const RecordingView({
    required this.communicationID,
    required this.transcript,
    required this.state,
    required this.version,
    required this.expiresAt,
  });
  final String communicationID;
  final String transcript;
  final String state;
  final int version;
  final DateTime? expiresAt;
  factory RecordingView.fromJson(Map<String, dynamic> json) => RecordingView(
        communicationID: asString(json['communicationID']),
        transcript: asString(json['transcript']),
        state: asString(json['state']),
        version: asInt(json['version']),
        expiresAt: asDateTime(json['expiresAt']),
      );
}
