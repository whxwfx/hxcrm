import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../../../data/models/api.dart';
import '../../../data/models/pilot.dart';
import '../../../data/repositories/pilot_repository.dart';
import '../../core/theme.dart';
import '../../core/widgets/app_widgets.dart';
import '../../core/widgets/create_dialogs.dart';
import '../session/session_controller.dart';

class AutomationView extends StatefulWidget {
  const AutomationView({super.key});
  @override
  State<AutomationView> createState() => _AutomationViewState();
}

class _AutomationViewState extends State<AutomationView> {
  final _ruleID = TextEditingController();
  bool _loading = false;
  String _error = '';
  AutomationRule? _rule;
  RuleFactView? _fact;
  List<RuleRun> _runs = const [];

  @override
  void dispose() {
    _ruleID.dispose();
    super.dispose();
  }

  Future<void> _open() async {
    setState(() {
      _loading = true;
      _error = '';
    });
    try {
      final repo = context.read<PilotRepository>();
      final rule = await repo.rule(_ruleID.text.trim());
      final runs = await repo.ruleRuns(rule.id);
      if (!mounted) return;
      setState(() {
        _rule = rule;
        _runs = runs;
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

  Future<void> _create() async {
    final orgID = context.read<SessionController>().snapshot.orgID;
    final values = await showCreateDialog(
      context: context,
      title: '定义规则',
      fields: [
        CreateField('orgID', '组织 UUID', initial: orgID),
        const CreateField('businessID', '主体 UUID'),
        const CreateField('lineID', '业务 UUID'),
        const CreateField('name', '名称'),
        const CreateField('trigger', '触发 policy/decline', initial: 'decline'),
        const CreateField('sourceID', '来源 UUID'),
        const CreateField('threshold', '下降门槛'),
        const CreateField('action', '动作 task/message', initial: 'task'),
        const CreateField('title', '标题'),
        const CreateField('startsAt', '开始 RFC3339'),
        const CreateField('endsAt', '结束 RFC3339'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final rule = await context.read<PilotRepository>().createRule({
        'orgID': values['orgID'] ?? '',
        'businessID': values['businessID'] ?? '',
        'lineID': values['lineID'] ?? '',
        'name': values['name'] ?? '',
        'trigger': values['trigger'] ?? '',
        'sourceID': values['sourceID'] ?? '',
        'threshold': int.tryParse(values['threshold'] ?? '') ?? 0,
        'action': values['action'] ?? 'task',
        'title': values['title'] ?? '',
        'startsAt': (DateTime.tryParse(values['startsAt'] ?? '') ?? DateTime.now().toUtc())
            .toIso8601String(),
        'endsAt': (DateTime.tryParse(values['endsAt'] ?? '') ??
                DateTime.now().toUtc().add(const Duration(days: 30)))
            .toIso8601String(),
      });
      if (!mounted) return;
      _ruleID.text = rule.id;
      await _open();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _simulate() async {
    final rule = _rule;
    if (rule == null) return;
    try {
      final fact = await context.read<PilotRepository>().simulateRule(
            id: rule.id,
            version: rule.version,
            action: 'simulate',
            note: '模拟',
          );
      if (!mounted) return;
      setState(() => _fact = fact);
      await _open();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _compensate(RuleRun run) async {
    final values = await showCreateDialog(
      context: context,
      title: '补偿执行',
      fields: const [CreateField('note', '说明', maxLines: 2)],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<PilotRepository>().compensateRun(
            id: run.id,
            version: run.version,
            action: 'compensate',
            note: values['note'] ?? '',
          );
      await _open();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _decide(String path) async {
    final rule = _rule;
    if (rule == null) return;
    final values = await showCreateDialog(
      context: context,
      title: '规则处理',
      fields: const [CreateField('note', '说明', maxLines: 2)],
    );
    if (values == null || !mounted) return;
    final repo = context.read<PilotRepository>();
    try {
      switch (path) {
        case 'approve':
        case 'reject':
          await repo.reviewRule(
            id: rule.id,
            version: rule.version,
            action: path,
            note: values['note'] ?? '',
          );
        case 'activate':
          await repo.activateRule(
            id: rule.id,
            version: rule.version,
            action: 'activate',
            note: values['note'] ?? '',
          );
        case 'pause':
        case 'disable':
          await repo.stopRule(
            id: rule.id,
            version: rule.version,
            action: path,
            note: values['note'] ?? '',
          );
        case 'run':
          await repo.runRule(rule.id);
      }
      await _open();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    return CrmPage(
      breadcrumb: '规则 / 自动化',
      title: '规则自动化',
      error: _error,
      onRetry: _open,
      loading: _loading,
      actions: [
        AppButton(label: '定义规则', kind: AppButtonKind.primary, onPressed: _create),
      ],
      children: [
        SectionCard(
          child: AppFilterBar(
            fields: [
              FieldBlock(
                label: '规则 UUID',
                child: SizedBox(
                  height: AppSizes.control,
                  child: TextField(
                    controller: _ruleID,
                    decoration: appFieldDecoration(hint: '后端暂无规则列表，按 ID 打开'),
                  ),
                ),
              ),
            ],
            actions: [AppButton(label: '打开', onPressed: _open)],
          ),
        ),
        if (_rule != null)
          SectionCard(
            title: _rule!.name,
            extra: Wrap(
              spacing: 8,
              children: [
                AppButton(label: '模拟', onPressed: _simulate),
                AppButton(label: '审批', onPressed: () => _decide('approve')),
                AppButton(label: '驳回', onPressed: () => _decide('reject')),
                AppButton(label: '启用', kind: AppButtonKind.primary, onPressed: () => _decide('activate')),
                AppButton(label: '执行', onPressed: () => _decide('run')),
                AppButton(label: '暂停', onPressed: () => _decide('pause')),
                AppButton(label: '停用', kind: AppButtonKind.danger, onPressed: () => _decide('disable')),
              ],
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('状态 ${_rule!.state} · 版本 ${_rule!.version}'),
                Text('触发 ${_rule!.trigger} · 动作 ${_rule!.action}'),
                if (_fact != null)
                  Text('模拟 ${_fact!.matched ? '命中' : '未命中'} · ${_fact!.reason}'),
              ],
            ),
          ),
        if (_runs.isNotEmpty)
          SectionCard(
            title: '执行记录',
            child: AppTable<RuleRun>(
              rows: _runs,
              rowKey: (row) => row.id,
              emptyText: '暂无执行',
              pageSizes: const [],
              columns: [
                AppColumn(title: '状态', width: 120, cell: (row) => plainText(row.state)),
                AppColumn(title: '动作', width: 120, cell: (row) => plainText(row.action)),
                AppColumn(title: '事件', width: 220, cell: (row) => plainText(row.eventID)),
                AppColumn(
                  title: '操作',
                  width: 80,
                  cell: (row) => AppButton(
                    label: '补偿',
                    kind: AppButtonKind.link,
                    onPressed: () => _compensate(row),
                  ),
                ),
              ],
            ),
          ),
      ],
    );
  }
}
