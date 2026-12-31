import 'dart:convert';

import '../models/api.dart';
import '../models/pilot.dart';
import '../services/api_client.dart';

class PilotRepository {
  PilotRepository(this._api);
  final ApiClient _api;

  List<T> _list<T>(Object? data, T Function(Map<String, dynamic>) parse) {
    return asMapList(data).map(parse).toList();
  }

  Future<List<CallerView>> identifyCaller({
    required String value,
    required String purpose,
  }) {
    return _api.post(
      '/api/v1/crm/communication/callers',
      body: {'value': value, 'purpose': purpose},
      parse: (data) => _list(data, CallerView.fromJson),
    );
  }

  Future<Communication> inbound(Map<String, Object?> body) {
    return _api.post(
      '/api/v1/crm/communication/inbound',
      body: body,
      parse: (data) => Communication.fromJson(asMap(data)),
    );
  }

  Future<Communication> dial(Map<String, Object?> body) {
    return _api.post(
      '/api/v1/crm/communication/calls',
      body: body,
      parse: (data) => Communication.fromJson(asMap(data)),
    );
  }

  Future<Communication> reply(Map<String, Object?> body) {
    return _api.post(
      '/api/v1/crm/communication/replies',
      body: body,
      parse: (data) => Communication.fromJson(asMap(data)),
    );
  }

  Future<List<Communication>> sessions() {
    return _api.get(
      '/api/v1/crm/communication/sessions',
      parse: (data) => _list(data, Communication.fromJson),
    );
  }

  Future<Communication> session(String id) {
    return _api.get(
      '/api/v1/crm/communication/sessions/$id',
      parse: (data) => Communication.fromJson(asMap(data)),
    );
  }

  Future<Communication> reviewSession({
    required String id,
    required int version,
    required String action,
    required String note,
  }) {
    return _api.post(
      '/api/v1/crm/communication/sessions/$id/reviews',
      body: {'version': version, 'action': action, 'note': note},
      parse: (data) => Communication.fromJson(asMap(data)),
    );
  }

  Future<Communication> stopSession({
    required String id,
    required int version,
    required String action,
    required String note,
  }) {
    return _api.post(
      '/api/v1/crm/communication/sessions/$id/stop',
      body: {'version': version, 'action': action, 'note': note},
      parse: (data) => Communication.fromJson(asMap(data)),
    );
  }

  Future<Communication> dispatch({
    required String id,
    required int version,
    required String action,
    required String note,
  }) {
    return _api.post(
      '/api/v1/crm/communication/sessions/$id/dispatch',
      body: {'version': version, 'action': action, 'note': note},
      parse: (data) => Communication.fromJson(asMap(data)),
    );
  }

  Future<Communication> reconcile({
    required String id,
    required int version,
    required String action,
    required String note,
  }) {
    return _api.post(
      '/api/v1/crm/communication/sessions/$id/reconcile',
      body: {'version': version, 'action': action, 'note': note},
      parse: (data) => Communication.fromJson(asMap(data)),
    );
  }

  Future<RecordingView> record({
    required String id,
    required String consent,
    required List<int> audio,
  }) {
    return _api.post(
      '/api/v1/crm/communication/sessions/$id/recording',
      body: {'consent': consent, 'audio': base64Encode(audio)},
      parse: (data) => RecordingView.fromJson(asMap(data)),
    );
  }

  Future<RecordingView> transcript({
    required String id,
    required int version,
    required String state,
    String text = '',
  }) {
    return _api.post(
      '/api/v1/crm/communication/sessions/$id/transcripts',
      body: {
        'version': version,
        'state': state,
        if (text.isNotEmpty) 'text': text,
      },
      parse: (data) => RecordingView.fromJson(asMap(data)),
    );
  }

  Future<RecordingView> playback(String id) {
    return _api.get(
      '/api/v1/crm/communication/sessions/$id/playback',
      parse: (data) => RecordingView.fromJson(asMap(data)),
    );
  }

  Future<RecordingView> exportRecording(String id) {
    return _api.get(
      '/api/v1/crm/communication/sessions/$id/export',
      parse: (data) => RecordingView.fromJson(asMap(data)),
    );
  }

  Future<RecordingView> eraseRecording({
    required String id,
    required int version,
    required String action,
    required String note,
  }) {
    return _api.post(
      '/api/v1/crm/communication/sessions/$id/erase',
      body: {'version': version, 'action': action, 'note': note},
      parse: (data) => RecordingView.fromJson(asMap(data)),
    );
  }

  Future<CallSummary> draftSummary({
    required String id,
    required String content,
    bool fromTranscript = false,
    String promise = '',
    String? promisorID,
    DateTime? dueAt,
  }) {
    return _api.post(
      '/api/v1/crm/communication/sessions/$id/summaries',
      body: {
        'content': content,
        'fromTranscript': fromTranscript,
        if (promise.isNotEmpty) 'promise': promise,
        if (promisorID != null && promisorID.isNotEmpty) 'promisorID': promisorID,
        if (dueAt != null) 'dueAt': dueAt.toUtc().toIso8601String(),
      },
      parse: (data) => CallSummary.fromJson(asMap(data)),
    );
  }

  Future<CallSummary> summary(String id) {
    return _api.get(
      '/api/v1/crm/communication/summaries/$id',
      parse: (data) => CallSummary.fromJson(asMap(data)),
    );
  }

  Future<CallSummary> decideSummary({
    required String id,
    required int version,
    required String action,
    required String note,
    DateTime? dueAt,
  }) {
    return _api.post(
      '/api/v1/crm/communication/summaries/$id/decisions',
      body: {
        'version': version,
        'action': action,
        'note': note,
        if (dueAt != null) 'dueAt': dueAt.toUtc().toIso8601String(),
      },
      parse: (data) => CallSummary.fromJson(asMap(data)),
    );
  }

  Future<AutomationRule> createRule(Map<String, Object?> body) {
    return _api.post(
      '/api/v1/crm/automation/rules',
      body: body,
      parse: (data) => AutomationRule.fromJson(asMap(data)),
    );
  }

  Future<AutomationRule> rule(String id) {
    return _api.get(
      '/api/v1/crm/automation/rules/$id',
      parse: (data) => AutomationRule.fromJson(asMap(data)),
    );
  }

  Future<RuleFactView> simulateRule({
    required String id,
    required int version,
    required String action,
    required String note,
  }) {
    return _api.post(
      '/api/v1/crm/automation/rules/$id/simulations',
      body: {'version': version, 'action': action, 'note': note},
      parse: (data) => RuleFactView.fromJson(asMap(data)),
    );
  }

  Future<AutomationRule> reviewRule({
    required String id,
    required int version,
    required String action,
    required String note,
  }) {
    return _api.post(
      '/api/v1/crm/automation/rules/$id/reviews',
      body: {'version': version, 'action': action, 'note': note},
      parse: (data) => AutomationRule.fromJson(asMap(data)),
    );
  }

  Future<AutomationRule> activateRule({
    required String id,
    required int version,
    required String action,
    required String note,
  }) {
    return _api.post(
      '/api/v1/crm/automation/rules/$id/activation',
      body: {'version': version, 'action': action, 'note': note},
      parse: (data) => AutomationRule.fromJson(asMap(data)),
    );
  }

  Future<AutomationRule> stopRule({
    required String id,
    required int version,
    required String action,
    required String note,
  }) {
    return _api.post(
      '/api/v1/crm/automation/rules/$id/stop',
      body: {'version': version, 'action': action, 'note': note},
      parse: (data) => AutomationRule.fromJson(asMap(data)),
    );
  }

  Future<RuleRun> runRule(String id) {
    return _api.post(
      '/api/v1/crm/automation/rules/$id/runs',
      parse: (data) => RuleRun.fromJson(asMap(data)),
    );
  }

  Future<List<RuleRun>> ruleRuns(String id) {
    return _api.get(
      '/api/v1/crm/automation/rules/$id/runs',
      parse: (data) => _list(data, RuleRun.fromJson),
    );
  }

  Future<RuleRun> compensateRun({
    required String id,
    required int version,
    required String action,
    required String note,
  }) {
    return _api.post(
      '/api/v1/crm/automation/runs/$id/compensation',
      body: {'version': version, 'action': action, 'note': note},
      parse: (data) => RuleRun.fromJson(asMap(data)),
    );
  }
}
