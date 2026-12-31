import 'api.dart';

class IntelSource {
  const IntelSource({
    required this.id,
    required this.orgID,
    required this.name,
    required this.host,
    required this.kind,
    required this.license,
    this.expiresAt,
    this.disabledAt,
  });
  final String id;
  final String orgID;
  final String name;
  final String host;
  final String kind;
  final String license;
  final DateTime? expiresAt;
  final DateTime? disabledAt;
  factory IntelSource.fromJson(Map<String, dynamic> json) => IntelSource(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        name: asString(json['name']),
        host: asString(json['host']),
        kind: asString(json['kind']),
        license: asString(json['license']),
        expiresAt: asDateTime(json['expiresAt']),
        disabledAt: asDateTime(json['disabledAt']),
      );
}

class IntelSubscription {
  const IntelSubscription({
    required this.id,
    required this.orgID,
    required this.lineID,
    this.sourceID,
    required this.region,
    required this.industry,
    required this.keywords,
    this.cancelledAt,
  });
  final String id;
  final String orgID;
  final String lineID;
  final String? sourceID;
  final String region;
  final String industry;
  final List<String> keywords;
  final DateTime? cancelledAt;
  factory IntelSubscription.fromJson(Map<String, dynamic> json) =>
      IntelSubscription(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        lineID: asString(json['lineID']),
        sourceID: asStringOrNull(json['sourceID']),
        region: asString(json['region']),
        industry: asString(json['industry']),
        keywords: asStringList(json['keywords']),
        cancelledAt: asDateTime(json['cancelledAt']),
      );
}

class IntelEvent {
  const IntelEvent({
    required this.id,
    required this.orgID,
    required this.issuer,
    required this.documentNo,
    required this.createdAt,
  });
  final String id;
  final String orgID;
  final String issuer;
  final String documentNo;
  final DateTime? createdAt;
  factory IntelEvent.fromJson(Map<String, dynamic> json) => IntelEvent(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        issuer: asString(json['issuer']),
        documentNo: asString(json['documentNo']),
        createdAt: asDateTime(json['createdAt']),
      );
}

class IntelArticle {
  const IntelArticle({
    required this.id,
    required this.eventID,
    required this.sourceID,
    required this.title,
    required this.body,
    required this.kind,
    required this.original,
    required this.revision,
    required this.region,
    required this.link,
  });
  final String id;
  final String eventID;
  final String sourceID;
  final String title;
  final String body;
  final String kind;
  final bool original;
  final int revision;
  final String region;
  final String link;
  factory IntelArticle.fromJson(Map<String, dynamic> json) => IntelArticle(
        id: asString(json['id']),
        eventID: asString(json['eventID']),
        sourceID: asString(json['sourceID']),
        title: asString(json['title']),
        body: asString(json['body']),
        kind: asString(json['kind']),
        original: asBool(json['original']),
        revision: asInt(json['revision']),
        region: asString(json['region']),
        link: asString(json['link']),
      );
}

class IntelEdition {
  const IntelEdition({
    required this.id,
    required this.eventID,
    required this.kind,
    required this.revision,
    required this.title,
    required this.region,
    required this.state,
    required this.version,
  });
  final String id;
  final String eventID;
  final String kind;
  final int revision;
  final String title;
  final String region;
  final String state;
  final int version;
  factory IntelEdition.fromJson(Map<String, dynamic> json) => IntelEdition(
        id: asString(json['id']),
        eventID: asString(json['eventID']),
        kind: asString(json['kind']),
        revision: asInt(json['revision']),
        title: asString(json['title']),
        region: asString(json['region']),
        state: asString(json['state']),
        version: asInt(json['version']),
      );
}

class IntelDecision {
  const IntelDecision({
    required this.editionID,
    required this.version,
    required this.action,
    required this.note,
    required this.createdAt,
  });
  final String editionID;
  final int version;
  final String action;
  final String note;
  final DateTime? createdAt;
  factory IntelDecision.fromJson(Map<String, dynamic> json) => IntelDecision(
        editionID: asString(json['editionID']),
        version: asInt(json['version']),
        action: asString(json['action']),
        note: asString(json['note']),
        createdAt: asDateTime(json['createdAt']),
      );
}

class IntelImpact {
  const IntelImpact({
    required this.editionID,
    required this.opportunityID,
    required this.businessID,
    required this.opportunityVersion,
    required this.assignmentVersion,
    required this.businessVersion,
    required this.name,
    required this.region,
    required this.reason,
    required this.keyword,
  });
  final String editionID;
  final String opportunityID;
  final String businessID;
  final int opportunityVersion;
  final int assignmentVersion;
  final int businessVersion;
  final String name;
  final String region;
  final String reason;
  final String keyword;
  factory IntelImpact.fromJson(Map<String, dynamic> json) => IntelImpact(
        editionID: asString(json['editionID']),
        opportunityID: asString(json['opportunityID']),
        businessID: asString(json['businessID']),
        opportunityVersion: asInt(json['opportunityVersion']),
        assignmentVersion: asInt(json['assignmentVersion']),
        businessVersion: asInt(json['businessVersion']),
        name: asString(json['name']),
        region: asString(json['region']),
        reason: asString(json['reason']),
        keyword: asString(json['keyword']),
      );
}

class IntelNotice {
  const IntelNotice({
    required this.id,
    required this.eventID,
    required this.editionID,
    required this.action,
    required this.createdAt,
    this.readAt,
  });
  final String id;
  final String eventID;
  final String editionID;
  final String action;
  final DateTime? createdAt;
  final DateTime? readAt;
  factory IntelNotice.fromJson(Map<String, dynamic> json) => IntelNotice(
        id: asString(json['id']),
        eventID: asString(json['eventID']),
        editionID: asString(json['editionID']),
        action: asString(json['action']),
        createdAt: asDateTime(json['createdAt']),
        readAt: asDateTime(json['readAt']),
      );
}

class IntelEventView {
  const IntelEventView({
    required this.event,
    required this.editions,
    this.currentID,
    required this.decisions,
  });
  final IntelEvent event;
  final List<IntelEdition> editions;
  final String? currentID;
  final List<IntelDecision> decisions;
  factory IntelEventView.fromJson(Map<String, dynamic> json) => IntelEventView(
        event: IntelEvent.fromJson(asMap(json['event'])),
        editions: asMapList(json['editions']).map(IntelEdition.fromJson).toList(),
        currentID: asStringOrNull(json['currentID']),
        decisions:
            asMapList(json['decisions']).map(IntelDecision.fromJson).toList(),
      );
}

class IntelReceiptView {
  const IntelReceiptView({
    required this.eventID,
    required this.articleID,
    this.editionID,
  });
  final String eventID;
  final String articleID;
  final String? editionID;
  factory IntelReceiptView.fromJson(Map<String, dynamic> json) =>
      IntelReceiptView(
        eventID: asString(json['eventID']),
        articleID: asString(json['articleID']),
        editionID: asStringOrNull(json['editionID']),
      );
}
