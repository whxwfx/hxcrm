import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import '../../../data/models/api.dart';
import '../../../data/models/assistant.dart';
import '../../../data/repositories/assistant_repository.dart';
import '../../core/theme.dart';
import '../../core/widgets/app_select.dart';
import '../../core/widgets/app_widgets.dart';
import '../../core/widgets/create_dialogs.dart';

class AssistantView extends StatefulWidget {
  const AssistantView({super.key});
  @override
  State<AssistantView> createState() => _AssistantViewState();
}

class _AssistantViewState extends State<AssistantView> {
  String _tool = 'profile';
  final _businessID = TextEditingController();
  final _lineID = TextEditingController();
  final _subjectID = TextEditingController();
  final _opportunityID = TextEditingController();
  final _suggestionID = TextEditingController();
  bool _loading = false;
  String _error = '';
  AssistantContextView? _context;
  Advice? _advice;
  AdviceUsageView? _usage;

  @override
  void dispose() {
    _businessID.dispose();
    _lineID.dispose();
    _subjectID.dispose();
    _opportunityID.dispose();
    _suggestionID.dispose();
    super.dispose();
  }

  Future<void> _preview() async {
    setState(() {
      _loading = true;
      _error = '';
    });
    try {
      final view = await context.read<AssistantRepository>().preview(
            tool: _tool,
            businessID: _businessID.text.trim(),
            lineID: _lineID.text.trim(),
            subjectID: _subjectID.text.trim(),
            opportunityID: _opportunityID.text.trim(),
          );
      if (!mounted) return;
      setState(() {
        _context = view;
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

  Future<void> _generate() async {
    setState(() {
      _loading = true;
      _error = '';
    });
    try {
      final advice = await context.read<AssistantRepository>().generate(
            tool: _tool,
            businessID: _businessID.text.trim(),
            lineID: _lineID.text.trim(),
            subjectID: _subjectID.text.trim(),
            opportunityID: _opportunityID.text.trim(),
          );
      if (!mounted) return;
      setState(() {
        _advice = advice;
        _suggestionID.text = advice.id;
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

  Future<void> _open() async {
    setState(() {
      _loading = true;
      _error = '';
    });
    try {
      final advice =
          await context.read<AssistantRepository>().suggestion(_suggestionID.text.trim());
      if (!mounted) return;
      setState(() {
        _advice = advice;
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

  Future<void> _usageLoad() async {
    try {
      final usage =
          await context.read<AssistantRepository>().usage(_lineID.text.trim());
      if (!mounted) return;
      setState(() => _usage = usage);
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _manual() async {
    final advice = _advice;
    if (advice == null) return;
    final values = await showCreateDialog(
      context: context,
      title: '手填建议',
      fields: [
        CreateField('title', '标题', initial: advice.title),
        CreateField('kind', '类型', initial: advice.kind),
        const CreateField('refs', '依据编号，逗号分隔', initial: '1'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final next = await context.read<AssistantRepository>().manual(
            id: advice.id,
            version: advice.version,
            title: values['title'] ?? '',
            kind: values['kind'] ?? '',
            refs: (values['refs'] ?? '')
                .split(',')
                .map((item) => int.tryParse(item.trim()) ?? 0)
                .where((item) => item > 0)
                .toList(),
          );
      if (!mounted) return;
      setState(() => _advice = next);
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _decide(String action) async {
    final advice = _advice;
    if (advice == null) return;
    final values = await showCreateDialog(
      context: context,
      title: '处理建议',
      fields: [
        const CreateField('note', '说明', maxLines: 2),
        if (action == 'confirm') const CreateField('dueAt', '到期 RFC3339'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final next = await context.read<AssistantRepository>().decide(
            id: advice.id,
            version: advice.version,
            action: action,
            note: values['note'] ?? '',
            dueAt: DateTime.tryParse(values['dueAt'] ?? ''),
          );
      if (!mounted) return;
      setState(() => _advice = next);
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    return CrmPage(
      breadcrumb: '助手 / 建议',
      title: '助手',
      error: _error,
      onRetry: _preview,
      loading: _loading,
      children: [
        SectionCard(
          child: Column(
            children: [
              AppFilterBar(
                fields: [
                  FieldBlock(
                    label: '工具',
                    child: AppSelect(
                      value: _tool,
                      hint: '工具',
                      clearable: false,
                      options: const [
                        SegmentOption('profile', '画像'),
                        SegmentOption('policy', '政策'),
                        SegmentOption('relationship', '关系'),
                        SegmentOption('activity', '跟进'),
                        SegmentOption('contract', '合同'),
                        SegmentOption('market', '市场'),
                        SegmentOption('visit', '拜访'),
                      ],
                      onChanged: (value) => setState(() => _tool = value),
                    ),
                  ),
                  FieldBlock(
                    label: '主体 UUID',
                    child: SizedBox(
                      height: AppSizes.control,
                      child: TextField(
                        controller: _businessID,
                        decoration: appFieldDecoration(),
                      ),
                    ),
                  ),
                  FieldBlock(
                    label: '业务 UUID',
                    child: SizedBox(
                      height: AppSizes.control,
                      child: TextField(
                        controller: _lineID,
                        decoration: appFieldDecoration(),
                      ),
                    ),
                  ),
                  FieldBlock(
                    label: '目标 UUID',
                    child: SizedBox(
                      height: AppSizes.control,
                      child: TextField(
                        controller: _subjectID,
                        decoration: appFieldDecoration(),
                      ),
                    ),
                  ),
                ],
                actions: [
                  AppButton(label: '预览依据', onPressed: _preview),
                  AppButton(label: '生成建议', kind: AppButtonKind.primary, onPressed: _generate),
                  AppButton(label: '用量', onPressed: _usageLoad),
                ],
              ),
              const SizedBox(height: 12),
              AppFilterBar(
                fields: [
                  FieldBlock(
                    label: '建议 UUID',
                    child: SizedBox(
                      height: AppSizes.control,
                      child: TextField(
                        controller: _suggestionID,
                        decoration: appFieldDecoration(),
                      ),
                    ),
                  ),
                  FieldBlock(
                    label: '商机 UUID',
                    child: SizedBox(
                      height: AppSizes.control,
                      child: TextField(
                        controller: _opportunityID,
                        decoration: appFieldDecoration(hint: '政策工具需要'),
                      ),
                    ),
                  ),
                ],
                actions: [AppButton(label: '读取建议', onPressed: _open)],
              ),
            ],
          ),
        ),
        if (_usage != null)
          SectionCard(
            title: '用量',
            child: Text(
              '请求 ${_usage!.requests} · 推理 ${_usage!.modelCalls} · 采纳 ${_usage!.confirmed}',
            ),
          ),
        if (_context != null)
          SectionCard(
            title: '依据',
            child: AppTable<AdviceEvidence>(
              rows: _context!.facts,
              rowKey: (row) => '${row.kind}-${row.id}',
              emptyText: '没有可见依据',
              pageSizes: const [],
              columns: [
                AppColumn(title: '类型', width: 120, cell: (row) => plainText(row.kind)),
                AppColumn(title: '出处', width: 160, cell: (row) => plainText(row.source)),
                AppColumn(title: '内容', width: 280, cell: (row) => plainText(row.detail)),
              ],
            ),
          ),
        if (_advice != null)
          SectionCard(
            title: '建议',
            extra: Wrap(
              spacing: 8,
              children: [
                AppButton(label: '手填', onPressed: _manual),
                AppButton(label: '确认', kind: AppButtonKind.primary, onPressed: () => _decide('confirm')),
                AppButton(label: '驳回', onPressed: () => _decide('reject')),
              ],
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(dash(_advice!.title), style: const TextStyle(fontWeight: FontWeight.w600)),
                const SizedBox(height: 8),
                Text('状态 ${_advice!.state} · 版本 ${_advice!.version}'),
                if (_advice!.failure.isNotEmpty) Text('失败原因 ${_advice!.failure}'),
                if (_advice!.taskID != null)
                  AppButton(
                    label: '打开行动',
                    kind: AppButtonKind.link,
                    onPressed: () => context.go('/actions/${_advice!.taskID}'),
                  ),
              ],
            ),
          ),
      ],
    );
  }
}
