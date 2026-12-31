import 'api.dart';

class CurrentUser {
  const CurrentUser({
    required this.userID,
    this.displayName = '',
    this.application = '',
    this.clientID = '',
    this.authzVersion = 0,
    this.permissions = const [],
  });
  final String userID;
  final String displayName;
  final String application;
  final String clientID;
  final int authzVersion;
  final List<String> permissions;
  factory CurrentUser.fromJson(Map<String, dynamic> json) => CurrentUser(
        userID: asString(json['userID']),
        displayName: asString(json['displayName']),
        application: asString(json['application']),
        clientID: asString(json['clientID']),
        authzVersion: asInt(json['authzVersion']),
        permissions: asStringList(json['permissions']),
      );
}

class Business {
  const Business({
    required this.id,
    required this.orgID,
    required this.ownerID,
    required this.name,
    required this.createdAt,
    required this.code,
    required this.address,
    required this.phone,
    required this.status,
    required this.version,
  });

  final String id;
  final String orgID;
  final String ownerID;
  final String name;
  final DateTime? createdAt;
  final String code;
  final String address;
  final String phone;
  final String status;
  final int version;

  factory Business.fromJson(Map<String, dynamic> json) => Business(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        ownerID: asString(json['ownerID']),
        name: asString(json['name']),
        createdAt: asDateTime(json['createdAt']),
        code: asString(json['code']),
        address: asString(json['address']),
        phone: asString(json['phone']),
        status: asString(json['status']),
        version: asInt(json['version']),
      );
}

class BusinessRevision {
  const BusinessRevision({
    required this.version,
    required this.name,
    required this.address,
    required this.phone,
    required this.status,
    required this.evidence,
    required this.actorID,
    required this.requestID,
    required this.createdAt,
  });

  final int version;
  final String name;
  final String address;
  final String phone;
  final String status;
  final String evidence;
  final String actorID;
  final String requestID;
  final DateTime? createdAt;

  factory BusinessRevision.fromJson(Map<String, dynamic> json) =>
      BusinessRevision(
        version: asInt(json['version']),
        name: asString(json['name']),
        address: asString(json['address']),
        phone: asString(json['phone']),
        status: asString(json['status']),
        evidence: asString(json['evidence']),
        actorID: asString(json['actorID']),
        requestID: asString(json['requestID']),
        createdAt: asDateTime(json['createdAt']),
      );
}

class Qualification {
  const Qualification({
    required this.id,
    required this.kind,
    required this.number,
    required this.evidence,
    required this.validFrom,
    this.validUntil,
  });

  final String id;
  final String kind;
  final String number;
  final String evidence;
  final String validFrom;
  final String? validUntil;

  factory Qualification.fromJson(Map<String, dynamic> json) => Qualification(
        id: asString(json['id']),
        kind: asString(json['kind']),
        number: asString(json['number']),
        evidence: asString(json['evidence']),
        validFrom: asString(json['validFrom']),
        validUntil: asStringOrNull(json['validUntil']),
      );
}

class Location {
  const Location({
    required this.id,
    required this.orgID,
    required this.ownerID,
    required this.name,
    required this.createdAt,
    required this.address,
  });

  final String id;
  final String orgID;
  final String ownerID;
  final String name;
  final DateTime? createdAt;
  final String address;

  factory Location.fromJson(Map<String, dynamic> json) => Location(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        ownerID: asString(json['ownerID']),
        name: asString(json['name']),
        createdAt: asDateTime(json['createdAt']),
        address: asString(json['address']),
      );
}

class Operation {
  const Operation({
    required this.id,
    required this.businessID,
    required this.locationID,
    required this.startDate,
    this.endDate,
    required this.evidence,
  });

  final String id;
  final String businessID;
  final String locationID;
  final String startDate;
  final String? endDate;
  final String evidence;

  factory Operation.fromJson(Map<String, dynamic> json) => Operation(
        id: asString(json['id']),
        businessID: asString(json['businessID']),
        locationID: asString(json['locationID']),
        startDate: asString(json['startDate']),
        endDate: asStringOrNull(json['endDate']),
        evidence: asString(json['evidence']),
      );
}

class Person {
  const Person({
    required this.id,
    required this.orgID,
    required this.ownerID,
    required this.name,
    required this.createdAt,
    required this.source,
  });

  final String id;
  final String orgID;
  final String ownerID;
  final String name;
  final DateTime? createdAt;
  final String source;

  factory Person.fromJson(Map<String, dynamic> json) => Person(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        ownerID: asString(json['ownerID']),
        name: asString(json['name']),
        createdAt: asDateTime(json['createdAt']),
        source: asString(json['source']),
      );
}

class Affiliation {
  const Affiliation({
    required this.id,
    required this.businessID,
    required this.personID,
    required this.startDate,
    this.endDate,
    required this.department,
    required this.title,
    required this.evidence,
  });

  final String id;
  final String businessID;
  final String personID;
  final String startDate;
  final String? endDate;
  final String department;
  final String title;
  final String evidence;

  factory Affiliation.fromJson(Map<String, dynamic> json) => Affiliation(
        id: asString(json['id']),
        businessID: asString(json['businessID']),
        personID: asString(json['personID']),
        startDate: asString(json['startDate']),
        endDate: asStringOrNull(json['endDate']),
        department: asString(json['department']),
        title: asString(json['title']),
        evidence: asString(json['evidence']),
      );
}

class DecisionRole {
  const DecisionRole({
    required this.id,
    required this.affiliationID,
    required this.businessLine,
    required this.role,
    required this.evidence,
  });

  final String id;
  final String affiliationID;
  final String businessLine;
  final String role;
  final String evidence;

  factory DecisionRole.fromJson(Map<String, dynamic> json) => DecisionRole(
        id: asString(json['id']),
        affiliationID: asString(json['affiliationID']),
        businessLine: asString(json['businessLine']),
        role: asString(json['role']),
        evidence: asString(json['evidence']),
      );
}

class Contact {
  const Contact({
    required this.id,
    required this.channel,
    required this.value,
    required this.source,
    required this.purpose,
    required this.preferred,
    required this.refused,
    required this.expiresAt,
    required this.version,
  });

  final String id;
  final String channel;
  final String value;
  final String source;
  final String purpose;
  final bool preferred;
  final bool refused;
  final DateTime? expiresAt;
  final int version;

  factory Contact.fromJson(Map<String, dynamic> json) => Contact(
        id: asString(json['id']),
        channel: asString(json['channel']),
        value: asString(json['value']),
        source: asString(json['source']),
        purpose: asString(json['purpose']),
        preferred: asBool(json['preferred']),
        refused: asBool(json['refused']),
        expiresAt: asDateTime(json['expiresAt']),
        version: asInt(json['version']),
      );
}

class BusinessView {
  const BusinessView({
    required this.business,
    required this.revisions,
    required this.qualifications,
    required this.operations,
    required this.affiliations,
    required this.roles,
  });

  final Business business;
  final List<BusinessRevision> revisions;
  final List<Qualification> qualifications;
  final List<Operation> operations;
  final List<Affiliation> affiliations;
  final List<DecisionRole> roles;

  factory BusinessView.fromJson(Map<String, dynamic> json) => BusinessView(
        business: Business.fromJson(asMap(json['business'])),
        revisions: asMapList(json['revisions']).map(BusinessRevision.fromJson).toList(),
        qualifications:
            asMapList(json['qualifications']).map(Qualification.fromJson).toList(),
        operations: asMapList(json['operations']).map(Operation.fromJson).toList(),
        affiliations:
            asMapList(json['affiliations']).map(Affiliation.fromJson).toList(),
        roles: asMapList(json['roles']).map(DecisionRole.fromJson).toList(),
      );
}

class LocationView {
  const LocationView({required this.location, required this.operations});
  final Location location;
  final List<Operation> operations;
  factory LocationView.fromJson(Map<String, dynamic> json) => LocationView(
        location: Location.fromJson(asMap(json['location'])),
        operations: asMapList(json['operations']).map(Operation.fromJson).toList(),
      );
}

class PersonView {
  const PersonView({
    required this.person,
    required this.affiliations,
    required this.roles,
  });
  final Person person;
  final List<Affiliation> affiliations;
  final List<DecisionRole> roles;
  factory PersonView.fromJson(Map<String, dynamic> json) => PersonView(
        person: Person.fromJson(asMap(json['person'])),
        affiliations:
            asMapList(json['affiliations']).map(Affiliation.fromJson).toList(),
        roles: asMapList(json['roles']).map(DecisionRole.fromJson).toList(),
      );
}

class Brand {
  const Brand({
    required this.id,
    required this.orgID,
    required this.ownerID,
    required this.name,
    required this.createdAt,
  });
  final String id;
  final String orgID;
  final String ownerID;
  final String name;
  final DateTime? createdAt;
  factory Brand.fromJson(Map<String, dynamic> json) => Brand(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        ownerID: asString(json['ownerID']),
        name: asString(json['name']),
        createdAt: asDateTime(json['createdAt']),
      );
}

class NodeRef {
  const NodeRef({required this.type, required this.id});
  final String type;
  final String id;
  factory NodeRef.fromJson(Map<String, dynamic> json) =>
      NodeRef(type: asString(json['type']), id: asString(json['id']));
}

class Relation {
  const Relation({
    required this.id,
    required this.orgID,
    required this.ownerID,
    required this.from,
    required this.to,
    required this.kind,
    this.ratioBPS,
    required this.participationScope,
    required this.startDate,
    required this.discoveredAt,
    required this.createdAt,
    required this.version,
    required this.state,
    this.endDate,
    this.proofVersion,
  });

  final String id;
  final String orgID;
  final String ownerID;
  final NodeRef from;
  final NodeRef to;
  final String kind;
  final int? ratioBPS;
  final String participationScope;
  final String startDate;
  final DateTime? discoveredAt;
  final DateTime? createdAt;
  final int version;
  final String state;
  final String? endDate;
  final int? proofVersion;

  factory Relation.fromJson(Map<String, dynamic> json) => Relation(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        ownerID: asString(json['ownerID']),
        from: NodeRef.fromJson(asMap(json['from'])),
        to: NodeRef.fromJson(asMap(json['to'])),
        kind: asString(json['kind']),
        ratioBPS: asIntOrNull(json['ratioBPS']),
        participationScope: asString(json['participationScope']),
        startDate: asString(json['startDate']),
        discoveredAt: asDateTime(json['discoveredAt']),
        createdAt: asDateTime(json['createdAt']),
        version: asInt(json['version']),
        state: asString(json['state']),
        endDate: asStringOrNull(json['endDate']),
        proofVersion: asIntOrNull(json['proofVersion']),
      );
}

class RelationEvidence {
  const RelationEvidence({
    required this.source,
    required this.basis,
    required this.confidence,
    required this.inferred,
    required this.discoveredAt,
  });
  final String source;
  final String basis;
  final int confidence;
  final bool inferred;
  final DateTime? discoveredAt;
  factory RelationEvidence.fromJson(Map<String, dynamic> json) =>
      RelationEvidence(
        source: asString(json['source']),
        basis: asString(json['basis']),
        confidence: asInt(json['confidence']),
        inferred: asBool(json['inferred']),
        discoveredAt: asDateTime(json['discoveredAt']),
      );
}

class RelationChange {
  const RelationChange({
    required this.version,
    required this.state,
    required this.action,
    required this.note,
    this.evidence,
    required this.actorID,
    required this.requestID,
    required this.createdAt,
  });
  final int version;
  final String state;
  final String action;
  final String note;
  final RelationEvidence? evidence;
  final String actorID;
  final String requestID;
  final DateTime? createdAt;
  factory RelationChange.fromJson(Map<String, dynamic> json) => RelationChange(
        version: asInt(json['version']),
        state: asString(json['state']),
        action: asString(json['action']),
        note: asString(json['note']),
        evidence: json['evidence'] == null
            ? null
            : RelationEvidence.fromJson(asMap(json['evidence'])),
        actorID: asString(json['actorID']),
        requestID: asString(json['requestID']),
        createdAt: asDateTime(json['createdAt']),
      );
}

class RelationView {
  const RelationView({required this.relation, required this.changes});
  final Relation relation;
  final List<RelationChange> changes;
  factory RelationView.fromJson(Map<String, dynamic> json) => RelationView(
        relation: Relation.fromJson(asMap(json['relation'])),
        changes: asMapList(json['changes']).map(RelationChange.fromJson).toList(),
      );
}

class GraphNode {
  const GraphNode({required this.type, required this.id, required this.name});
  final String type;
  final String id;
  final String name;
  factory GraphNode.fromJson(Map<String, dynamic> json) => GraphNode(
        type: asString(json['type']),
        id: asString(json['id']),
        name: asString(json['name']),
      );
}

class GraphEdge {
  const GraphEdge({required this.relation, required this.proof});
  final Relation relation;
  final RelationEvidence proof;
  factory GraphEdge.fromJson(Map<String, dynamic> json) => GraphEdge(
        relation: Relation.fromJson(asMap(json['relation'])),
        proof: RelationEvidence.fromJson(asMap(json['proof'])),
      );
}

class PathView {
  const PathView({
    required this.nodes,
    required this.edges,
    required this.path,
    required this.commonShareholders,
    required this.depth,
    required this.nodeLimit,
    required this.edgeLimit,
    required this.truncated,
  });
  final List<GraphNode> nodes;
  final List<GraphEdge> edges;
  final List<String> path;
  final List<NodeRef> commonShareholders;
  final int depth;
  final int nodeLimit;
  final int edgeLimit;
  final bool truncated;
  factory PathView.fromJson(Map<String, dynamic> json) => PathView(
        nodes: asMapList(json['nodes']).map(GraphNode.fromJson).toList(),
        edges: asMapList(json['edges']).map(GraphEdge.fromJson).toList(),
        path: [
          for (final item in (json['path'] as List? ?? const [])) item.toString(),
        ],
        commonShareholders: asMapList(json['commonShareholders'])
            .map(NodeRef.fromJson)
            .toList(),
        depth: asInt(json['depth']),
        nodeLimit: asInt(json['nodeLimit']),
        edgeLimit: asInt(json['edgeLimit']),
        truncated: asBool(json['truncated']),
      );
}

class ImportSource {
  const ImportSource({
    required this.id,
    required this.orgID,
    required this.name,
    required this.permission,
    required this.purpose,
    required this.expiresAt,
  });
  final String id;
  final String orgID;
  final String name;
  final String permission;
  final String purpose;
  final DateTime? expiresAt;
  factory ImportSource.fromJson(Map<String, dynamic> json) => ImportSource(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        name: asString(json['name']),
        permission: asString(json['permission']),
        purpose: asString(json['purpose']),
        expiresAt: asDateTime(json['expiresAt']),
      );
}

class ImportBatch {
  const ImportBatch({
    required this.id,
    required this.orgID,
    required this.sourceID,
    required this.state,
    required this.total,
    required this.processed,
    required this.message,
    required this.createdAt,
    required this.updatedAt,
  });
  final String id;
  final String orgID;
  final String sourceID;
  final String state;
  final int total;
  final int processed;
  final String message;
  final DateTime? createdAt;
  final DateTime? updatedAt;
  factory ImportBatch.fromJson(Map<String, dynamic> json) => ImportBatch(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        sourceID: asString(json['sourceID']),
        state: asString(json['state']),
        total: asInt(json['total']),
        processed: asInt(json['processed']),
        message: asString(json['message']),
        createdAt: asDateTime(json['createdAt']),
        updatedAt: asDateTime(json['updatedAt']),
      );
}

class ImportView {
  const ImportView({
    required this.batch,
    required this.counts,
    required this.repeat,
  });
  final ImportBatch batch;
  final Map<String, int> counts;
  final bool repeat;
  factory ImportView.fromJson(Map<String, dynamic> json) {
    final raw = asMap(json['counts']);
    return ImportView(
      batch: ImportBatch.fromJson(asMap(json['batch'])),
      counts: {
        for (final entry in raw.entries) entry.key: asInt(entry.value),
      },
      repeat: asBool(json['repeat']),
    );
  }
}

class ImportRow {
  const ImportRow({
    required this.rowNo,
    required this.plan,
    required this.result,
    required this.reason,
    this.businessID,
    required this.decision,
    this.expectedVersion = 0,
  });
  final int rowNo;
  final String plan;
  final String result;
  final String reason;
  final String? businessID;
  final String decision;
  final int expectedVersion;
  factory ImportRow.fromJson(Map<String, dynamic> json) => ImportRow(
        rowNo: asInt(json['rowNo']),
        plan: asString(json['plan']),
        result: asString(json['result']),
        reason: asString(json['reason']),
        businessID: asStringOrNull(json['businessID']),
        decision: asString(json['decision']),
        expectedVersion: asInt(json['expectedVersion']),
      );
}

class Responsibility {
  const Responsibility({
    required this.id,
    required this.resourceType,
    required this.resourceID,
    required this.orgID,
    this.ownerID,
    required this.createdBy,
    required this.status,
    required this.version,
  });
  final String id;
  final String resourceType;
  final String resourceID;
  final String orgID;
  final String? ownerID;
  final String createdBy;
  final String status;
  final int version;
  factory Responsibility.fromJson(Map<String, dynamic> json) => Responsibility(
        id: asString(json['id']),
        resourceType: asString(json['resourceType']),
        resourceID: asString(json['resourceID']),
        orgID: asString(json['orgID']),
        ownerID: asStringOrNull(json['ownerID']),
        createdBy: asString(json['createdBy']),
        status: asString(json['status']),
        version: asInt(json['version']),
      );
}

class ResponsibilityChange {
  const ResponsibilityChange({
    required this.version,
    required this.action,
    required this.orgID,
    this.ownerID,
    required this.actorID,
    required this.requestID,
    required this.createdAt,
  });
  final int version;
  final String action;
  final String orgID;
  final String? ownerID;
  final String actorID;
  final String requestID;
  final DateTime? createdAt;
  factory ResponsibilityChange.fromJson(Map<String, dynamic> json) =>
      ResponsibilityChange(
        version: asInt(json['version']),
        action: asString(json['action']),
        orgID: asString(json['orgID']),
        ownerID: asStringOrNull(json['ownerID']),
        actorID: asString(json['actorID']),
        requestID: asString(json['requestID']),
        createdAt: asDateTime(json['createdAt']),
      );
}

class SearchHit {
  const SearchHit({
    required this.kind,
    required this.id,
    required this.title,
    required this.subtitle,
    required this.route,
  });
  final String kind;
  final String id;
  final String title;
  final String subtitle;
  final String route;
}
