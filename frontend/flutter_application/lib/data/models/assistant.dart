import 'api.dart';

class AdviceEvidence {
  const AdviceEvidence({
    required this.kind,
    required this.id,
    required this.version,
    required this.assignmentVersion,
    required this.source,
    required this.detail,
  });
  final String kind;
  final String id;
  final int version;
  final int assignmentVersion;
  final String source;
  final String detail;
  factory AdviceEvidence.fromJson(Map<String, dynamic> json) => AdviceEvidence(
        kind: asString(json['kind']),
        id: asString(json['id']),
        version: asInt(json['version']),
        assignmentVersion: asInt(json['assignmentVersion']),
        source: asString(json['source']),
        detail: asString(json['detail']),
      );
}

class Advice {
  const Advice({
    required this.id,
    required this.orgID,
    required this.businessID,
    required this.lineID,
    required this.tool,
    required this.subjectID,
    this.opportunityID,
    required this.facts,
    required this.refs,
    required this.title,
    required this.kind,
    required this.state,
    required this.failure,
    required this.manual,
    required this.version,
    this.taskID,
    required this.note,
    required this.profile,
  });
  final String id;
  final String orgID;
  final String businessID;
  final String lineID;
  final String tool;
  final String subjectID;
  final String? opportunityID;
  final List<AdviceEvidence> facts;
  final List<int> refs;
  final String title;
  final String kind;
  final String state;
  final String failure;
  final bool manual;
  final int version;
  final String? taskID;
  final String note;
  final List<AdviceEvidence> profile;
  factory Advice.fromJson(Map<String, dynamic> json) => Advice(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        businessID: asString(json['businessID']),
        lineID: asString(json['lineID']),
        tool: asString(json['tool']),
        subjectID: asString(json['subjectID']),
        opportunityID: asStringOrNull(json['opportunityID']),
        facts: asMapList(json['facts']).map(AdviceEvidence.fromJson).toList(),
        refs: [
          for (final item in (json['refs'] as List? ?? const [])) asInt(item),
        ],
        title: asString(json['title']),
        kind: asString(json['kind']),
        state: asString(json['state']),
        failure: asString(json['failure']),
        manual: asBool(json['manual']),
        version: asInt(json['version']),
        taskID: asStringOrNull(json['taskID']),
        note: asString(json['note']),
        profile:
            asMapList(json['profile']).map(AdviceEvidence.fromJson).toList(),
      );
}

class AssistantContextView {
  const AssistantContextView({required this.orgID, required this.facts});
  final String orgID;
  final List<AdviceEvidence> facts;
  factory AssistantContextView.fromJson(Map<String, dynamic> json) =>
      AssistantContextView(
        orgID: asString(json['orgID']),
        facts: asMapList(json['facts']).map(AdviceEvidence.fromJson).toList(),
      );
}

class AdviceUsageView {
  const AdviceUsageView({
    required this.requests,
    required this.modelCalls,
    required this.tokens,
    required this.costMicros,
    required this.confirmed,
    this.costPerConfirmedMicros,
  });
  final int requests;
  final int modelCalls;
  final int tokens;
  final int costMicros;
  final int confirmed;
  final int? costPerConfirmedMicros;
  factory AdviceUsageView.fromJson(Map<String, dynamic> json) => AdviceUsageView(
        requests: asInt(json['requests']),
        modelCalls: asInt(json['modelCalls']),
        tokens: asInt(json['tokens']),
        costMicros: asInt(json['costMicros']),
        confirmed: asInt(json['confirmed']),
        costPerConfirmedMicros: asIntOrNull(json['costPerConfirmedMicros']),
      );
}
