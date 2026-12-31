import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import '../../../data/models/api.dart';
import '../../../data/models/crm.dart';
import '../../../data/repositories/crm_repository.dart';
import '../../core/labels.dart';
import '../../core/theme.dart';
import '../../core/widgets/app_widgets.dart';
import '../../core/widgets/create_dialogs.dart';

class ImportListView extends StatefulWidget {
  const ImportListView({super.key});
  @override
  State<ImportListView> createState() => _ImportListViewState();
}

class _ImportListViewState extends State<ImportListView> {
  bool _loading = true;
  String _error = '';
  ListPage<ImportBatch>? _batches;
  List<ImportSource> _sources = const [];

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
      final repo = context.read<CrmRepository>();
      final batches = await repo.imports();
      List<ImportSource> sources = const [];
      try {
        sources = (await repo.importSources()).items;
      } on ApiException {
        sources = const [];
      }
      if (!mounted) return;
      setState(() {
        _batches = batches;
        _sources = sources;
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

  Future<void> _createSource() async {
    final values = await showCreateDialog(
      context: context,
      title: '登记导入来源',
      fields: const [
        CreateField('orgID', '组织 UUID'),
        CreateField('name', '名称'),
        CreateField('permission', '授权依据'),
        CreateField('purpose', '用途'),
        CreateField('expiresAt', '到期 RFC3339'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().createImportSource(
            orgID: values['orgID'] ?? '',
            name: values['name'] ?? '',
            permission: values['permission'] ?? '',
            purpose: values['purpose'] ?? '',
            mapping: const {
              'name': '名称',
              'code': '代码',
              'address': '地址',
              'phone': '电话',
            },
            expiresAt: DateTime.tryParse(values['expiresAt'] ?? '') ??
                DateTime.now().toUtc().add(const Duration(days: 365)),
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _previewJSON() async {
    final values = await showCreateDialog(
      context: context,
      title: '预览 JSON 行',
      fields: const [
        CreateField('sourceID', '来源 UUID'),
        CreateField('name', '名称'),
        CreateField('code', '代码'),
        CreateField('address', '地址'),
        CreateField('phone', '电话'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final id = await context.read<CrmRepository>().previewImport(
            sourceID: values['sourceID'] ?? '',
            collectedAt: DateTime.now().toUtc(),
            rows: [
              {
                '名称': values['name'] ?? '',
                '代码': values['code'] ?? '',
                '地址': values['address'] ?? '',
                '电话': values['phone'] ?? '',
              },
            ],
          );
      if (!mounted) return;
      context.go('/imports/$id');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _preview() async {
    final values = await showCreateDialog(
      context: context,
      title: '预览 CSV',
      fields: const [
        CreateField('sourceID', '来源 UUID'),
        CreateField('csv', 'CSV 内容，首行为列名', maxLines: 8),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final id = await context.read<CrmRepository>().previewImportCSV(
            sourceID: values['sourceID'] ?? '',
            collectedAt: DateTime.now().toUtc(),
            csv: values['csv'] ?? '',
          );
      if (!mounted) return;
      context.go('/imports/$id');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    return CrmPage(
      breadcrumb: '业务数据 / 导入批次',
      title: '导入批次',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记来源', onPressed: _createSource),
        AppButton(label: '预览 JSON', onPressed: _previewJSON),
        AppButton(label: '预览 CSV', kind: AppButtonKind.primary, onPressed: _preview),
      ],
      children: [
        SectionCard(
          title: '来源',
          child: AppTable<ImportSource>(
            rows: _sources,
            rowKey: (row) => row.id,
            emptyText: '没有可见来源',
            pageSizes: const [],
            columns: [
              AppColumn(title: '名称', width: 200, cell: (row) => plainText(row.name)),
              AppColumn(
                title: '用途',
                width: 240,
                cell: (row) => plainText(dash(row.purpose)),
              ),
            ],
          ),
        ),
        SectionCard(
          title: '批次',
          child: AppTable<ImportBatch>(
            rows: _batches?.items ?? const [],
            rowKey: (row) => row.id,
            emptyText: '没有可见批次',
            pageSizes: const [],
            onRowTap: (row) => context.go('/imports/${row.id}'),
            columns: [
              AppColumn(
                title: '状态',
                width: 120,
                cell: (row) => StatusTag(
                  text: labelOf(importStateLabels, row.state),
                  tone: importTone(row.state),
                ),
              ),
              AppColumn(
                title: '进度',
                width: 120,
                cell: (row) => plainText('${row.processed}/${row.total}'),
              ),
              AppColumn(
                title: '说明',
                width: 240,
                cell: (row) => plainText(row.message.isEmpty ? row.id : row.message),
              ),
              AppColumn(
                title: '操作',
                width: 80,
                cell: (row) => AppButton(
                  label: '详情',
                  kind: AppButtonKind.link,
                  onPressed: () => context.go('/imports/${row.id}'),
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }
}

class ImportDetailView extends StatefulWidget {
  const ImportDetailView({super.key, required this.id});
  final String id;
  @override
  State<ImportDetailView> createState() => _ImportDetailViewState();
}

class _ImportDetailViewState extends State<ImportDetailView> {
  bool _loading = true;
  String _error = '';
  ImportView? _view;
  List<ImportRow> _rows = const [];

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
      final repo = context.read<CrmRepository>();
      final view = await repo.importBatch(widget.id);
      final rows = await repo.importRows(widget.id);
      if (!mounted) return;
      setState(() {
        _view = view;
        _rows = rows.items;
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

  Future<void> _reviewRow(ImportRow row) async {
    final values = await showCreateDialog(
      context: context,
      title: '复核第 ${row.rowNo} 行',
      fields: const [
        CreateField('decision', '决定 skip/link/apply/create', initial: 'skip'),
        CreateField('evidence', '依据', maxLines: 2),
        CreateField('businessID', '主体 UUID，可空'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().reviewImportRow(
            id: widget.id,
            rowNo: row.rowNo,
            decision: values['decision'] ?? '',
            evidence: values['evidence'] ?? '',
            businessID: values['businessID'],
            version: row.expectedVersion,
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _commit() async {
    try {
      await context.read<CrmRepository>().commitImport(widget.id);
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _cancel() async {
    try {
      await context.read<CrmRepository>().cancelImport(widget.id);
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _rollback() async {
    try {
      final impact = await context.read<CrmRepository>().rollbackImpact(widget.id);
      if (!mounted) return;
      await context.read<CrmRepository>().rollbackImport(widget.id);
      if (!mounted) return;
      showTip(context, '已回退 ${impact.affected} 行，受保护 ${impact.blocked} 行');
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final view = _view;
    return CrmPage(
      breadcrumb: '业务数据 / 导入批次 / 详情',
      title: '批次详情',
      onBack: () => context.go('/imports'),
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '提交', kind: AppButtonKind.primary, onPressed: _commit),
        AppButton(label: '取消', kind: AppButtonKind.danger, onPressed: _cancel),
        AppButton(label: '回退', onPressed: _rollback),
      ],
      children: [
        if (view != null) ...[
          SectionCard(
            title: '进度',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Padding(
                  padding: const EdgeInsets.only(bottom: 10),
                  child: Row(
                    children: [
                      const SizedBox(
                        width: 88,
                        child: Text('状态', style: TextStyle(color: AppColors.secondary)),
                      ),
                      StatusTag(
                        text: labelOf(importStateLabels, view.batch.state),
                        tone: importTone(view.batch.state),
                      ),
                    ],
                  ),
                ),
                _kv('处理', '${view.batch.processed}/${view.batch.total}'),
                if (view.repeat) _kv('重复', '相同内容重复上传'),
                if (view.batch.message.isNotEmpty) _kv('说明', view.batch.message),
                for (final entry in view.counts.entries) _kv(entry.key, '${entry.value}'),
              ],
            ),
          ),
          SectionCard(
            title: '逐行结果',
            child: AppTable<ImportRow>(
              rows: _rows,
              rowKey: (row) => '${row.rowNo}',
              emptyText: '暂无逐行结果',
              pageSizes: const [],
              onRowTap: (row) {
                if (row.businessID != null) {
                  context.go('/businesses/${row.businessID}');
                }
              },
              columns: [
                AppColumn(
                  title: '行号',
                  width: 80,
                  cell: (row) => plainText('${row.rowNo}'),
                ),
                AppColumn(
                  title: '结果',
                  width: 180,
                  cell: (row) => plainText(row.result.isEmpty ? row.plan : row.result),
                ),
                AppColumn(
                  title: '原因',
                  width: 240,
                  cell: (row) => plainText(dash(row.reason)),
                ),
                AppColumn(
                  title: '操作',
                  width: 80,
                  cell: (row) => AppButton(
                    label: '复核',
                    kind: AppButtonKind.link,
                    onPressed: () => _reviewRow(row),
                  ),
                ),
              ],
            ),
          ),
        ],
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
