import '../models/api.dart';
import '../models/assistant.dart';
import '../services/api_client.dart';

class AssistantRepository {
  AssistantRepository(this._api);
  final ApiClient _api;

  Map<String, Object?> _input({
    required String tool,
    required String businessID,
    required String lineID,
    required String subjectID,
    String? opportunityID,
  }) {
    return {
      'tool': tool,
      'businessID': businessID,
      'lineID': lineID,
      'subjectID': subjectID,
      if (opportunityID != null && opportunityID.isNotEmpty)
        'opportunityID': opportunityID,
    };
  }

  Future<AssistantContextView> preview({
    required String tool,
    required String businessID,
    required String lineID,
    required String subjectID,
    String? opportunityID,
  }) {
    return _api.post(
      '/api/v1/crm/assistant/context',
      body: _input(
        tool: tool,
        businessID: businessID,
        lineID: lineID,
        subjectID: subjectID,
        opportunityID: opportunityID,
      ),
      parse: (data) => AssistantContextView.fromJson(asMap(data)),
    );
  }

  Future<Advice> generate({
    required String tool,
    required String businessID,
    required String lineID,
    required String subjectID,
    String? opportunityID,
  }) {
    return _api.post(
      '/api/v1/crm/assistant/suggestions',
      body: _input(
        tool: tool,
        businessID: businessID,
        lineID: lineID,
        subjectID: subjectID,
        opportunityID: opportunityID,
      ),
      parse: (data) => Advice.fromJson(asMap(data)),
    );
  }

  Future<Advice> suggestion(String id) {
    return _api.get(
      '/api/v1/crm/assistant/suggestions/$id',
      parse: (data) => Advice.fromJson(asMap(data)),
    );
  }

  Future<Advice> manual({
    required String id,
    required int version,
    required String title,
    required String kind,
    required List<int> refs,
  }) {
    return _api.post(
      '/api/v1/crm/assistant/suggestions/$id/manual',
      body: {
        'version': version,
        'title': title,
        'kind': kind,
        'refs': refs,
      },
      parse: (data) => Advice.fromJson(asMap(data)),
    );
  }

  Future<Advice> decide({
    required String id,
    required int version,
    required String action,
    required String note,
    DateTime? dueAt,
  }) {
    return _api.post(
      '/api/v1/crm/assistant/suggestions/$id/decisions',
      body: {
        'version': version,
        'action': action,
        'note': note,
        if (dueAt != null) 'dueAt': dueAt.toUtc().toIso8601String(),
      },
      parse: (data) => Advice.fromJson(asMap(data)),
    );
  }

  Future<AdviceUsageView> usage(String lineID) {
    return _api.get(
      '/api/v1/crm/assistant/usage',
      query: {'lineID': lineID},
      parse: (data) => AdviceUsageView.fromJson(asMap(data)),
    );
  }
}
