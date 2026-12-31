import 'dart:convert';

import '../models/api.dart';
import '../models/crm.dart';
import '../models/sales.dart';
import '../services/api_client.dart';

class CrmRepository {
  CrmRepository(this._api);
  final ApiClient _api;

  Future<CurrentUser> me() {
    return _api.get(
      '/api/v1/crm/me',
      parse: (data) => CurrentUser.fromJson(asMap(data)),
    );
  }

  Future<ListPage<Business>> businesses({
    String search = '',
    int page = 1,
    int pageSize = 20,
  }) {
    return _api.get(
      '/api/v1/crm/businesses',
      query: _page(page, pageSize, search: search),
      parse: (data) => ListPage.fromJson(asMap(data), Business.fromJson),
    );
  }

  Future<BusinessView> business(String id, {String? on}) {
    return _api.get(
      '/api/v1/crm/businesses/$id',
      query: {if (on != null && on.isNotEmpty) 'on': on},
      parse: (data) => BusinessView.fromJson(asMap(data)),
    );
  }

  Future<void> editBusiness({
    required String id,
    required int version,
    required String evidence,
    String? name,
    String? address,
    String? phone,
    bool cancel = false,
  }) {
    return _api.patch(
      '/api/v1/crm/businesses/$id',
      body: {
        'version': version,
        'evidence': evidence,
        'name': ?name,
        'address': ?address,
        'phone': ?phone,
        if (cancel) 'cancel': true,
      },
      parse: (_) {},
    );
  }

  Future<String> qualifyBusiness({
    required String id,
    required String kind,
    required String number,
    required String evidence,
    required String validFrom,
    String? validUntil,
  }) {
    return _api.post(
      '/api/v1/crm/businesses/$id/qualifications',
      body: {
        'kind': kind,
        'number': number,
        'evidence': evidence,
        'validFrom': validFrom,
        if (validUntil != null && validUntil.isNotEmpty) 'validUntil': validUntil,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<String> createBusiness({
    required String orgID,
    required String name,
    required String evidence,
    String code = '',
    String address = '',
    String phone = '',
  }) {
    return _api.post(
      '/api/v1/crm/businesses',
      body: {
        'orgID': orgID,
        'name': name,
        'code': code,
        'address': address,
        'phone': phone,
        'evidence': evidence,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<ListPage<Location>> locations({
    String search = '',
    int page = 1,
    int pageSize = 20,
  }) {
    return _api.get(
      '/api/v1/crm/locations',
      query: _page(page, pageSize, search: search),
      parse: (data) => ListPage.fromJson(asMap(data), Location.fromJson),
    );
  }

  Future<LocationView> location(String id, {String? on}) {
    return _api.get(
      '/api/v1/crm/locations/$id',
      query: {if (on != null && on.isNotEmpty) 'on': on},
      parse: (data) => LocationView.fromJson(asMap(data)),
    );
  }

  Future<String> openOperation({
    required String locationID,
    required String businessID,
    required String startDate,
    required String evidence,
    String? endDate,
  }) {
    return _api.post(
      '/api/v1/crm/locations/$locationID/operations',
      body: {
        'businessID': businessID,
        'startDate': startDate,
        'evidence': evidence,
        if (endDate != null && endDate.isNotEmpty) 'endDate': endDate,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<void> endOperation(String id, String endDate) {
    return _api.post(
      '/api/v1/crm/operations/$id/end',
      body: {'endDate': endDate},
      parse: (_) {},
    );
  }

  Future<String> createLocation({
    required String orgID,
    required String name,
    required String address,
  }) {
    return _api.post(
      '/api/v1/crm/locations',
      body: {'orgID': orgID, 'name': name, 'address': address},
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<ListPage<Person>> people({
    String search = '',
    int page = 1,
    int pageSize = 20,
  }) {
    return _api.get(
      '/api/v1/crm/people',
      query: _page(page, pageSize, search: search),
      parse: (data) => ListPage.fromJson(asMap(data), Person.fromJson),
    );
  }

  Future<PersonView> person(String id, {String? on}) {
    return _api.get(
      '/api/v1/crm/people/$id',
      query: {if (on != null && on.isNotEmpty) 'on': on},
      parse: (data) => PersonView.fromJson(asMap(data)),
    );
  }

  Future<String> createPerson({
    required String orgID,
    required String name,
    required String source,
  }) {
    return _api.post(
      '/api/v1/crm/people',
      body: {'orgID': orgID, 'name': name, 'source': source},
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<String> joinAffiliation({
    required String personID,
    required String businessID,
    required String startDate,
    required String title,
    required String evidence,
    String department = '',
    String? endDate,
  }) {
    return _api.post(
      '/api/v1/crm/people/$personID/affiliations',
      body: {
        'businessID': businessID,
        'startDate': startDate,
        'title': title,
        'evidence': evidence,
        'department': department,
        if (endDate != null && endDate.isNotEmpty) 'endDate': endDate,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<void> leaveAffiliation(String id, String endDate) {
    return _api.post(
      '/api/v1/crm/affiliations/$id/end',
      body: {'endDate': endDate},
      parse: (_) {},
    );
  }

  Future<String> assignRole({
    required String affiliationID,
    required String businessLine,
    required String role,
    required String evidence,
  }) {
    return _api.post(
      '/api/v1/crm/affiliations/$affiliationID/roles',
      body: {
        'businessLine': businessLine,
        'role': role,
        'evidence': evidence,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<String> createContact({
    required String personID,
    required String channel,
    required String value,
    required String source,
    required String purpose,
    required DateTime expiresAt,
    bool preferred = false,
    bool refused = false,
  }) {
    return _api.post(
      '/api/v1/crm/people/$personID/contacts',
      body: {
        'channel': channel,
        'value': value,
        'source': source,
        'purpose': purpose,
        'preferred': preferred,
        'refused': refused,
        'expiresAt': expiresAt.toUtc().toIso8601String(),
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<void> updateContactPreference({
    required String id,
    required int version,
    required bool preferred,
    required bool refused,
  }) {
    return _api.put(
      '/api/v1/crm/contacts/$id/preference',
      body: {
        'preferred': preferred,
        'refused': refused,
        'version': version,
      },
      parse: (_) {},
    );
  }

  Future<List<Contact>> contacts(String personID, {required String purpose}) {
    return _api.get(
      '/api/v1/crm/people/$personID/contacts',
      query: {'purpose': purpose},
      parse: (data) {
        if (data is List) {
          return asMapList(data).map(Contact.fromJson).toList();
        }
        final map = asMap(data);
        if (map['items'] is List) {
          return asMapList(map['items']).map(Contact.fromJson).toList();
        }
        return const <Contact>[];
      },
    );
  }

  Future<ListPage<Brand>> brands({
    String search = '',
    int page = 1,
    int pageSize = 20,
  }) {
    return _api.get(
      '/api/v1/crm/brands',
      query: _page(page, pageSize, search: search),
      parse: (data) => ListPage.fromJson(asMap(data), Brand.fromJson),
    );
  }

  Future<Brand> brand(String id) {
    return _api.get(
      '/api/v1/crm/brands/$id',
      parse: (data) => Brand.fromJson(asMap(data)),
    );
  }

  Future<String> createBrand({required String orgID, required String name}) {
    return _api.post(
      '/api/v1/crm/brands',
      body: {'orgID': orgID, 'name': name},
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<String> createRelation({
    required String fromType,
    required String fromID,
    required String toType,
    required String toID,
    required String kind,
    required String startDate,
    required String source,
    required String basis,
    required int confidence,
    required bool inferred,
    required DateTime discoveredAt,
    int? ratioBPS,
    String participationScope = '',
    String? endDate,
  }) {
    return _api.post(
      '/api/v1/crm/relations',
      body: {
        'from': {'type': fromType, 'id': fromID},
        'to': {'type': toType, 'id': toID},
        'kind': kind,
        'startDate': startDate,
        'ratioBPS': ?ratioBPS,
        if (participationScope.isNotEmpty) 'participationScope': participationScope,
        if (endDate != null && endDate.isNotEmpty) 'endDate': endDate,
        'evidence': {
          'source': source,
          'basis': basis,
          'confidence': confidence,
          'inferred': inferred,
          'discoveredAt': discoveredAt.toUtc().toIso8601String(),
        },
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<void> addRelationEvidence({
    required String id,
    required int version,
    required String source,
    required String basis,
    required int confidence,
    required bool inferred,
    required DateTime discoveredAt,
  }) {
    return _api.post(
      '/api/v1/crm/relations/$id/evidence',
      body: {
        'version': version,
        'evidence': {
          'source': source,
          'basis': basis,
          'confidence': confidence,
          'inferred': inferred,
          'discoveredAt': discoveredAt.toUtc().toIso8601String(),
        },
      },
      parse: (_) {},
    );
  }

  Future<void> reviewRelation({
    required String id,
    required int version,
    required String decision,
    required String note,
    int proofVersion = 0,
  }) {
    return _api.post(
      '/api/v1/crm/relations/$id/review',
      body: {
        'version': version,
        'decision': decision,
        'note': note,
        if (proofVersion > 0) 'proofVersion': proofVersion,
      },
      parse: (_) {},
    );
  }

  Future<void> endRelation({
    required String id,
    required int version,
    required String endDate,
    required String note,
  }) {
    return _api.post(
      '/api/v1/crm/relations/$id/end',
      body: {'version': version, 'endDate': endDate, 'note': note},
      parse: (_) {},
    );
  }

  Future<ListPage<Relation>> relations({
    int page = 1,
    int pageSize = 20,
    String? nodeType,
    String? nodeID,
    String? kind,
    String? state,
  }) {
    return _api.get(
      '/api/v1/crm/relations',
      query: {
        ..._page(page, pageSize),
        if (nodeType != null && nodeType.isNotEmpty) 'nodeType': nodeType,
        if (nodeID != null && nodeID.isNotEmpty) 'nodeID': nodeID,
        if (kind != null && kind.isNotEmpty) 'kind': kind,
        if (state != null && state.isNotEmpty) 'state': state,
      },
      parse: (data) => ListPage.fromJson(asMap(data), Relation.fromJson),
    );
  }

  Future<RelationView> relation(String id) {
    return _api.get(
      '/api/v1/crm/relations/$id',
      parse: (data) => RelationView.fromJson(asMap(data)),
    );
  }

  Future<PathView> relationPaths({
    required String fromType,
    required String fromID,
    String? toType,
    String? toID,
    int depth = 3,
  }) {
    return _api.get(
      '/api/v1/crm/relation-paths',
      query: {
        'fromType': fromType,
        'fromID': fromID,
        if (toType != null && toType.isNotEmpty) 'toType': toType,
        if (toID != null && toID.isNotEmpty) 'toID': toID,
        'depth': '$depth',
      },
      parse: (data) => PathView.fromJson(asMap(data)),
    );
  }

  Future<String> createImportSource({
    required String orgID,
    required String name,
    required String permission,
    required String purpose,
    required Map<String, String> mapping,
    required DateTime expiresAt,
  }) {
    return _api.post(
      '/api/v1/crm/import-sources',
      body: {
        'orgID': orgID,
        'name': name,
        'permission': permission,
        'purpose': purpose,
        'mapping': mapping,
        'expiresAt': expiresAt.toUtc().toIso8601String(),
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<ListPage<ImportSource>> importSources({int page = 1}) {
    return _api.get(
      '/api/v1/crm/import-sources',
      query: _page(page, 20),
      parse: (data) => ListPage.fromJson(asMap(data), ImportSource.fromJson),
    );
  }

  Future<ListPage<ImportBatch>> imports({int page = 1}) {
    return _api.get(
      '/api/v1/crm/imports',
      query: _page(page, 20),
      parse: (data) => ListPage.fromJson(asMap(data), ImportBatch.fromJson),
    );
  }

  Future<ImportView> importBatch(String id) {
    return _api.get(
      '/api/v1/crm/imports/$id',
      parse: (data) => ImportView.fromJson(asMap(data)),
    );
  }

  Future<ListPage<ImportRow>> importRows(String id, {String? result}) {
    return _api.get(
      '/api/v1/crm/imports/$id/rows',
      query: {
        ..._page(1, 50),
        if (result != null && result.isNotEmpty) 'result': result,
      },
      parse: (data) => ListPage.fromJson(asMap(data), ImportRow.fromJson),
    );
  }

  Future<String> previewImport({
    required String sourceID,
    required DateTime collectedAt,
    required List<Map<String, String>> rows,
  }) {
    return _api.post(
      '/api/v1/crm/imports/preview',
      body: {
        'sourceID': sourceID,
        'collectedAt': collectedAt.toUtc().toIso8601String(),
        'rows': rows,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<String> previewImportCSV({
    required String sourceID,
    required DateTime collectedAt,
    required String csv,
  }) {
    return _api.postRaw(
      '/api/v1/crm/imports/preview-csv',
      query: {
        'sourceID': sourceID,
        'collectedAt': collectedAt.toUtc().toIso8601String(),
      },
      body: csv.codeUnits,
      contentType: 'text/csv; charset=utf-8',
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<void> reviewImportRow({
    required String id,
    required int rowNo,
    required String decision,
    required String evidence,
    String? businessID,
    int version = 0,
  }) {
    return _api.post(
      '/api/v1/crm/imports/$id/review',
      body: {
        'rowNo': rowNo,
        'decision': decision,
        'evidence': evidence,
        if (businessID != null && businessID.isNotEmpty) 'businessID': businessID,
        if (version > 0) 'version': version,
      },
      parse: (_) {},
    );
  }

  Future<RollbackImpact> rollbackImpact(String id) {
    return _api.get(
      '/api/v1/crm/imports/$id/rollback-impact',
      parse: (data) => RollbackImpact.fromJson(asMap(data)),
    );
  }

  Future<void> rollbackImport(String id) {
    return _api.post(
      '/api/v1/crm/imports/$id/rollback',
      parse: (_) {},
    );
  }

  Future<void> commitImport(String id) {
    return _api.post(
      '/api/v1/crm/imports/$id/commit',
      parse: (_) {},
    );
  }

  Future<void> cancelImport(String id) {
    return _api.post(
      '/api/v1/crm/imports/$id/cancel',
      parse: (_) {},
    );
  }

  Future<String> registerResponsibility({
    required String resourceType,
    required String resourceID,
    required String orgID,
    required String ownerID,
  }) {
    return _api.post(
      '/api/v1/crm/responsibilities',
      body: {
        'resourceType': resourceType,
        'resourceID': resourceID,
        'orgID': orgID,
        'ownerID': ownerID,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<int> releaseInactive(String ownerID) {
    return _api.post(
      '/api/v1/crm/responsibilities/release-inactive',
      body: {'ownerID': ownerID},
      parse: (data) => asInt(asMap(data)['count']),
    );
  }

  Future<ListPage<Responsibility>> responsibilities({
    String? ownerID,
    String? status,
    int page = 1,
  }) {
    return _api.get(
      '/api/v1/crm/responsibilities',
      query: {
        ..._page(page, 20),
        if (ownerID != null && ownerID.isNotEmpty) 'ownerID': ownerID,
        if (status != null && status.isNotEmpty) 'status': status,
      },
      parse: (data) => ListPage.fromJson(asMap(data), Responsibility.fromJson),
    );
  }

  Future<ListPage<ResponsibilityChange>> responsibilityHistory(String id) {
    return _api.get(
      '/api/v1/crm/responsibilities/$id/history',
      query: _page(1, 50),
      parse: (data) =>
          ListPage.fromJson(asMap(data), ResponsibilityChange.fromJson),
    );
  }

  Future<void> transferResponsibility({
    required String id,
    required int version,
    required String orgID,
    required String ownerID,
  }) {
    return _api.post(
      '/api/v1/crm/responsibilities/$id/transfer',
      body: {'version': version, 'orgID': orgID, 'ownerID': ownerID},
      parse: (_) {},
    );
  }

  Future<void> acceptResponsibility(String id, int version) {
    return _api.post(
      '/api/v1/crm/responsibilities/$id/accept',
      body: {'version': version},
      parse: (_) {},
    );
  }

  Future<WorkbenchView> workbench({int page = 1, int pageSize = 20}) {
    return _api.get(
      '/api/v1/crm/workbench',
      query: _page(page, pageSize),
      parse: (data) => WorkbenchView.fromJson(asMap(data)),
    );
  }

  Future<ReminderSetting> reminderSettings() {
    return _api.get(
      '/api/v1/crm/reminder-settings',
      parse: (data) => ReminderSetting.fromJson(asMap(data)),
    );
  }

  Future<void> configureReminders({
    required String frequency,
    required int offsetMinutes,
    required int quietStart,
    required int quietEnd,
  }) {
    return _api.put(
      '/api/v1/crm/reminder-settings',
      body: {
        'frequency': frequency,
        'offsetMinutes': offsetMinutes,
        'quietStart': quietStart,
        'quietEnd': quietEnd,
      },
      parse: (_) {},
    );
  }

  Future<ListPage<SalesLine>> salesLines({int page = 1, int pageSize = 20}) {
    return _api.get(
      '/api/v1/crm/sales-lines',
      query: _page(page, pageSize),
      parse: (data) => ListPage.fromJson(asMap(data), SalesLine.fromJson),
    );
  }

  Future<String> createSalesLine({
    required String orgID,
    required String name,
    required List<String> sources,
    List<String>? stages,
  }) {
    return _api.post(
      '/api/v1/crm/sales-lines',
      body: {
        'orgID': orgID,
        'name': name,
        'sources': sources,
        if (stages != null && stages.isNotEmpty) 'stages': stages,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<ListPage<SalesLead>> leads({
    int page = 1,
    int pageSize = 20,
    String? businessID,
    String? lineID,
    String? ownerID,
    String? state,
  }) {
    return _api.get(
      '/api/v1/crm/leads',
      query: {
        ..._page(page, pageSize),
        if (businessID != null && businessID.isNotEmpty) 'businessID': businessID,
        if (lineID != null && lineID.isNotEmpty) 'lineID': lineID,
        if (ownerID != null && ownerID.isNotEmpty) 'ownerID': ownerID,
        if (state != null && state.isNotEmpty) 'state': state,
      },
      parse: (data) => ListPage.fromJson(asMap(data), SalesLead.fromJson),
    );
  }

  Future<LeadView> lead(String id) {
    return _api.get(
      '/api/v1/crm/leads/$id',
      parse: (data) => LeadView.fromJson(asMap(data)),
    );
  }

  Future<String> createLead({
    required String businessID,
    required String lineID,
    required String source,
  }) {
    return _api.post(
      '/api/v1/crm/leads',
      body: {'businessID': businessID, 'lineID': lineID, 'source': source},
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<void> actLead({
    required String id,
    required int version,
    required String action,
    String note = '',
    String resumeWhen = '',
  }) {
    return _api.post(
      '/api/v1/crm/leads/$id/actions',
      body: {
        'version': version,
        'action': action,
        if (note.isNotEmpty) 'note': note,
        if (resumeWhen.isNotEmpty) 'resumeWhen': resumeWhen,
      },
      parse: (_) {},
    );
  }

  Future<void> allocateLead({
    required String id,
    required int version,
    required String note,
    String? ownerID,
  }) {
    return _api.post(
      '/api/v1/crm/leads/$id/allocation',
      body: {
        'version': version,
        'note': note,
        if (ownerID != null && ownerID.isNotEmpty) 'ownerID': ownerID,
      },
      parse: (_) {},
    );
  }

  Future<String> convertLead({
    required String id,
    required int version,
    required String needs,
    required String nextStep,
    String decisionChain = '',
  }) {
    return _api.post(
      '/api/v1/crm/leads/$id/convert',
      body: {
        'version': version,
        'needs': needs,
        'nextStep': nextStep,
        if (decisionChain.isNotEmpty) 'decisionChain': decisionChain,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<ListPage<Opportunity>> opportunities({
    int page = 1,
    int pageSize = 20,
    String? businessID,
    String? lineID,
    String? ownerID,
    String? state,
    String? stage,
  }) {
    return _api.get(
      '/api/v1/crm/opportunities',
      query: {
        ..._page(page, pageSize),
        if (businessID != null && businessID.isNotEmpty) 'businessID': businessID,
        if (lineID != null && lineID.isNotEmpty) 'lineID': lineID,
        if (ownerID != null && ownerID.isNotEmpty) 'ownerID': ownerID,
        if (state != null && state.isNotEmpty) 'state': state,
        if (stage != null && stage.isNotEmpty) 'stage': stage,
      },
      parse: (data) => ListPage.fromJson(asMap(data), Opportunity.fromJson),
    );
  }

  Future<OpportunityView> opportunity(String id) {
    return _api.get(
      '/api/v1/crm/opportunities/$id',
      parse: (data) => OpportunityView.fromJson(asMap(data)),
    );
  }

  Future<String> createOpportunity({
    required String businessID,
    required String lineID,
    required String needs,
    required String nextStep,
    String decisionChain = '',
  }) {
    return _api.post(
      '/api/v1/crm/opportunities',
      body: {
        'businessID': businessID,
        'lineID': lineID,
        'needs': needs,
        'nextStep': nextStep,
        if (decisionChain.isNotEmpty) 'decisionChain': decisionChain,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<void> actOpportunity({
    required String id,
    required int version,
    required String action,
    String stage = '',
    String needs = '',
    String decisionChain = '',
    String nextStep = '',
    int? amountCents,
    int? probability,
    DateTime? expectedAt,
    DateTime? reviewAt,
    String note = '',
  }) {
    return _api.post(
      '/api/v1/crm/opportunities/$id/actions',
      body: {
        'version': version,
        'action': action,
        if (stage.isNotEmpty) 'stage': stage,
        if (needs.isNotEmpty) 'needs': needs,
        if (decisionChain.isNotEmpty) 'decisionChain': decisionChain,
        if (nextStep.isNotEmpty) 'nextStep': nextStep,
        'amountCents': ?amountCents,
        'probability': ?probability,
        if (expectedAt != null) 'expectedAt': expectedAt.toUtc().toIso8601String(),
        if (reviewAt != null) 'reviewAt': reviewAt.toUtc().toIso8601String(),
        if (note.isNotEmpty) 'note': note,
      },
      parse: (_) {},
    );
  }

  Future<void> winOpportunity({
    required String id,
    required int version,
    required String evidence,
    required String conditions,
  }) {
    return _api.post(
      '/api/v1/crm/opportunities/$id/win',
      body: {
        'version': version,
        'evidence': evidence,
        'conditions': conditions,
      },
      parse: (_) {},
    );
  }

  Future<String> restartOpportunity({
    required String id,
    required int version,
    required String needs,
    required String nextStep,
    String decisionChain = '',
  }) {
    return _api.post(
      '/api/v1/crm/opportunities/$id/restart',
      body: {
        'version': version,
        'needs': needs,
        'nextStep': nextStep,
        if (decisionChain.isNotEmpty) 'decisionChain': decisionChain,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<ListPage<Customer>> customers({
    int page = 1,
    int pageSize = 20,
    String? businessID,
    String? lineID,
    String? ownerID,
    String? state,
  }) {
    return _api.get(
      '/api/v1/crm/customers',
      query: {
        ..._page(page, pageSize),
        if (businessID != null && businessID.isNotEmpty) 'businessID': businessID,
        if (lineID != null && lineID.isNotEmpty) 'lineID': lineID,
        if (ownerID != null && ownerID.isNotEmpty) 'ownerID': ownerID,
        if (state != null && state.isNotEmpty) 'state': state,
      },
      parse: (data) => ListPage.fromJson(asMap(data), Customer.fromJson),
    );
  }

  Future<CustomerView> customer(String id) {
    return _api.get(
      '/api/v1/crm/customers/$id',
      parse: (data) => CustomerView.fromJson(asMap(data)),
    );
  }

  Future<String> createCustomer({
    required String businessID,
    required String lineID,
    required String ownerID,
    required String tier,
    required String proofType,
    required String evidence,
  }) {
    return _api.post(
      '/api/v1/crm/customers',
      body: {
        'businessID': businessID,
        'lineID': lineID,
        'ownerID': ownerID,
        'tier': tier,
        'proofType': proofType,
        'evidence': evidence,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<void> actCustomer({
    required String id,
    required int version,
    required String action,
    required String note,
    String? lineID,
    String tier = '',
    String proofType = '',
    String evidence = '',
  }) {
    return _api.post(
      '/api/v1/crm/customers/$id/actions',
      body: {
        'version': version,
        'action': action,
        'note': note,
        if (lineID != null && lineID.isNotEmpty) 'lineID': lineID,
        if (tier.isNotEmpty) 'tier': tier,
        if (proofType.isNotEmpty) 'proofType': proofType,
        if (evidence.isNotEmpty) 'evidence': evidence,
      },
      parse: (_) {},
    );
  }

  Future<void> setSalesMember({
    required String responsibilityID,
    required int version,
    required String userID,
    bool remove = false,
  }) {
    return _api.post(
      '/api/v1/crm/responsibilities/$responsibilityID/members',
      body: {'version': version, 'userID': userID, 'remove': remove},
      parse: (_) {},
    );
  }

  Future<ListPage<Activity>> activities({
    int page = 1,
    int pageSize = 20,
    String? businessID,
    String? kind,
  }) {
    return _api.get(
      '/api/v1/crm/activities',
      query: {
        ..._page(page, pageSize),
        if (businessID != null && businessID.isNotEmpty) 'businessID': businessID,
        if (kind != null && kind.isNotEmpty) 'kind': kind,
      },
      parse: (data) => ListPage.fromJson(asMap(data), Activity.fromJson),
    );
  }

  Future<ActivityView> activity(String id) {
    return _api.get(
      '/api/v1/crm/activities/$id',
      parse: (data) => ActivityView.fromJson(asMap(data)),
    );
  }

  Future<String> createActivity({
    required String businessID,
    required String kind,
    required DateTime occurredAt,
    required String summary,
    String objection = '',
    List<String> participants = const [],
    List<String> opportunityIDs = const [],
    String? customerID,
  }) {
    return _api.post(
      '/api/v1/crm/activities',
      body: {
        'businessID': businessID,
        'kind': kind,
        'occurredAt': occurredAt.toUtc().toIso8601String(),
        'summary': summary,
        if (objection.isNotEmpty) 'objection': objection,
        if (participants.isNotEmpty) 'participants': participants,
        if (opportunityIDs.isNotEmpty) 'opportunityIDs': opportunityIDs,
        if (customerID != null && customerID.isNotEmpty) 'customerID': customerID,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<String> addAttachment({
    required String activityID,
    required String name,
    required String purpose,
    required List<int> content,
    required DateTime expiresAt,
  }) {
    return _api.post(
      '/api/v1/crm/activities/$activityID/attachments',
      body: {
        'name': name,
        'purpose': purpose,
        'content': base64Encode(content),
        'expiresAt': expiresAt.toUtc().toIso8601String(),
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<String> attachmentContent(String id) {
    return _api.get(
      '/api/v1/crm/attachments/$id',
      parse: (data) {
        final raw = asMap(data)['content'];
        if (raw is String && raw.isNotEmpty) {
          try {
            return utf8.decode(base64Decode(raw));
          } on FormatException {
            return raw;
          }
        }
        return '';
      },
    );
  }

  Future<ListPage<SalesTask>> actions({
    int page = 1,
    int pageSize = 20,
    String? businessID,
    String? state,
    String? kind,
  }) {
    return _api.get(
      '/api/v1/crm/actions',
      query: {
        ..._page(page, pageSize),
        if (businessID != null && businessID.isNotEmpty) 'businessID': businessID,
        if (state != null && state.isNotEmpty) 'state': state,
        if (kind != null && kind.isNotEmpty) 'kind': kind,
      },
      parse: (data) => ListPage.fromJson(asMap(data), SalesTask.fromJson),
    );
  }

  Future<SalesTaskView> action(String id) {
    return _api.get(
      '/api/v1/crm/actions/$id',
      parse: (data) => SalesTaskView.fromJson(asMap(data)),
    );
  }

  Future<String> createAction({
    required String businessID,
    required String kind,
    required String title,
    required DateTime dueAt,
    String? activityID,
    String? contactID,
    String purpose = '',
  }) {
    return _api.post(
      '/api/v1/crm/actions',
      body: {
        'businessID': businessID,
        'kind': kind,
        'title': title,
        'dueAt': dueAt.toUtc().toIso8601String(),
        if (activityID != null && activityID.isNotEmpty) 'activityID': activityID,
        if (contactID != null && contactID.isNotEmpty) 'contactID': contactID,
        if (purpose.isNotEmpty) 'purpose': purpose,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<void> actAction({
    required String id,
    required int version,
    required String action,
    String note = '',
  }) {
    return _api.post(
      '/api/v1/crm/actions/$id/status',
      body: {
        'version': version,
        'action': action,
        if (note.isNotEmpty) 'note': note,
      },
      parse: (_) {},
    );
  }

  Future<ListPage<SalesNotice>> inbox({int page = 1, int pageSize = 20}) {
    return _api.get(
      '/api/v1/crm/inbox',
      query: _page(page, pageSize),
      parse: (data) => ListPage.fromJson(asMap(data), SalesNotice.fromJson),
    );
  }

  Future<SalesTaskView> openInbox(String id) {
    return _api.get(
      '/api/v1/crm/inbox/$id/target',
      parse: (data) => SalesTaskView.fromJson(asMap(data)),
    );
  }

  Future<void> readInbox(String id) {
    return _api.post('/api/v1/crm/inbox/$id/read', parse: (_) {});
  }

  Future<List<SearchHit>> searchAll(String keyword) async {
    final query = keyword.trim();
    if (query.isEmpty) return const [];
    final hits = <SearchHit>[];
    Future<void> collect(Future<void> Function() run) async {
      try {
        await run();
      } on ApiException {
        // 某一类资源无权限时继续展示其余结果。
      }
    }

    await Future.wait([
      collect(() async {
        final page = await businesses(search: query, pageSize: 8);
        hits.addAll([
          for (final item in page.items)
            SearchHit(
              kind: '主体',
              id: item.id,
              title: item.name,
              subtitle: [item.code, item.address].where((e) => e.isNotEmpty).join(' · '),
              route: '/businesses/${item.id}',
            ),
        ]);
      }),
      collect(() async {
        final page = await people(search: query, pageSize: 8);
        hits.addAll([
          for (final item in page.items)
            SearchHit(
              kind: '人员',
              id: item.id,
              title: item.name,
              subtitle: item.source,
              route: '/people/${item.id}',
            ),
        ]);
      }),
      collect(() async {
        final page = await brands(search: query, pageSize: 8);
        hits.addAll([
          for (final item in page.items)
            SearchHit(
              kind: '品牌',
              id: item.id,
              title: item.name,
              subtitle: item.orgID,
              route: '/brands/${item.id}',
            ),
        ]);
      }),
      collect(() async {
        final page = await locations(search: query, pageSize: 8);
        hits.addAll([
          for (final item in page.items)
            SearchHit(
              kind: '场所',
              id: item.id,
              title: item.name,
              subtitle: item.address,
              route: '/locations/${item.id}',
            ),
        ]);
      }),
    ]);
    return hits;
  }

  Map<String, String> _page(int page, int pageSize, {String search = ''}) {
    return {
      'page': '$page',
      'pageSize': '$pageSize',
      if (search.trim().isNotEmpty) 'search': search.trim(),
    };
  }
}
