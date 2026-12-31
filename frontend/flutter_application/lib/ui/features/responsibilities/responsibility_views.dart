import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../../../data/models/api.dart';
import '../../../data/models/crm.dart';
import '../../../data/repositories/crm_repository.dart';
import '../../core/labels.dart';
import '../../core/panel.dart';
import '../../core/theme.dart';
import '../../core/widgets/app_select.dart';
import '../../core/widgets/app_widgets.dart';
import '../../core/widgets/create_dialogs.dart';
import '../session/session_controller.dart';

class ResponsibilityListView extends StatefulWidget {
  const ResponsibilityListView({super.key});
  @override
  State<ResponsibilityListView> createState() => _ResponsibilityListViewState();
}

class _ResponsibilityListViewState extends State<ResponsibilityListView> {
  bool _loading = true;
  String _error = '';
  ListPage<Responsibility>? _data;
  String _status = '';
  int _page = 1;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load([int? page]) async {
    setState(() {
      _loading = true;
      _error = '';
      if (page != null) _page = page;
    });
    try {
      final data = await context.read<CrmRepository>().responsibilities(
            status: _status,
            page: page ?? _page,
          );
      if (!mounted) return;
      setState(() {
        _data = data;
        _page = data.page;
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

  Future<void> _register() async {
    final values = await showCreateDialog(
      context: context,
      title: '登记主责',
      fields: const [
        CreateField('resourceType', '资源类型 customer/opportunity/contract/task/cooperation'),
        CreateField('resourceID', '资源 UUID'),
        CreateField('orgID', '组织 UUID'),
        CreateField('ownerID', '负责人 UUID'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().registerResponsibility(
            resourceType: values['resourceType'] ?? '',
            resourceID: values['resourceID'] ?? '',
            orgID: values['orgID'] ?? '',
            ownerID: values['ownerID'] ?? '',
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _release() async {
    final values = await showCreateDialog(
      context: context,
      title: '释放停用人员主责',
      fields: const [CreateField('ownerID', '人员 UUID')],
    );
    if (values == null || !mounted) return;
    try {
      final count = await context.read<CrmRepository>().releaseInactive(values['ownerID'] ?? '');
      if (!mounted) return;
      showTip(context, '已释放 $count 条主责');
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _open(Responsibility item) async {
    List<ResponsibilityChange> history = const [];
    String historyError = '';
    try {
      history = (await context.read<CrmRepository>().responsibilityHistory(item.id)).items;
    } on ApiException catch (err) {
      historyError = err.message;
    }
    if (!mounted) return;
    await showSidePanel(
      context,
      title: '${labelOf(resourceTypeLabels, item.resourceType)} · ${labelOf(responsibilityStatusLabels, item.status)}',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          _kv('资源', item.resourceID),
          _kv('版本', '${item.version}'),
          _kv('负责人', item.ownerID ?? '空'),
          if (historyError.isNotEmpty) ErrorBanner(historyError),
          const SizedBox(height: 12),
          AppTable<ResponsibilityChange>(
            rows: history,
            rowKey: (row) => '${row.version}',
            emptyText: '暂无交接记录',
            pageSizes: const [],
            columns: [
              AppColumn(
                title: '版本',
                width: 80,
                cell: (row) => plainText('${row.version}'),
              ),
              AppColumn(title: '动作', width: 120, cell: (row) => plainText(row.action)),
              AppColumn(
                title: '操作人',
                width: 180,
                cell: (row) => plainText(row.actorID),
              ),
            ],
          ),
          if (item.status == 'pending') ...[
            const SizedBox(height: 16),
            AppButton(
              label: '确认接收',
              kind: AppButtonKind.primary,
              onPressed: () async {
                final repo = context.read<CrmRepository>();
                try {
                  await repo.acceptResponsibility(
                    item.id,
                    item.version,
                  );
                  if (!mounted) return;
                  Navigator.pop(context);
                  await _load();
                } catch (err) {
                  if (!mounted) return;
                  showApiError(context, err);
                }
              },
            ),
          ],
          const SizedBox(height: 12),
          AppButton(
            label: '发起交接',
            onPressed: () async {
              final values = await showCreateDialog(
                context: context,
                title: '交接主责',
                fields: [
                  CreateField('orgID', '组织 UUID', initial: item.orgID),
                  const CreateField('ownerID', '接收人 UUID'),
                ],
              );
              if (values == null || !mounted) return;
              try {
                await context.read<CrmRepository>().transferResponsibility(
                      id: item.id,
                      version: item.version,
                      orgID: values['orgID'] ?? '',
                      ownerID: values['ownerID'] ?? '',
                    );
                if (!mounted) return;
                Navigator.pop(context);
                await _load();
              } catch (err) {
                if (!mounted) return;
                showApiError(context, err);
              }
            },
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final userID = context.watch<SessionController>().snapshot.userID;
    final rows = _data?.items ?? const <Responsibility>[];
    return CrmPage(
      breadcrumb: '业务数据 / 主责交接',
      title: '主责交接',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记主责', kind: AppButtonKind.primary, onPressed: _register),
        AppButton(label: '释放停用人员', kind: AppButtonKind.danger, onPressed: _release),
      ],
      children: [
        SectionCard(
          child: AppFilterBar(
            fields: [
              FieldBlock(
                label: '状态',
                child: AppSelect(
                  value: _status,
                  hint: '全部状态',
                  options: const [
                    SegmentOption('pending', '待接收'),
                    SegmentOption('assigned', '已分配'),
                    SegmentOption('unassigned', '待分配'),
                  ],
                  onChanged: (value) {
                    setState(() => _status = value);
                    _load(1);
                  },
                ),
              ),
            ],
            actions: [AppButton(label: '查询', onPressed: () => _load(1))],
          ),
        ),
        SectionCard(
          child: Column(
            children: [
              AppTable<Responsibility>(
                rows: rows,
                rowKey: (row) => row.id,
                emptyText: '没有可见主责记录',
                pageSizes: const [],
                onRowTap: _open,
                columns: [
                  AppColumn(
                    title: '资源',
                    width: 120,
                    cell: (row) =>
                        plainText(labelOf(resourceTypeLabels, row.resourceType)),
                  ),
                  AppColumn(
                    title: '状态',
                    width: 100,
                    cell: (row) => StatusTag(
                      text: labelOf(responsibilityStatusLabels, row.status),
                      tone: responsibilityTone(row.status),
                    ),
                  ),
                  AppColumn(
                    title: '负责人',
                    width: 180,
                    cell: (row) => plainText(row.ownerID ?? '空'),
                  ),
                  AppColumn(
                    title: '当前用户',
                    width: 160,
                    cell: (row) => plainText(dash(userID)),
                  ),
                  AppColumn(
                    title: '操作',
                    width: 80,
                    cell: (row) => AppButton(
                      label: '查看',
                      kind: AppButtonKind.link,
                      onPressed: () => _open(row),
                    ),
                  ),
                ],
              ),
              if (_data != null)
                ServerPager(
                  page: _data!.page,
                  pageSize: _data!.pageSize == 0 ? 20 : _data!.pageSize,
                  total: _data!.total,
                  onPage: _load,
                ),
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
