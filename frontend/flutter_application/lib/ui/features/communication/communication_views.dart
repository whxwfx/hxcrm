import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import '../../../data/models/api.dart';
import '../../../data/models/pilot.dart';
import '../../../data/repositories/pilot_repository.dart';
import '../../core/theme.dart';
import '../../core/widgets/app_widgets.dart';
import '../../core/widgets/create_dialogs.dart';

class CommunicationListView extends StatefulWidget {
  const CommunicationListView({super.key});
  @override
  State<CommunicationListView> createState() => _CommunicationListViewState();
}

class _CommunicationListViewState extends State<CommunicationListView> {
  bool _loading = true;
  String _error = '';
  List<Communication> _rows = const [];

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = '';
    });
    try {
      final rows = await context.read<PilotRepository>().sessions();
      if (!mounted) return;
      setState(() {
        _rows = rows;
        _loading = false;
      });
    } on ApiException catch (err) {
      if (!mounted) return;
      setState(() {
        _error = err.message;
        _loading = false;
      });
    }
  }

  Future<void> _inbound() async {
    final values = await showCreateDialog(
      context: context,
      title: '登记来电或来信',
      fields: const [
        CreateField('businessID', '主体 UUID'),
        CreateField('contactID', '联系方式 UUID'),
        CreateField('purpose', '用途', initial: '业务联系'),
        CreateField('channel', '渠道 phone/sms/email/wechat', initial: 'phone'),
        CreateField('account', '渠道账号'),
        CreateField('externalID', '外部流水'),
        CreateField('body', '正文，电话可空', maxLines: 3),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final session = await context.read<PilotRepository>().inbound({
        'businessID': values['businessID'] ?? '',
        'contactID': values['contactID'] ?? '',
        'purpose': values['purpose'] ?? '',
        'channel': values['channel'] ?? 'phone',
        'account': values['account'] ?? '',
        'externalID': values['externalID'] ?? '',
        'dueAt': DateTime.now().toUtc().toIso8601String(),
        if ((values['body'] ?? '').isNotEmpty) 'body': values['body'],
      });
      if (!mounted) return;
      context.go('/communication/${session.id}');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _dial() async {
    final values = await showCreateDialog(
      context: context,
      title: '预约外呼',
      fields: const [
        CreateField('businessID', '主体 UUID'),
        CreateField('contactID', '联系方式 UUID'),
        CreateField('purpose', '用途', initial: '业务联系'),
        CreateField('account', '渠道账号'),
        CreateField('externalID', '外部流水'),
        CreateField('dueAt', '预约时间 RFC3339'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final session = await context.read<PilotRepository>().dial({
        'businessID': values['businessID'] ?? '',
        'contactID': values['contactID'] ?? '',
        'purpose': values['purpose'] ?? '',
        'channel': 'phone',
        'account': values['account'] ?? '',
        'externalID': values['externalID'] ?? '',
        'dueAt': (DateTime.tryParse(values['dueAt'] ?? '') ?? DateTime.now().toUtc())
            .toIso8601String(),
      });
      if (!mounted) return;
      context.go('/communication/${session.id}');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _identify() async {
    final values = await showCreateDialog(
      context: context,
      title: '识别来电',
      fields: const [
        CreateField('value', '号码'),
        CreateField('purpose', '用途', initial: '业务联系'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final rows = await context.read<PilotRepository>().identifyCaller(
            value: values['value'] ?? '',
            purpose: values['purpose'] ?? '',
          );
      if (!mounted) return;
      showTip(context, rows.isEmpty ? '没有可见候选' : rows.map((item) => item.name).join('、'));
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    return CrmPage(
      breadcrumb: '通信 / 会话',
      title: '通信中心',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '识别来电', onPressed: _identify),
        AppButton(label: '登记来信', onPressed: _inbound),
        AppButton(label: '预约外呼', kind: AppButtonKind.primary, onPressed: _dial),
      ],
      children: [
        SectionCard(
          child: AppTable<Communication>(
            rows: _rows,
            rowKey: (row) => row.id,
            emptyText: '没有可见通信',
            pageSizes: const [],
            onRowTap: (row) => context.go('/communication/${row.id}'),
            columns: [
              AppColumn(title: '渠道', width: 100, cell: (row) => plainText(row.channel)),
              AppColumn(title: '方向', width: 100, cell: (row) => plainText(row.direction)),
              AppColumn(title: '状态', width: 120, cell: (row) => plainText(row.state)),
              AppColumn(title: '主体', width: 200, cell: (row) => plainText(row.businessID)),
            ],
          ),
        ),
      ],
    );
  }
}

class CommunicationDetailView extends StatefulWidget {
  const CommunicationDetailView({super.key, required this.id});
  final String id;
  @override
  State<CommunicationDetailView> createState() => _CommunicationDetailViewState();
}

class _CommunicationDetailViewState extends State<CommunicationDetailView> {
  bool _loading = true;
  String _error = '';
  Communication? _session;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = '';
    });
    try {
      final session = await context.read<PilotRepository>().session(widget.id);
      if (!mounted) return;
      setState(() {
        _session = session;
        _loading = false;
      });
    } on ApiException catch (err) {
      if (!mounted) return;
      setState(() {
        _error = err.message;
        _loading = false;
      });
    }
  }

  Future<void> _review(String action) async {
    final session = _session;
    if (session == null) return;
    final values = await showCreateDialog(
      context: context,
      title: '复核回复',
      fields: const [CreateField('note', '说明', maxLines: 2)],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<PilotRepository>().reviewSession(
            id: widget.id,
            version: session.version,
            action: action,
            note: values['note'] ?? '',
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _reply() async {
    final session = _session;
    if (session == null) return;
    final values = await showCreateDialog(
      context: context,
      title: '建立回复',
      fields: const [
        CreateField('body', '正文', maxLines: 3),
        CreateField('externalID', '外部流水'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final next = await context.read<PilotRepository>().reply({
        'businessID': session.businessID,
        'contactID': session.contactID,
        'purpose': session.purpose,
        'channel': session.channel,
        'account': session.account,
        'externalID': values['externalID'] ?? '',
        'parentID': session.id,
        'body': values['body'] ?? '',
        'dueAt': DateTime.now().toUtc().toIso8601String(),
      });
      if (!mounted) return;
      context.go('/communication/${next.id}');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _stop(String action) async {
    final session = _session;
    if (session == null) return;
    try {
      await context.read<PilotRepository>().stopSession(
            id: widget.id,
            version: session.version,
            action: action,
            note: action,
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _reconcile() async {
    final session = _session;
    if (session == null) return;
    try {
      await context.read<PilotRepository>().reconcile(
            id: widget.id,
            version: session.version,
            action: 'reconcile',
            note: '核对回执',
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _record() async {
    final values = await showCreateDialog(
      context: context,
      title: '登记录音',
      fields: const [
        CreateField('consent', '许可凭据'),
        CreateField('audio', '录音 Base64 或文本'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final raw = values['audio'] ?? '';
      List<int> audio;
      try {
        audio = base64Decode(raw);
      } on FormatException {
        audio = utf8.encode(raw);
      }
      await context.read<PilotRepository>().record(
            id: widget.id,
            consent: values['consent'] ?? '',
            audio: audio,
          );
      if (!mounted) return;
      showTip(context, '录音已登记');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _transcript() async {
    final values = await showCreateDialog(
      context: context,
      title: '提交转写',
      fields: const [
        CreateField('version', '录音版本', initial: '1'),
        CreateField('state', '状态 transcribed/failed/manual', initial: 'manual'),
        CreateField('text', '转写文本', maxLines: 4),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<PilotRepository>().transcript(
            id: widget.id,
            version: int.tryParse(values['version'] ?? '') ?? 1,
            state: values['state'] ?? 'manual',
            text: values['text'] ?? '',
          );
      if (!mounted) return;
      showTip(context, '转写已提交');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _playback() async {
    try {
      final view = await context.read<PilotRepository>().playback(widget.id);
      if (!mounted) return;
      showTip(context, view.transcript.isEmpty ? '已取得回放授权' : view.transcript);
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _export() async {
    try {
      final view = await context.read<PilotRepository>().exportRecording(widget.id);
      if (!mounted) return;
      showTip(context, view.transcript.isEmpty ? '导出完成' : view.transcript);
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _erase() async {
    final values = await showCreateDialog(
      context: context,
      title: '清除录音',
      fields: const [
        CreateField('version', '录音版本', initial: '1'),
        CreateField('note', '说明', maxLines: 2),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<PilotRepository>().eraseRecording(
            id: widget.id,
            version: int.tryParse(values['version'] ?? '') ?? 1,
            action: 'erase',
            note: values['note'] ?? '',
          );
      if (!mounted) return;
      showTip(context, '录音已清除');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _summary() async {
    final values = await showCreateDialog(
      context: context,
      title: '提交纪要',
      fields: const [
        CreateField('content', '纪要', maxLines: 3),
        CreateField('promise', '承诺，可空'),
        CreateField('summaryID', '已有摘要 UUID，可空则新建'),
        CreateField('action', '复核 approve/reject，可空'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final repo = context.read<PilotRepository>();
      final summaryID = values['summaryID'] ?? '';
      if (summaryID.isEmpty) {
        final created = await repo.draftSummary(
          id: widget.id,
          content: values['content'] ?? '',
          promise: values['promise'] ?? '',
        );
        if (!mounted) return;
        showTip(context, '摘要 ${created.id}');
      } else if ((values['action'] ?? '').isEmpty) {
        final view = await repo.summary(summaryID);
        if (!mounted) return;
        showTip(context, view.content);
      } else {
        final view = await repo.summary(summaryID);
        await repo.decideSummary(
          id: summaryID,
          version: view.version,
          action: values['action'] ?? '',
          note: values['content'] ?? '',
        );
        if (!mounted) return;
        showTip(context, '摘要已复核');
      }
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _dispatch(String action) async {
    final session = _session;
    if (session == null) return;
    try {
      await context.read<PilotRepository>().dispatch(
            id: widget.id,
            version: session.version,
            action: action,
            note: action,
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final session = _session;
    return CrmPage(
      breadcrumb: '通信 / 会话 / 详情',
      title: '通信详情',
      onBack: () => context.go('/communication'),
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '回复', onPressed: _reply),
        AppButton(label: '批准', onPressed: () => _review('approve')),
        AppButton(label: '驳回', kind: AppButtonKind.danger, onPressed: () => _review('reject')),
        AppButton(label: '发送', kind: AppButtonKind.primary, onPressed: () => _dispatch('send')),
        AppButton(label: '重试', onPressed: () => _dispatch('retry')),
        AppButton(label: '对账', onPressed: _reconcile),
        AppButton(label: '取消', onPressed: () => _stop('cancel')),
        AppButton(label: '接管', onPressed: () => _stop('takeover')),
        AppButton(label: '录音', onPressed: _record),
        AppButton(label: '转写', onPressed: _transcript),
        AppButton(label: '回放', onPressed: _playback),
        AppButton(label: '导出', onPressed: _export),
        AppButton(label: '清除录音', kind: AppButtonKind.danger, onPressed: _erase),
        AppButton(label: '纪要', onPressed: _summary),
      ],
      children: [
        if (session != null)
          SectionCard(
            title: '会话',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _kv('状态', session.state),
                _kv('渠道', session.channel),
                _kv('方向', session.direction),
                _kv('回执', dash(session.receipt)),
                _kv('版本', '${session.version}'),
                _kv('正文', dash(session.body)),
              ],
            ),
          ),
      ],
    );
  }
}

Widget _kv(String label, String value) {
  return Padding(
    padding: const EdgeInsets.only(bottom: 10),
    child: Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        SizedBox(
          width: 88,
          child: Text(label, style: const TextStyle(color: AppColors.secondary)),
        ),
        Expanded(child: Text(value)),
      ],
    ),
  );
}
