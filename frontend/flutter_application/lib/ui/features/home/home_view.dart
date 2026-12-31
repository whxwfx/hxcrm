import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import '../../../data/models/api.dart';
import '../../../data/models/crm.dart';
import '../../../data/repositories/crm_repository.dart';
import '../../core/theme.dart';
import '../../core/widgets/app_widgets.dart';

class HomeView extends StatefulWidget {
  const HomeView({super.key});

  @override
  State<HomeView> createState() => _HomeViewState();
}

class _HomeViewState extends State<HomeView> {
  final _keyword = TextEditingController();
  bool _loading = true;
  String _error = '';
  int _businesses = 0;
  int _people = 0;
  int _relations = 0;
  int _pending = 0;
  int _overdue = 0;
  int _today = 0;
  int _open = 0;
  int _unread = 0;
  String? _query;
  bool _searching = false;
  String _searchError = '';
  List<SearchHit> _hits = const [];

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

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = '';
    });
    final repo = context.read<CrmRepository>();
    var businesses = 0;
    var people = 0;
    var relations = 0;
    var pending = 0;
    var overdue = 0;
    var today = 0;
    var open = 0;
    var unread = 0;
    final errors = <String>[];

    Future<void> collect(Future<void> Function() run) async {
      try {
        await run();
      } on ApiException catch (err) {
        errors.add(err.message);
      }
    }

    await Future.wait([
      collect(() async {
        businesses = (await repo.businesses(pageSize: 1)).total;
      }),
      collect(() async {
        people = (await repo.people(pageSize: 1)).total;
      }),
      collect(() async {
        relations = (await repo.relations(pageSize: 1)).total;
      }),
      collect(() async {
        pending = (await repo.responsibilities(status: 'pending')).total;
      }),
      collect(() async {
        final board = await repo.workbench(pageSize: 1);
        overdue = board.overdue;
        today = board.today;
        open = board.open;
        unread = board.unread;
      }),
    ]);
    if (!mounted) return;
    setState(() {
      _businesses = businesses;
      _people = people;
      _relations = relations;
      _pending = pending;
      _overdue = overdue;
      _today = today;
      _open = open;
      _unread = unread;
      _error = errors.isEmpty ? '' : errors.first;
      _loading = false;
    });
  }

  Future<void> _search() async {
    final text = _keyword.text.trim();
    if (text.isEmpty) {
      setState(() {
        _query = null;
        _hits = const [];
        _searchError = '';
      });
      return;
    }
    setState(() {
      _query = text;
      _searching = true;
      _searchError = '';
    });
    try {
      final hits = await context.read<CrmRepository>().searchAll(text);
      if (!mounted) return;
      setState(() {
        _hits = hits;
        _searching = false;
      });
    } on ApiException catch (err) {
      if (!mounted) return;
      setState(() {
        _searchError = err.message;
        _searching = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return CrmPage(
      breadcrumb: '业务数据 / 工作台',
      title: '工作台',
      error: _error,
      onRetry: _load,
      loading: _loading,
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
                    decoration: appFieldDecoration(hint: '主体、人员、品牌或场所'),
                    onSubmitted: (_) => _search(),
                  ),
                ),
              ),
            ],
            actions: [
              AppButton(label: '查询', kind: AppButtonKind.primary, onPressed: _search),
            ],
          ),
        ),
        StretchRow(
          children: [
            SectionCard(
              title: '销售提醒',
              extra: AppButton(
                label: '打开收件箱',
                kind: AppButtonKind.link,
                onPressed: () => context.go('/inbox'),
              ),
              child: Column(
                children: [
                  StatValue(title: '逾期行动', value: _overdue),
                  const SizedBox(height: 16),
                  StatValue(title: '今日到期', value: _today),
                ],
              ),
            ),
            SectionCard(
              title: '待办',
              extra: AppButton(
                label: '打开行动',
                kind: AppButtonKind.link,
                onPressed: () => context.go('/actions'),
              ),
              child: Column(
                children: [
                  StatValue(title: '未完成行动', value: _open),
                  const SizedBox(height: 16),
                  StatValue(title: '未读提醒', value: _unread),
                ],
              ),
            ),
          ],
        ),
        StretchRow(
          children: [
            SectionCard(
              title: '档案规模',
              extra: AppButton(
                label: '查看主体',
                kind: AppButtonKind.link,
                onPressed: () => context.go('/businesses'),
              ),
              child: Column(
                children: [
                  StatValue(title: '商业主体', value: _businesses),
                  const SizedBox(height: 16),
                  StatValue(title: '人员', value: _people),
                ],
              ),
            ),
            SectionCard(
              title: '待处理',
              extra: AppButton(
                label: '打开主责',
                kind: AppButtonKind.link,
                onPressed: () => context.go('/responsibilities'),
              ),
              child: Column(
                children: [
                  StatValue(title: '关系记录', value: _relations),
                  const SizedBox(height: 16),
                  StatValue(title: '待接收主责', value: _pending),
                ],
              ),
            ),
          ],
        ),
        if (_query != null)
          SectionCard(
            title: '检索结果',
            child: Column(
              children: [
                if (_searching)
                  const LinearProgressIndicator(
                    minHeight: 2,
                    color: AppColors.primary,
                    backgroundColor: Colors.transparent,
                  ),
                if (_searchError.isNotEmpty) ...[
                  ErrorBanner(_searchError, onRetry: _search),
                  const SizedBox(height: 12),
                ],
                AppTable<SearchHit>(
                  rows: _hits,
                  rowKey: (row) => '${row.kind}-${row.id}',
                  emptyText: '当前范围内没有匹配的主体、人员、品牌或场所',
                  pageSizes: const [],
                  onRowTap: (row) => context.go(row.route),
                  columns: [
                    AppColumn(
                      title: '类型',
                      width: 100,
                      cell: (row) => plainText(row.kind),
                    ),
                    AppColumn(
                      title: '名称',
                      width: 220,
                      cell: (row) => plainText(row.title),
                    ),
                    AppColumn(
                      title: '摘要',
                      width: 240,
                      cell: (row) => plainText(dash(row.subtitle)),
                    ),
                    AppColumn(
                      title: '操作',
                      width: 80,
                      cell: (row) => AppButton(
                        label: '打开',
                        kind: AppButtonKind.link,
                        onPressed: () => context.go(row.route),
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
        SectionCard(
          title: '快捷入口',
          child: StretchRow(
            minWidth: 720,
            children: [
              _entry(
                context,
                title: '查找商业主体',
                subtitle: '按名称、曾用名或登记码检索药店与企业',
                path: '/businesses',
              ),
              _entry(
                context,
                title: '查找人员',
                subtitle: '查看任职、决策角色，并按用途读取联系方式',
                path: '/people',
              ),
              _entry(
                context,
                title: '核对品牌关系',
                subtitle: '查看持有、加盟、持股与待核实证据',
                path: '/relations',
              ),
              _entry(
                context,
                title: '处理主责交接',
                subtitle: '盘点待接收与待分配记录并确认回执',
                path: '/responsibilities',
              ),
            ],
          ),
        ),
      ],
    );
  }

  Widget _entry(
    BuildContext context, {
    required String title,
    required String subtitle,
    required String path,
  }) {
    return Material(
      color: AppColors.fill,
      borderRadius: BorderRadius.circular(AppRadii.control),
      child: InkWell(
        onTap: () => context.go(path),
        borderRadius: BorderRadius.circular(AppRadii.control),
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(title, style: const TextStyle(fontWeight: FontWeight.w600)),
              const SizedBox(height: 6),
              Text(
                subtitle,
                style: const TextStyle(color: AppColors.secondary, height: 1.4),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
