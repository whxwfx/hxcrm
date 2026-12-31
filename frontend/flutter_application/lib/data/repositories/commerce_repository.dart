import '../models/api.dart';
import '../models/commerce.dart';
import '../services/api_client.dart';

class CommerceRepository {
  CommerceRepository(this._api);
  final ApiClient _api;

  Map<String, String> _page(int page, int pageSize) => {
        'page': '$page',
        'pageSize': '$pageSize',
      };

  Future<ListPage<Product>> products({int page = 1, int pageSize = 20}) {
    return _api.get(
      '/api/v1/crm/products',
      query: _page(page, pageSize),
      parse: (data) => ListPage.fromJson(asMap(data), Product.fromJson),
    );
  }

  Future<String> createProduct({
    required String orgID,
    required String lineID,
    required String name,
    required String unit,
    required String currency,
    required int priceCents,
  }) {
    return _api.post(
      '/api/v1/crm/products',
      body: {
        'orgID': orgID,
        'lineID': lineID,
        'name': name,
        'unit': unit,
        'currency': currency,
        'priceCents': priceCents,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<ListPage<Quote>> quotes({int page = 1, int pageSize = 20}) {
    return _api.get(
      '/api/v1/crm/quotes',
      query: _page(page, pageSize),
      parse: (data) => ListPage.fromJson(asMap(data), Quote.fromJson),
    );
  }

  Future<QuoteView> quote(String id) {
    return _api.get(
      '/api/v1/crm/quotes/$id',
      parse: (data) => QuoteView.fromJson(asMap(data)),
    );
  }

  Future<String> createQuote({
    required String businessID,
    required String lineID,
    required DateTime validUntil,
    required String note,
    required List<Map<String, Object>> items,
    String? opportunityID,
  }) {
    return _api.post(
      '/api/v1/crm/quotes',
      body: {
        'businessID': businessID,
        'lineID': lineID,
        'validUntil': validUntil.toUtc().toIso8601String(),
        'note': note,
        'items': items,
        if (opportunityID != null && opportunityID.isNotEmpty)
          'opportunityID': opportunityID,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<ListPage<Contract>> contracts({int page = 1, int pageSize = 20}) {
    return _api.get(
      '/api/v1/crm/contracts',
      query: _page(page, pageSize),
      parse: (data) => ListPage.fromJson(asMap(data), Contract.fromJson),
    );
  }

  Future<ContractView> contract(String id) {
    return _api.get(
      '/api/v1/crm/contracts/$id',
      parse: (data) => ContractView.fromJson(asMap(data)),
    );
  }

  Future<String> createContract({
    required String quoteID,
    required String kind,
    required String number,
    required String terms,
    required DateTime startAt,
    required DateTime endAt,
    required List<Map<String, String>> parties,
    List<String> locationIDs = const [],
    String outstanding = '',
  }) {
    return _api.post(
      '/api/v1/crm/contracts',
      body: {
        'quoteID': quoteID,
        'kind': kind,
        'number': number,
        'terms': terms,
        'startAt': startAt.toUtc().toIso8601String(),
        'endAt': endAt.toUtc().toIso8601String(),
        'parties': parties,
        if (locationIDs.isNotEmpty) 'locationIDs': locationIDs,
        if (outstanding.isNotEmpty) 'outstanding': outstanding,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<void> actContract({
    required String id,
    required int version,
    required String action,
    required String note,
    String? outstanding,
  }) {
    return _api.post(
      '/api/v1/crm/contracts/$id/actions',
      body: {
        'version': version,
        'action': action,
        'note': note,
        'outstanding': ?outstanding,
      },
      parse: (_) {},
    );
  }

  Future<void> reviewContract({
    required String id,
    required int version,
    required String decision,
    required String note,
  }) {
    return _api.post(
      '/api/v1/crm/contracts/$id/reviews',
      body: {'version': version, 'decision': decision, 'note': note},
      parse: (_) {},
    );
  }

  Future<void> signContract({
    required String id,
    required int version,
    required List<Map<String, String>> signatures,
  }) {
    return _api.post(
      '/api/v1/crm/contracts/$id/signatures',
      body: {'version': version, 'signatures': signatures},
      parse: (_) {},
    );
  }

  Future<ListPage<Cooperation>> cooperations({int page = 1, int pageSize = 20}) {
    return _api.get(
      '/api/v1/crm/cooperations',
      query: _page(page, pageSize),
      parse: (data) => ListPage.fromJson(asMap(data), Cooperation.fromJson),
    );
  }

  Future<CooperationView> cooperation(String id) {
    return _api.get(
      '/api/v1/crm/cooperations/$id',
      parse: (data) => CooperationView.fromJson(asMap(data)),
    );
  }

  Future<String> createCooperation({
    required String customerID,
    required String lineID,
    required String scope,
    String? contractID,
    String outstanding = '',
    List<String> locationIDs = const [],
  }) {
    return _api.post(
      '/api/v1/crm/cooperations',
      body: {
        'customerID': customerID,
        'lineID': lineID,
        'scope': scope,
        if (contractID != null && contractID.isNotEmpty) 'contractID': contractID,
        if (outstanding.isNotEmpty) 'outstanding': outstanding,
        if (locationIDs.isNotEmpty) 'locationIDs': locationIDs,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<void> actCooperation({
    required String id,
    required int version,
    required String action,
    required String note,
    String? locationID,
    String? outstanding,
  }) {
    return _api.post(
      '/api/v1/crm/cooperations/$id/actions',
      body: {
        'version': version,
        'action': action,
        'note': note,
        if (locationID != null && locationID.isNotEmpty) 'locationID': locationID,
        'outstanding': ?outstanding,
      },
      parse: (_) {},
    );
  }

  Future<void> setCooperationMember({
    required String id,
    required int assignmentVersion,
    required String userID,
    bool remove = false,
  }) {
    return _api.post(
      '/api/v1/crm/cooperations/$id/members',
      body: {
        'assignmentVersion': assignmentVersion,
        'userID': userID,
        'remove': remove,
      },
      parse: (_) {},
    );
  }

  Future<ListPage<MetricSource>> metricSources({int page = 1, int pageSize = 20}) {
    return _api.get(
      '/api/v1/crm/metric-sources',
      query: _page(page, pageSize),
      parse: (data) => ListPage.fromJson(asMap(data), MetricSource.fromJson),
    );
  }

  Future<String> createMetricSource({
    required String orgID,
    required String lineID,
    required String system,
    required String metric,
    required String unit,
    required String permission,
    required DateTime expiresAt,
  }) {
    return _api.post(
      '/api/v1/crm/metric-sources',
      body: {
        'orgID': orgID,
        'lineID': lineID,
        'system': system,
        'metric': metric,
        'unit': unit,
        'permission': permission,
        'expiresAt': expiresAt.toUtc().toIso8601String(),
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<ListPage<MetricBinding>> metricBindings(String id, {int page = 1}) {
    return _api.get(
      '/api/v1/crm/metric-sources/$id/bindings',
      query: _page(page, 20),
      parse: (data) => ListPage.fromJson(asMap(data), MetricBinding.fromJson),
    );
  }

  Future<String> bindMetric({
    required String id,
    required String externalID,
    required String businessID,
    required String evidence,
  }) {
    return _api.post(
      '/api/v1/crm/metric-sources/$id/bindings',
      body: {
        'externalID': externalID,
        'businessID': businessID,
        'evidence': evidence,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<ListPage<MetricEvent>> metricEvents(
    String id, {
    int page = 1,
    String? period,
    String? state,
  }) {
    return _api.get(
      '/api/v1/crm/metric-sources/$id/events',
      query: {
        ..._page(page, 20),
        if (period != null && period.isNotEmpty) 'period': period,
        if (state != null && state.isNotEmpty) 'state': state,
      },
      parse: (data) => ListPage.fromJson(asMap(data), MetricEvent.fromJson),
    );
  }

  Future<MetricEvent> syncMetric({
    required String id,
    required String eventID,
    required String externalID,
    required String period,
    required int revision,
    required int value,
    required bool complete,
    required DateTime occurredAt,
  }) {
    return _api.post(
      '/api/v1/crm/metric-sources/$id/events',
      body: {
        'eventID': eventID,
        'externalID': externalID,
        'period': period,
        'revision': revision,
        'value': value,
        'complete': complete,
        'occurredAt': occurredAt.toUtc().toIso8601String(),
      },
      parse: (data) => MetricEvent.fromJson(asMap(data)),
    );
  }

  Future<ReconcileView> reconcileMetric({
    required String id,
    required String period,
    required int expected,
  }) {
    return _api.post(
      '/api/v1/crm/metric-sources/$id/reconcile',
      body: {'period': period, 'expected': expected},
      parse: (data) => ReconcileView.fromJson(asMap(data)),
    );
  }

  Future<ListPage<MarketSnapshot>> marketSnapshots({
    int page = 1,
    String? lineID,
    String? period,
  }) {
    return _api.get(
      '/api/v1/crm/market-snapshots',
      query: {
        ..._page(page, 20),
        if (lineID != null && lineID.isNotEmpty) 'lineID': lineID,
        if (period != null && period.isNotEmpty) 'period': period,
      },
      parse: (data) => ListPage.fromJson(asMap(data), MarketSnapshot.fromJson),
    );
  }

  Future<String> createMarketSnapshot({
    required String orgID,
    required String lineID,
    required String region,
    required String definition,
    required String period,
    required bool denominatorKnown,
    List<Map<String, Object?>> targets = const [],
    List<String> brandIDs = const [],
  }) {
    return _api.post(
      '/api/v1/crm/market-snapshots',
      body: {
        'orgID': orgID,
        'lineID': lineID,
        'region': region,
        'definition': definition,
        'period': period,
        'denominatorKnown': denominatorKnown,
        if (targets.isNotEmpty) 'targets': targets,
        if (brandIDs.isNotEmpty) 'brandIDs': brandIDs,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<MarketView> marketSnapshot(String id, {int page = 1}) {
    return _api.get(
      '/api/v1/crm/market-snapshots/$id',
      query: _page(page, 20),
      parse: (data) => MarketView.fromJson(asMap(data)),
    );
  }

  Future<String> exportMarketSnapshot(String id) {
    return _api.getText('/api/v1/crm/market-snapshots/$id/export');
  }
}
