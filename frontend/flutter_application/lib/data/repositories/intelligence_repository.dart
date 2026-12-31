import '../models/api.dart';
import '../models/intelligence.dart';
import '../services/api_client.dart';

class IntelligenceRepository {
  IntelligenceRepository(this._api);
  final ApiClient _api;

  Map<String, String> _page(int page, int pageSize, {String search = ''}) => {
        'page': '$page',
        'pageSize': '$pageSize',
        if (search.trim().isNotEmpty) 'search': search.trim(),
      };

  Future<ListPage<IntelSource>> sources({int page = 1}) {
    return _api.get(
      '/api/v1/crm/intelligence/sources',
      query: _page(page, 20),
      parse: (data) => ListPage.fromJson(asMap(data), IntelSource.fromJson),
    );
  }

  Future<String> createSource({
    required String orgID,
    required String name,
    required String host,
    required String kind,
    required String license,
    DateTime? expiresAt,
  }) {
    return _api.post(
      '/api/v1/crm/intelligence/sources',
      body: {
        'orgID': orgID,
        'name': name,
        'host': host,
        'kind': kind,
        'license': license,
        if (expiresAt != null) 'expiresAt': expiresAt.toUtc().toIso8601String(),
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<void> disableSource(String id) {
    return _api.post(
      '/api/v1/crm/intelligence/sources/$id/disable',
      parse: (_) {},
    );
  }

  Future<ListPage<IntelSubscription>> subscriptions({int page = 1}) {
    return _api.get(
      '/api/v1/crm/intelligence/subscriptions',
      query: _page(page, 20),
      parse: (data) => ListPage.fromJson(asMap(data), IntelSubscription.fromJson),
    );
  }

  Future<String> createSubscription({
    required String orgID,
    required String lineID,
    required String region,
    required String industry,
    required List<String> keywords,
    String? sourceID,
  }) {
    return _api.post(
      '/api/v1/crm/intelligence/subscriptions',
      body: {
        'orgID': orgID,
        'lineID': lineID,
        'region': region,
        'industry': industry,
        'keywords': keywords,
        if (sourceID != null && sourceID.isNotEmpty) 'sourceID': sourceID,
      },
      parse: (data) => asString(asMap(data)['id']),
    );
  }

  Future<void> cancelSubscription(String id) {
    return _api.post(
      '/api/v1/crm/intelligence/subscriptions/$id/cancel',
      parse: (_) {},
    );
  }

  Future<ListPage<IntelEvent>> events({
    int page = 1,
    String search = '',
    String? lineID,
    String? region,
  }) {
    return _api.get(
      '/api/v1/crm/intelligence/events',
      query: {
        ..._page(page, 20, search: search),
        if (lineID != null && lineID.isNotEmpty) 'lineID': lineID,
        if (region != null && region.isNotEmpty) 'region': region,
      },
      parse: (data) => ListPage.fromJson(asMap(data), IntelEvent.fromJson),
    );
  }

  Future<IntelEventView> event(String id) {
    return _api.get(
      '/api/v1/crm/intelligence/events/$id',
      parse: (data) => IntelEventView.fromJson(asMap(data)),
    );
  }

  Future<ListPage<IntelArticle>> articles(String id, {int page = 1}) {
    return _api.get(
      '/api/v1/crm/intelligence/events/$id/articles',
      query: _page(page, 20),
      parse: (data) => ListPage.fromJson(asMap(data), IntelArticle.fromJson),
    );
  }

  Future<IntelReceiptView> recordArticle(Map<String, Object?> body) {
    return _api.post(
      '/api/v1/crm/intelligence/articles',
      body: body,
      parse: (data) => IntelReceiptView.fromJson(asMap(data)),
    );
  }

  Future<ListPage<IntelImpact>> candidates(String editionID, {int page = 1}) {
    return _api.get(
      '/api/v1/crm/intelligence/editions/$editionID/candidates',
      query: _page(page, 20),
      parse: (data) => ListPage.fromJson(asMap(data), IntelImpact.fromJson),
    );
  }

  Future<void> decideEdition({
    required String editionID,
    required int version,
    required String action,
    required String note,
    List<Map<String, Object>> targets = const [],
  }) {
    return _api.post(
      '/api/v1/crm/intelligence/editions/$editionID/decisions',
      body: {
        'version': version,
        'action': action,
        'note': note,
        if (targets.isNotEmpty) 'targets': targets,
      },
      parse: (_) {},
    );
  }

  Future<ListPage<IntelImpact>> impacts(String editionID, {int page = 1}) {
    return _api.get(
      '/api/v1/crm/intelligence/editions/$editionID/impacts',
      query: _page(page, 20),
      parse: (data) => ListPage.fromJson(asMap(data), IntelImpact.fromJson),
    );
  }

  Future<ListPage<IntelNotice>> notices({int page = 1}) {
    return _api.get(
      '/api/v1/crm/intelligence/notices',
      query: _page(page, 20),
      parse: (data) => ListPage.fromJson(asMap(data), IntelNotice.fromJson),
    );
  }

  Future<void> readNotice(String id) {
    return _api.post(
      '/api/v1/crm/intelligence/notices/$id/read',
      parse: (_) {},
    );
  }
}
