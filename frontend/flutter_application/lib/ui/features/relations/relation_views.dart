import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import '../../../data/models/api.dart';
import '../../../data/models/crm.dart';
import '../../../data/repositories/crm_repository.dart';
import '../../core/labels.dart';
import '../../core/theme.dart';
import '../../core/widgets/app_select.dart';
import '../../core/widgets/app_widgets.dart';
import '../../core/widgets/create_dialogs.dart';

class BrandListView extends StatefulWidget {
  const BrandListView({super.key});
  @override
  State<BrandListView> createState() => _BrandListViewState();
}

class _BrandListViewState extends State<BrandListView> {
  final _keyword = TextEditingController();
  bool _loading = true;
  String _error = '';
  ListPage<Brand>? _data;
  int _page = 1;
  int _pageSize = 20;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _keyword.dispose();
    super.dispose();
  }

  Future<void> _load([int? page]) async {
    setState(() {
      _loading = true;
      _error = '';
      if (page != null) _page = page;
    });
    try {
      final data = await context.read<CrmRepository>().brands(
            search: _keyword.text.trim(),
            page: _page,
            pageSize: _pageSize,
          );
      if (!mounted) return;
      setState(() {
        _data = data;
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
    final values = await showCreateDialog(
      context: context,
      title: '登记品牌',
      fields: const [
        CreateField('orgID', '组织 UUID'),
        CreateField('name', '品牌名称'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final id = await context.read<CrmRepository>().createBrand(
            orgID: values['orgID'] ?? '',
            name: values['name'] ?? '',
          );
      if (!mounted) return;
      context.go('/brands/$id');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final rows = _data?.items ?? const <Brand>[];
    return CrmPage(
      breadcrumb: '业务数据 / 品牌',
      title: '品牌',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记品牌', kind: AppButtonKind.primary, onPressed: _create),
      ],
      children: [
        SectionCard(
          child: AppFilterBar(
            fields: [
              FieldBlock(
                label: '关键词',
                child: SizedBox(
                  height: AppSizes.control,
                  child: TextField(
                    controller: _keyword,
                    decoration: appFieldDecoration(hint: '搜索品牌'),
                    onSubmitted: (_) => _load(1),
                  ),
                ),
              ),
            ],
            actions: [AppButton(label: '查询', onPressed: () => _load(1))],
          ),
        ),
        SectionCard(
          child: Column(
            children: [
              AppTable<Brand>(
                rows: rows,
                rowKey: (row) => row.id,
                emptyText: '没有可见品牌',
                pageSizes: const [],
                onRowTap: (row) => context.go('/brands/${row.id}'),
                columns: [
                  AppColumn(
                    title: '名称',
                    width: 220,
                    cell: (row) => plainText(row.name),
                    sortValue: (row) => row.name,
                  ),
                  AppColumn(
                    title: '组织',
                    width: 220,
                    cell: (row) => plainText(dash(row.orgID)),
                  ),
                  AppColumn(
                    title: '操作',
                    width: 80,
                    cell: (row) => AppButton(
                      label: '详情',
                      kind: AppButtonKind.link,
                      onPressed: () => context.go('/brands/${row.id}'),
                    ),
                  ),
                ],
              ),
              if (_data != null)
                ServerPager(
                  page: _data!.page,
                  pageSize: _data!.pageSize,
                  total: _data!.total,
                  onPage: _load,
                  onPageSize: (size) {
                    setState(() => _pageSize = size);
                    _load(1);
                  },
                ),
            ],
          ),
        ),
      ],
    );
  }
}

class BrandDetailView extends StatefulWidget {
  const BrandDetailView({super.key, required this.id});
  final String id;
  @override
  State<BrandDetailView> createState() => _BrandDetailViewState();
}

class _BrandDetailViewState extends State<BrandDetailView> {
  bool _loading = true;
  String _error = '';
  Brand? _brand;
  List<Relation> _relations = const [];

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
      final brand = await repo.brand(widget.id);
      final relations = await repo.relations(nodeType: 'brand', nodeID: widget.id);
      if (!mounted) return;
      setState(() {
        _brand = brand;
        _relations = relations.items;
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

  @override
  Widget build(BuildContext context) {
    return CrmPage(
      breadcrumb: '业务数据 / 品牌 / 详情',
      title: _brand?.name ?? '品牌详情',
      onBack: () => context.go('/brands'),
      error: _error,
      onRetry: _load,
      loading: _loading,
      children: [
        if (_brand != null) ...[
          SectionCard(
            title: '品牌',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _kv('名称', _brand!.name),
                _kv('组织', dash(_brand!.orgID)),
              ],
            ),
          ),
          SectionCard(
            title: '参与关系',
            child: AppTable<Relation>(
              rows: _relations,
              rowKey: (row) => row.id,
              emptyText: '暂无关系',
              pageSizes: const [],
              onRowTap: (row) => context.go('/relations/${row.id}'),
              columns: [
                AppColumn(
                  title: '类型',
                  width: 120,
                  cell: (row) => plainText(labelOf(relationKindLabels, row.kind)),
                ),
                AppColumn(
                  title: '状态',
                  width: 100,
                  cell: (row) => StatusTag(
                    text: labelOf(relationStateLabels, row.state),
                    tone: relationTone(row.state),
                  ),
                ),
                AppColumn(
                  title: '方向',
                  width: 200,
                  cell: (row) => plainText(
                    '${labelOf(nodeTypeLabels, row.from.type)} → ${labelOf(nodeTypeLabels, row.to.type)}',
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

class RelationListView extends StatefulWidget {
  const RelationListView({super.key});
  @override
  State<RelationListView> createState() => _RelationListViewState();
}

class _RelationListViewState extends State<RelationListView> {
  bool _loading = true;
  String _error = '';
  ListPage<Relation>? _data;
  String _state = '';
  int _page = 1;
  int _pageSize = 20;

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
      final data = await context.read<CrmRepository>().relations(
            page: _page,
            pageSize: _pageSize,
            state: _state,
          );
      if (!mounted) return;
      setState(() {
        _data = data;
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
    final values = await showCreateDialog(
      context: context,
      title: '登记关系',
      fields: const [
        CreateField('fromType', '起点类型 business/person/brand', initial: 'business'),
        CreateField('fromID', '起点 UUID'),
        CreateField('toType', '终点类型', initial: 'brand'),
        CreateField('toID', '终点 UUID'),
        CreateField('kind', '类型 holder/operator/franchise/license/equity/control/association'),
        CreateField('startDate', '开始日 YYYY-MM-DD'),
        CreateField('source', '证据来源'),
        CreateField('basis', '依据', maxLines: 2),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final id = await context.read<CrmRepository>().createRelation(
            fromType: values['fromType'] ?? '',
            fromID: values['fromID'] ?? '',
            toType: values['toType'] ?? '',
            toID: values['toID'] ?? '',
            kind: values['kind'] ?? '',
            startDate: values['startDate'] ?? '',
            source: values['source'] ?? '',
            basis: values['basis'] ?? '',
            confidence: 80,
            inferred: false,
            discoveredAt: DateTime.now().toUtc(),
          );
      if (!mounted) return;
      context.go('/relations/$id');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final rows = _data?.items ?? const <Relation>[];
    return CrmPage(
      breadcrumb: '业务数据 / 关系',
      title: '关系',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记关系', kind: AppButtonKind.primary, onPressed: _create),
      ],
      children: [
        SectionCard(
          child: AppFilterBar(
            fields: [
              FieldBlock(
                label: '状态',
                child: AppSelect(
                  value: _state,
                  hint: '全部状态',
                  options: const [
                    SegmentOption('pending', '待核实'),
                    SegmentOption('verified', '已核实'),
                    SegmentOption('rejected', '已驳回'),
                  ],
                  onChanged: (value) {
                    setState(() => _state = value);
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
              AppTable<Relation>(
                rows: rows,
                rowKey: (row) => row.id,
                emptyText: '没有可见关系',
                pageSizes: const [],
                onRowTap: (row) => context.go('/relations/${row.id}'),
                columns: [
                  AppColumn(
                    title: '类型',
                    width: 120,
                    cell: (row) => plainText(labelOf(relationKindLabels, row.kind)),
                  ),
                  AppColumn(
                    title: '状态',
                    width: 100,
                    cell: (row) => StatusTag(
                      text: labelOf(relationStateLabels, row.state),
                      tone: relationTone(row.state),
                    ),
                  ),
                  AppColumn(
                    title: '起点',
                    width: 180,
                    cell: (row) => plainText(
                      '${labelOf(nodeTypeLabels, row.from.type)} ${shortID(row.from.id)}',
                    ),
                  ),
                  AppColumn(
                    title: '终点',
                    width: 180,
                    cell: (row) => plainText(
                      '${labelOf(nodeTypeLabels, row.to.type)} ${shortID(row.to.id)}',
                    ),
                  ),
                  AppColumn(
                    title: '操作',
                    width: 80,
                    cell: (row) => AppButton(
                      label: '详情',
                      kind: AppButtonKind.link,
                      onPressed: () => context.go('/relations/${row.id}'),
                    ),
                  ),
                ],
              ),
              if (_data != null)
                ServerPager(
                  page: _data!.page,
                  pageSize: _data!.pageSize,
                  total: _data!.total,
                  onPage: _load,
                  onPageSize: (size) {
                    setState(() => _pageSize = size);
                    _load(1);
                  },
                ),
            ],
          ),
        ),
      ],
    );
  }
}

class RelationDetailView extends StatefulWidget {
  const RelationDetailView({super.key, required this.id});
  final String id;
  @override
  State<RelationDetailView> createState() => _RelationDetailViewState();
}

class _RelationDetailViewState extends State<RelationDetailView> {
  bool _loading = true;
  String _error = '';
  RelationView? _view;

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
      final view = await context.read<CrmRepository>().relation(widget.id);
      if (!mounted) return;
      setState(() {
        _view = view;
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

  Future<void> _addEvidence() async {
    final view = _view;
    if (view == null) return;
    final values = await showCreateDialog(
      context: context,
      title: '补充证据',
      fields: const [
        CreateField('source', '来源'),
        CreateField('basis', '依据', maxLines: 2),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().addRelationEvidence(
            id: widget.id,
            version: view.relation.version,
            source: values['source'] ?? '',
            basis: values['basis'] ?? '',
            confidence: 80,
            inferred: false,
            discoveredAt: DateTime.now().toUtc(),
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _review(String decision) async {
    final view = _view;
    if (view == null) return;
    final values = await showCreateDialog(
      context: context,
      title: '核实关系',
      fields: const [CreateField('note', '说明', maxLines: 2)],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().reviewRelation(
            id: widget.id,
            version: view.relation.version,
            decision: decision,
            note: values['note'] ?? '',
            proofVersion: view.relation.proofVersion ?? 0,
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _end() async {
    final view = _view;
    if (view == null) return;
    final values = await showCreateDialog(
      context: context,
      title: '结束关系',
      fields: const [
        CreateField('endDate', '结束日 YYYY-MM-DD'),
        CreateField('note', '说明', maxLines: 2),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().endRelation(
            id: widget.id,
            version: view.relation.version,
            endDate: values['endDate'] ?? '',
            note: values['note'] ?? '',
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final view = _view;
    return CrmPage(
      breadcrumb: '业务数据 / 关系 / 详情',
      title: '关系详情',
      onBack: () => context.go('/relations'),
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '补证据', onPressed: _addEvidence),
        AppButton(label: '核实', kind: AppButtonKind.primary, onPressed: () => _review('verify')),
        AppButton(label: '驳回', kind: AppButtonKind.danger, onPressed: () => _review('reject')),
        AppButton(label: '结束', onPressed: _end),
      ],
      children: [
        if (view != null) ...[
          SectionCard(
            title: '事实',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _kv('类型', labelOf(relationKindLabels, view.relation.kind)),
                Padding(
                  padding: const EdgeInsets.only(bottom: 10),
                  child: Row(
                    children: [
                      const SizedBox(
                        width: 88,
                        child: Text('状态', style: TextStyle(color: AppColors.secondary)),
                      ),
                      StatusTag(
                        text: labelOf(relationStateLabels, view.relation.state),
                        tone: relationTone(view.relation.state),
                      ),
                    ],
                  ),
                ),
                _kv('版本', '${view.relation.version}'),
                _kv(
                  '起点',
                  '${labelOf(nodeTypeLabels, view.relation.from.type)} ${view.relation.from.id}',
                ),
                _kv(
                  '终点',
                  '${labelOf(nodeTypeLabels, view.relation.to.type)} ${view.relation.to.id}',
                ),
                if (view.relation.ratioBPS != null)
                  _kv(
                    '持股',
                    '${(view.relation.ratioBPS! / 100).toStringAsFixed(2)}%',
                  ),
                _kv('起始', dash(view.relation.startDate)),
              ],
            ),
          ),
          SectionCard(
            title: '证据与核实',
            child: AppTable<RelationChange>(
              rows: view.changes,
              rowKey: (row) => '${row.version}',
              emptyText: '暂无核实记录',
              pageSizes: const [],
              columns: [
                AppColumn(
                  title: '版本',
                  width: 80,
                  cell: (row) => plainText('${row.version}'),
                ),
                AppColumn(title: '动作', width: 120, cell: (row) => plainText(row.action)),
                AppColumn(
                  title: '说明',
                  width: 280,
                  cell: (row) => plainText(
                    row.evidence == null
                        ? dash(row.note)
                        : '${row.evidence!.source} · ${row.evidence!.basis}',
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

class PathQueryView extends StatefulWidget {
  const PathQueryView({super.key});
  @override
  State<PathQueryView> createState() => _PathQueryViewState();
}

class _PathQueryViewState extends State<PathQueryView> {
  String _fromType = 'business';
  final _fromID = TextEditingController();
  String _toType = 'business';
  final _toID = TextEditingController();
  bool _loading = false;
  String _error = '';
  PathView? _view;

  @override
  void dispose() {
    _fromID.dispose();
    _toID.dispose();
    super.dispose();
  }

  Future<void> _query() async {
    setState(() {
      _loading = true;
      _error = '';
    });
    try {
      final view = await context.read<CrmRepository>().relationPaths(
            fromType: _fromType,
            fromID: _fromID.text.trim(),
            toType: _toType,
            toID: _toID.text.trim(),
          );
      if (!mounted) return;
      setState(() {
        _view = view;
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

  @override
  Widget build(BuildContext context) {
    return CrmPage(
      breadcrumb: '业务数据 / 关系路径',
      title: '关系路径',
      error: _error,
      onRetry: _query,
      loading: _loading,
      children: [
        SectionCard(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const Text(
                '只返回当前可见且已核实的关系。空路径只说明本次范围内未找到。',
                style: TextStyle(color: AppColors.secondary),
              ),
              const SizedBox(height: 16),
              AppFilterBar(
                fields: [
                  FieldBlock(
                    label: '起点类型',
                    child: AppSelect(
                      value: _fromType,
                      hint: '起点类型',
                      clearable: false,
                      options: const [
                        SegmentOption('business', '主体'),
                        SegmentOption('person', '人员'),
                        SegmentOption('brand', '品牌'),
                      ],
                      onChanged: (value) => setState(() => _fromType = value),
                    ),
                  ),
                  FieldBlock(
                    label: '起点 UUID',
                    child: SizedBox(
                      height: AppSizes.control,
                      child: TextField(
                        controller: _fromID,
                        decoration: appFieldDecoration(hint: '起点 UUID'),
                      ),
                    ),
                  ),
                  FieldBlock(
                    label: '终点类型',
                    child: AppSelect(
                      value: _toType,
                      hint: '终点类型',
                      options: const [
                        SegmentOption('business', '主体'),
                        SegmentOption('person', '人员'),
                        SegmentOption('brand', '品牌'),
                      ],
                      onChanged: (value) => setState(() => _toType = value),
                    ),
                  ),
                  FieldBlock(
                    label: '终点 UUID',
                    child: SizedBox(
                      height: AppSizes.control,
                      child: TextField(
                        controller: _toID,
                        decoration: appFieldDecoration(hint: '可选'),
                      ),
                    ),
                  ),
                ],
                actions: [
                  AppButton(
                    label: '查询路径',
                    kind: AppButtonKind.primary,
                    onPressed: _loading ? null : _query,
                  ),
                ],
              ),
            ],
          ),
        ),
        if (_view != null) ...[
          if (_view!.truncated)
            const SectionCard(
              child: Text('结果已按节点或边上限截断。'),
            ),
          SectionCard(
            title: '节点',
            child: AppTable<GraphNode>(
              rows: _view!.nodes,
              rowKey: (row) => '${row.type}-${row.id}',
              emptyText: '本次没有返回节点',
              pageSizes: const [],
              columns: [
                AppColumn(title: '名称', width: 200, cell: (row) => plainText(row.name)),
                AppColumn(
                  title: '类型',
                  width: 100,
                  cell: (row) => plainText(labelOf(nodeTypeLabels, row.type)),
                ),
                AppColumn(title: '标识', width: 240, cell: (row) => plainText(row.id)),
              ],
            ),
          ),
          SectionCard(
            title: '路径边',
            child: AppTable<String>(
              rows: _view!.path,
              rowKey: (row) => row,
              emptyText: '本次可见范围内未找到路径',
              pageSizes: const [],
              onRowTap: (row) => context.go('/relations/$row'),
              columns: [
                AppColumn(title: '关系', width: 280, cell: (row) => plainText(row)),
                AppColumn(
                  title: '操作',
                  width: 80,
                  cell: (row) => AppButton(
                    label: '证据',
                    kind: AppButtonKind.link,
                    onPressed: () => context.go('/relations/$row'),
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
