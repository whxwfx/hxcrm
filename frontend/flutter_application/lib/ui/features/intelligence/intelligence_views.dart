import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import '../../../data/models/api.dart';
import '../../../data/models/intelligence.dart';
import '../../../data/repositories/intelligence_repository.dart';
import '../../core/theme.dart';
import '../../core/widgets/app_widgets.dart';
import '../../core/widgets/create_dialogs.dart';

class IntelSourceListView extends StatefulWidget {
  const IntelSourceListView({super.key});
  @override
  State<IntelSourceListView> createState() => _IntelSourceListViewState();
}

class _IntelSourceListViewState extends State<IntelSourceListView> {
  bool _loading = true;
  String _error = '';
  ListPage<IntelSource>? _sources;
  ListPage<IntelSubscription>? _subs;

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
      final repo = context.read<IntelligenceRepository>();
      final sources = await repo.sources();
      ListPage<IntelSubscription>? subs;
      try {
        subs = await repo.subscriptions();
      } on ApiException {
        subs = null;
      }
      if (!mounted) return;
      setState(() {
        _sources = sources;
        _subs = subs;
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
      title: '登记情报来源',
      fields: const [
        CreateField('orgID', '组织 UUID'),
        CreateField('name', '名称'),
        CreateField('host', '域名'),
        CreateField('kind', '类型 official/reference', initial: 'official'),
        CreateField('license', '许可依据'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<IntelligenceRepository>().createSource(
            orgID: values['orgID'] ?? '',
            name: values['name'] ?? '',
            host: values['host'] ?? '',
            kind: values['kind'] ?? 'official',
            license: values['license'] ?? '',
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _subscribe() async {
    final values = await showCreateDialog(
      context: context,
      title: '订阅情报',
      fields: const [
        CreateField('orgID', '组织 UUID'),
        CreateField('lineID', '业务 UUID'),
        CreateField('region', '区域'),
        CreateField('industry', '行业'),
        CreateField('keywords', '关键词，逗号分隔'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<IntelligenceRepository>().createSubscription(
            orgID: values['orgID'] ?? '',
            lineID: values['lineID'] ?? '',
            region: values['region'] ?? '',
            industry: values['industry'] ?? '',
            keywords: (values['keywords'] ?? '')
                .split(',')
                .map((item) => item.trim())
                .where((item) => item.isNotEmpty)
                .toList(),
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    return CrmPage(
      breadcrumb: '情报 / 来源与订阅',
      title: '情报来源',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记来源', kind: AppButtonKind.primary, onPressed: _createSource),
        AppButton(label: '新建订阅', onPressed: _subscribe),
      ],
      children: [
        SectionCard(
          title: '来源',
          child: AppTable<IntelSource>(
            rows: _sources?.items ?? const [],
            rowKey: (row) => row.id,
            emptyText: '没有可见来源',
            pageSizes: const [],
            columns: [
              AppColumn(title: '名称', width: 180, cell: (row) => plainText(row.name)),
              AppColumn(title: '域名', width: 180, cell: (row) => plainText(row.host)),
              AppColumn(title: '类型', width: 100, cell: (row) => plainText(row.kind)),
              AppColumn(
                title: '操作',
                width: 80,
                cell: (row) => AppButton(
                  label: '停用',
                  kind: AppButtonKind.link,
                  onPressed: () async {
                    try {
                      await context.read<IntelligenceRepository>().disableSource(row.id);
                      await _load();
                    } catch (err) {
                      if (!context.mounted) return;
                      showApiError(context, err);
                    }
                  },
                ),
              ),
            ],
          ),
        ),
        SectionCard(
          title: '订阅',
          child: AppTable<IntelSubscription>(
            rows: _subs?.items ?? const [],
            rowKey: (row) => row.id,
            emptyText: '没有订阅',
            pageSizes: const [],
            columns: [
              AppColumn(title: '区域', width: 120, cell: (row) => plainText(row.region)),
              AppColumn(title: '行业', width: 120, cell: (row) => plainText(row.industry)),
              AppColumn(
                title: '关键词',
                width: 220,
                cell: (row) => plainText(row.keywords.join('、')),
              ),
              AppColumn(
                title: '操作',
                width: 80,
                cell: (row) => AppButton(
                  label: '退订',
                  kind: AppButtonKind.link,
                  onPressed: () async {
                    try {
                      await context.read<IntelligenceRepository>().cancelSubscription(row.id);
                      await _load();
                    } catch (err) {
                      if (!context.mounted) return;
                      showApiError(context, err);
                    }
                  },
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }
}

class IntelEventListView extends StatefulWidget {
  const IntelEventListView({super.key});
  @override
  State<IntelEventListView> createState() => _IntelEventListViewState();
}

class _IntelEventListViewState extends State<IntelEventListView> {
  final _keyword = TextEditingController();
  bool _loading = true;
  String _error = '';
  ListPage<IntelEvent>? _data;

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
    try {
      final data = await context
          .read<IntelligenceRepository>()
          .events(search: _keyword.text.trim());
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

  Future<void> _record() async {
    final values = await showCreateDialog(
      context: context,
      title: '录入原文',
      fields: const [
        CreateField('sourceID', '来源 UUID'),
        CreateField('lineID', '业务 UUID'),
        CreateField('externalID', '外部编号'),
        CreateField('issuer', '发文机关'),
        CreateField('documentNo', '文号'),
        CreateField('link', 'HTTPS 链接'),
        CreateField('title', '标题'),
        CreateField('body', '正文', maxLines: 4),
        CreateField('region', '区域'),
        CreateField('keywords', '关键词，逗号分隔'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final receipt = await context.read<IntelligenceRepository>().recordArticle({
        'sourceID': values['sourceID'] ?? '',
        'lineID': values['lineID'] ?? '',
        'externalID': values['externalID'] ?? '',
        'issuer': values['issuer'] ?? '',
        'documentNo': values['documentNo'] ?? '',
        'link': values['link'] ?? '',
        'title': values['title'] ?? '',
        'body': values['body'] ?? '',
        'kind': 'formal',
        'original': true,
        'revision': 1,
        'region': values['region'] ?? '',
        'keywords': (values['keywords'] ?? '')
            .split(',')
            .map((item) => item.trim())
            .where((item) => item.isNotEmpty)
            .toList(),
        'publishedAt': DateTime.now().toUtc().toIso8601String(),
        'effectiveAt': DateTime.now().toUtc().toIso8601String(),
      });
      if (!mounted) return;
      context.go('/intelligence/events/${receipt.eventID}');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    return CrmPage(
      breadcrumb: '情报 / 事件',
      title: '情报事件',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '录入原文', kind: AppButtonKind.primary, onPressed: _record),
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
                    decoration: appFieldDecoration(hint: '标题、机关或文号'),
                    onSubmitted: (_) => _load(),
                  ),
                ),
              ),
            ],
            actions: [AppButton(label: '查询', onPressed: _load)],
          ),
        ),
        SectionCard(
          child: AppTable<IntelEvent>(
            rows: _data?.items ?? const [],
            rowKey: (row) => row.id,
            emptyText: '没有可见事件',
            pageSizes: const [],
            onRowTap: (row) => context.go('/intelligence/events/${row.id}'),
            columns: [
              AppColumn(title: '机关', width: 180, cell: (row) => plainText(row.issuer)),
              AppColumn(title: '文号', width: 180, cell: (row) => plainText(row.documentNo)),
            ],
          ),
        ),
      ],
    );
  }
}

class IntelEventDetailView extends StatefulWidget {
  const IntelEventDetailView({super.key, required this.id});
  final String id;
  @override
  State<IntelEventDetailView> createState() => _IntelEventDetailViewState();
}

class _IntelEventDetailViewState extends State<IntelEventDetailView> {
  bool _loading = true;
  String _error = '';
  IntelEventView? _view;
  List<IntelArticle> _articles = const [];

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
      final repo = context.read<IntelligenceRepository>();
      final view = await repo.event(widget.id);
      final articles = await repo.articles(widget.id);
      if (!mounted) return;
      setState(() {
        _view = view;
        _articles = articles.items;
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

  Future<void> _showImpacts(IntelEdition edition, {required bool candidates}) async {
    try {
      final repo = context.read<IntelligenceRepository>();
      final page = candidates
          ? await repo.candidates(edition.id)
          : await repo.impacts(edition.id);
      if (!mounted) return;
      showTip(
        context,
        page.items.isEmpty
            ? (candidates ? '没有候选影响' : '没有已确认影响')
            : page.items.map((item) => item.name).join('、'),
      );
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _decide(IntelEdition edition, String action) async {
    final values = await showCreateDialog(
      context: context,
      title: '复核版本',
      fields: const [CreateField('note', '说明', maxLines: 2)],
    );
    if (values == null || !mounted) return;
    try {
      final repo = context.read<IntelligenceRepository>();
      var targets = const <Map<String, Object>>[];
      if (action == 'publish') {
        final page = await repo.candidates(edition.id);
        targets = [
          for (final item in page.items)
            {
              'opportunityID': item.opportunityID,
              'opportunityVersion': item.opportunityVersion,
              'businessVersion': item.businessVersion,
              'assignmentVersion': item.assignmentVersion,
            },
        ];
      }
      await repo.decideEdition(
            editionID: edition.id,
            version: edition.version,
            action: action,
            note: values['note'] ?? '',
            targets: targets,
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
      breadcrumb: '情报 / 事件 / 详情',
      title: view?.event.documentNo ?? '情报详情',
      onBack: () => context.go('/intelligence/events'),
      error: _error,
      onRetry: _load,
      loading: _loading,
      children: [
        if (view != null) ...[
          SectionCard(
            title: '事件',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _kv('机关', view.event.issuer),
                _kv('文号', view.event.documentNo),
                _kv('现行版', dash(view.currentID)),
              ],
            ),
          ),
          SectionCard(
            title: '版本',
            child: AppTable<IntelEdition>(
              rows: view.editions,
              rowKey: (row) => row.id,
              emptyText: '暂无版本',
              pageSizes: const [],
              columns: [
                AppColumn(title: '标题', width: 200, cell: (row) => plainText(row.title)),
                AppColumn(title: '状态', width: 100, cell: (row) => plainText(row.state)),
                AppColumn(
                  title: '操作',
                  width: 160,
                  cell: (row) => Wrap(
                    children: [
                      AppButton(
                        label: '发布',
                        kind: AppButtonKind.link,
                        onPressed: () => _decide(row, 'publish'),
                      ),
                      AppButton(
                        label: '驳回',
                        kind: AppButtonKind.link,
                        onPressed: () => _decide(row, 'reject'),
                      ),
                      AppButton(
                        label: '撤回',
                        kind: AppButtonKind.link,
                        onPressed: () => _decide(row, 'withdraw'),
                      ),
                      AppButton(
                        label: '候选',
                        kind: AppButtonKind.link,
                        onPressed: () => _showImpacts(row, candidates: true),
                      ),
                      AppButton(
                        label: '影响',
                        kind: AppButtonKind.link,
                        onPressed: () => _showImpacts(row, candidates: false),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
          SectionCard(
            title: '原文',
            child: AppTable<IntelArticle>(
              rows: _articles,
              rowKey: (row) => row.id,
              emptyText: '暂无原文',
              pageSizes: const [],
              columns: [
                AppColumn(title: '标题', width: 220, cell: (row) => plainText(row.title)),
                AppColumn(title: '区域', width: 120, cell: (row) => plainText(row.region)),
              ],
            ),
          ),
        ],
      ],
    );
  }
}

class IntelNoticeListView extends StatefulWidget {
  const IntelNoticeListView({super.key});
  @override
  State<IntelNoticeListView> createState() => _IntelNoticeListViewState();
}

class _IntelNoticeListViewState extends State<IntelNoticeListView> {
  bool _loading = true;
  String _error = '';
  ListPage<IntelNotice>? _data;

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
      final data = await context.read<IntelligenceRepository>().notices();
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

  @override
  Widget build(BuildContext context) {
    return CrmPage(
      breadcrumb: '情报 / 通知',
      title: '情报通知',
      error: _error,
      onRetry: _load,
      loading: _loading,
      children: [
        SectionCard(
          child: AppTable<IntelNotice>(
            rows: _data?.items ?? const [],
            rowKey: (row) => row.id,
            emptyText: '没有情报通知',
            pageSizes: const [],
            onRowTap: (row) async {
              try {
                await context.read<IntelligenceRepository>().readNotice(row.id);
                if (!context.mounted) return;
                context.go('/intelligence/events/${row.eventID}');
              } catch (err) {
                if (!context.mounted) return;
                showApiError(context, err);
              }
            },
            columns: [
              AppColumn(title: '动作', width: 120, cell: (row) => plainText(row.action)),
              AppColumn(title: '事件', width: 220, cell: (row) => plainText(row.eventID)),
              AppColumn(
                title: '已读',
                width: 80,
                cell: (row) => plainText(row.readAt == null ? '否' : '是'),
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
