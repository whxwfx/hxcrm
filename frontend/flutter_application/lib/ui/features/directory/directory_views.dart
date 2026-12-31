import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import '../../../data/models/api.dart';
import '../../../data/models/crm.dart';
import '../../../data/repositories/crm_repository.dart';
import '../../core/theme.dart';
import '../../core/widgets/app_widgets.dart';
import '../../core/widgets/create_dialogs.dart';

class BusinessListView extends StatefulWidget {
  const BusinessListView({super.key});
  @override
  State<BusinessListView> createState() => _BusinessListViewState();
}

class _BusinessListViewState extends State<BusinessListView> {
  final _keyword = TextEditingController();
  bool _loading = true;
  String _error = '';
  ListPage<Business>? _data;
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
      final data = await context.read<CrmRepository>().businesses(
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
      title: '登记商业主体',
      fields: const [
        CreateField('orgID', '组织 UUID'),
        CreateField('name', '名称'),
        CreateField('code', '登记码'),
        CreateField('address', '地址'),
        CreateField('phone', '单位电话'),
        CreateField('evidence', '依据', maxLines: 3),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final id = await context.read<CrmRepository>().createBusiness(
            orgID: values['orgID'] ?? '',
            name: values['name'] ?? '',
            code: values['code'] ?? '',
            address: values['address'] ?? '',
            phone: values['phone'] ?? '',
            evidence: values['evidence'] ?? '',
          );
      if (!mounted) return;
      context.go('/businesses/$id');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final rows = _data?.items ?? const <Business>[];
    return CrmPage(
      breadcrumb: '业务数据 / 商业主体',
      title: '商业主体',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记主体', kind: AppButtonKind.primary, onPressed: _create),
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
                    decoration: appFieldDecoration(hint: '名称、曾用名或登记码'),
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
              AppTable<Business>(
                rows: rows,
                rowKey: (row) => row.id,
                emptyText: '没有可见主体',
                pageSizes: const [],
                onRowTap: (row) => context.go('/businesses/${row.id}'),
                columns: [
                  AppColumn(
                    title: '名称',
                    width: 200,
                    cell: (row) => plainText(row.name),
                    sortValue: (row) => row.name,
                  ),
                  AppColumn(
                    title: '登记码',
                    width: 140,
                    cell: (row) => plainText(dash(row.code)),
                  ),
                  AppColumn(
                    title: '地址',
                    width: 220,
                    cell: (row) => plainText(dash(row.address)),
                  ),
                  AppColumn(
                    title: '电话',
                    width: 140,
                    cell: (row) => plainText(dash(row.phone)),
                  ),
                  AppColumn(
                    title: '状态',
                    width: 100,
                    cell: (row) => StatusTag(
                      text: row.status == 'active' ? '有效' : dash(row.status),
                      tone: row.status == 'active' ? TagTone.success : TagTone.neutral,
                    ),
                  ),
                  AppColumn(
                    title: '操作',
                    width: 80,
                    cell: (row) => AppButton(
                      label: '详情',
                      kind: AppButtonKind.link,
                      onPressed: () => context.go('/businesses/${row.id}'),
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

class BusinessDetailView extends StatefulWidget {
  const BusinessDetailView({super.key, required this.id});
  final String id;
  @override
  State<BusinessDetailView> createState() => _BusinessDetailViewState();
}

class _BusinessDetailViewState extends State<BusinessDetailView> {
  bool _loading = true;
  String _error = '';
  BusinessView? _view;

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
      final view = await context.read<CrmRepository>().business(widget.id);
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

  Future<void> _edit() async {
    final view = _view;
    if (view == null) return;
    final values = await showCreateDialog(
      context: context,
      title: '编辑主体',
      fields: [
        CreateField('name', '名称', initial: view.business.name),
        CreateField('address', '地址', initial: view.business.address),
        CreateField('phone', '电话', initial: view.business.phone),
        const CreateField('evidence', '依据', maxLines: 3),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().editBusiness(
            id: widget.id,
            version: view.business.version,
            evidence: values['evidence'] ?? '',
            name: values['name'],
            address: values['address'],
            phone: values['phone'],
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _qualify() async {
    final values = await showCreateDialog(
      context: context,
      title: '登记资质',
      fields: const [
        CreateField('kind', '类型'),
        CreateField('number', '编号'),
        CreateField('validFrom', '生效日 YYYY-MM-DD'),
        CreateField('validUntil', '截止日，可空'),
        CreateField('evidence', '依据', maxLines: 3),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().qualifyBusiness(
            id: widget.id,
            kind: values['kind'] ?? '',
            number: values['number'] ?? '',
            evidence: values['evidence'] ?? '',
            validFrom: values['validFrom'] ?? '',
            validUntil: values['validUntil'],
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
      breadcrumb: '业务数据 / 商业主体 / 详情',
      title: view?.business.name ?? '主体详情',
      onBack: () => context.go('/businesses'),
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '编辑', onPressed: _edit),
        AppButton(label: '登记资质', kind: AppButtonKind.primary, onPressed: _qualify),
      ],
      children: [
        if (view != null) ...[
          SectionCard(
            title: '身份',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _kv('名称', view.business.name),
                _kv('登记码', dash(view.business.code)),
                _kv('地址', dash(view.business.address)),
                _kv('电话', dash(view.business.phone)),
                _kv('状态', view.business.status),
                _kv('版本', '${view.business.version}'),
              ],
            ),
          ),
          SectionCard(
            title: '资质',
            child: AppTable<Qualification>(
              rows: view.qualifications,
              rowKey: (row) => row.id,
              emptyText: '暂无资质',
              pageSizes: const [],
              columns: [
                AppColumn(title: '类型', width: 140, cell: (row) => plainText(row.kind)),
                AppColumn(title: '编号', width: 180, cell: (row) => plainText(row.number)),
                AppColumn(
                  title: '有效期',
                  width: 220,
                  cell: (row) => plainText(
                    '${row.validFrom}${row.validUntil == null ? '' : ' 至 ${row.validUntil}'}',
                  ),
                ),
              ],
            ),
          ),
          SectionCard(
            title: '经营期间',
            child: AppTable<Operation>(
              rows: view.operations,
              rowKey: (row) => row.id,
              emptyText: '暂无经营期间',
              pageSizes: const [],
              onRowTap: (row) => context.go('/locations/${row.locationID}'),
              columns: [
                AppColumn(
                  title: '场所',
                  width: 180,
                  cell: (row) => plainText(row.locationID),
                ),
                AppColumn(
                  title: '期间',
                  width: 220,
                  cell: (row) => plainText(
                    '${row.startDate} 起${row.endDate == null ? '' : '，至 ${row.endDate}'}',
                  ),
                ),
              ],
            ),
          ),
          SectionCard(
            title: '任职',
            child: AppTable<Affiliation>(
              rows: view.affiliations,
              rowKey: (row) => row.id,
              emptyText: '暂无任职',
              pageSizes: const [],
              onRowTap: (row) => context.go('/people/${row.personID}'),
              columns: [
                AppColumn(
                  title: '职务',
                  width: 160,
                  cell: (row) => plainText('${row.title} ${row.department}'.trim()),
                ),
                AppColumn(
                  title: '人员',
                  width: 180,
                  cell: (row) => plainText(row.personID),
                ),
              ],
            ),
          ),
          SectionCard(
            title: '变更记录',
            child: AppTable<BusinessRevision>(
              rows: view.revisions,
              rowKey: (row) => '${row.version}',
              emptyText: '暂无变更记录',
              pageSizes: const [],
              columns: [
                AppColumn(
                  title: '版本',
                  width: 80,
                  cell: (row) => plainText('${row.version}'),
                ),
                AppColumn(title: '名称', width: 180, cell: (row) => plainText(row.name)),
                AppColumn(
                  title: '依据',
                  width: 240,
                  cell: (row) => plainText(dash(row.evidence)),
                ),
              ],
            ),
          ),
        ],
      ],
    );
  }
}

class LocationListView extends StatefulWidget {
  const LocationListView({super.key});
  @override
  State<LocationListView> createState() => _LocationListViewState();
}

class _LocationListViewState extends State<LocationListView> {
  final _keyword = TextEditingController();
  bool _loading = true;
  String _error = '';
  ListPage<Location>? _data;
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
      final data = await context.read<CrmRepository>().locations(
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
      title: '登记场所',
      fields: const [
        CreateField('orgID', '组织 UUID'),
        CreateField('name', '名称'),
        CreateField('address', '地址'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final id = await context.read<CrmRepository>().createLocation(
            orgID: values['orgID'] ?? '',
            name: values['name'] ?? '',
            address: values['address'] ?? '',
          );
      if (!mounted) return;
      context.go('/locations/$id');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final rows = _data?.items ?? const <Location>[];
    return CrmPage(
      breadcrumb: '业务数据 / 经营场所',
      title: '经营场所',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记场所', kind: AppButtonKind.primary, onPressed: _create),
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
                    decoration: appFieldDecoration(hint: '场所名称或地址'),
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
              AppTable<Location>(
                rows: rows,
                rowKey: (row) => row.id,
                emptyText: '没有可见场所',
                pageSizes: const [],
                onRowTap: (row) => context.go('/locations/${row.id}'),
                columns: [
                  AppColumn(
                    title: '名称',
                    width: 220,
                    cell: (row) => plainText(row.name),
                    sortValue: (row) => row.name,
                  ),
                  AppColumn(
                    title: '地址',
                    width: 280,
                    cell: (row) => plainText(dash(row.address)),
                  ),
                  AppColumn(
                    title: '操作',
                    width: 80,
                    cell: (row) => AppButton(
                      label: '详情',
                      kind: AppButtonKind.link,
                      onPressed: () => context.go('/locations/${row.id}'),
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

class LocationDetailView extends StatefulWidget {
  const LocationDetailView({super.key, required this.id});
  final String id;
  @override
  State<LocationDetailView> createState() => _LocationDetailViewState();
}

class _LocationDetailViewState extends State<LocationDetailView> {
  bool _loading = true;
  String _error = '';
  LocationView? _view;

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
      final view = await context.read<CrmRepository>().location(widget.id);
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

  Future<void> _endPeriod(Operation row) async {
    final values = await showCreateDialog(
      context: context,
      title: '结束经营期间',
      fields: const [CreateField('endDate', '结束日 YYYY-MM-DD')],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().endOperation(row.id, values['endDate'] ?? '');
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _openPeriod() async {
    final values = await showCreateDialog(
      context: context,
      title: '登记经营期间',
      fields: const [
        CreateField('businessID', '主体 UUID'),
        CreateField('startDate', '开始日 YYYY-MM-DD'),
        CreateField('evidence', '依据', maxLines: 3),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().openOperation(
            locationID: widget.id,
            businessID: values['businessID'] ?? '',
            startDate: values['startDate'] ?? '',
            evidence: values['evidence'] ?? '',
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
      breadcrumb: '业务数据 / 经营场所 / 详情',
      title: view?.location.name ?? '场所详情',
      onBack: () => context.go('/locations'),
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记经营期间', kind: AppButtonKind.primary, onPressed: _openPeriod),
      ],
      children: [
        if (view != null) ...[
          SectionCard(
            title: '场所',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _kv('名称', view.location.name),
                _kv('地址', dash(view.location.address)),
              ],
            ),
          ),
          SectionCard(
            title: '经营期间',
            child: AppTable<Operation>(
              rows: view.operations,
              rowKey: (row) => row.id,
              emptyText: '暂无经营期间',
              pageSizes: const [],
              onRowTap: (row) => context.go('/businesses/${row.businessID}'),
              columns: [
                AppColumn(
                  title: '主体',
                  width: 200,
                  cell: (row) => plainText(row.businessID),
                ),
                AppColumn(
                  title: '期间',
                  width: 220,
                  cell: (row) => plainText(
                    '${row.startDate} 起${row.endDate == null ? '' : '，至 ${row.endDate}'}',
                  ),
                ),
                AppColumn(
                  title: '操作',
                  width: 80,
                  cell: (row) => row.endDate == null
                      ? AppButton(
                          label: '结束',
                          kind: AppButtonKind.link,
                          onPressed: () => _endPeriod(row),
                        )
                      : plainText('已结束'),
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
