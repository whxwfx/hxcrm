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

class PeopleListView extends StatefulWidget {
  const PeopleListView({super.key});
  @override
  State<PeopleListView> createState() => _PeopleListViewState();
}

class _PeopleListViewState extends State<PeopleListView> {
  final _keyword = TextEditingController();
  bool _loading = true;
  String _error = '';
  ListPage<Person>? _data;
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
      final data = await context.read<CrmRepository>().people(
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
      title: '登记人员',
      fields: const [
        CreateField('orgID', '组织 UUID'),
        CreateField('name', '姓名'),
        CreateField('source', '来源'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final id = await context.read<CrmRepository>().createPerson(
            orgID: values['orgID'] ?? '',
            name: values['name'] ?? '',
            source: values['source'] ?? '',
          );
      if (!mounted) return;
      context.go('/people/$id');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final rows = _data?.items ?? const <Person>[];
    return CrmPage(
      breadcrumb: '业务数据 / 人员',
      title: '人员',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记人员', kind: AppButtonKind.primary, onPressed: _create),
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
                    decoration: appFieldDecoration(hint: '按姓名搜索人员'),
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
              AppTable<Person>(
                rows: rows,
                rowKey: (row) => row.id,
                emptyText: '没有可见人员',
                pageSizes: const [],
                onRowTap: (row) => context.go('/people/${row.id}'),
                columns: [
                  AppColumn(
                    title: '姓名',
                    width: 180,
                    cell: (row) => plainText(row.name),
                    sortValue: (row) => row.name,
                  ),
                  AppColumn(
                    title: '来源',
                    width: 200,
                    cell: (row) => plainText(dash(row.source)),
                  ),
                  AppColumn(
                    title: '操作',
                    width: 80,
                    cell: (row) => AppButton(
                      label: '详情',
                      kind: AppButtonKind.link,
                      onPressed: () => context.go('/people/${row.id}'),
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

class PersonDetailView extends StatefulWidget {
  const PersonDetailView({super.key, required this.id});
  final String id;
  @override
  State<PersonDetailView> createState() => _PersonDetailViewState();
}

class _PersonDetailViewState extends State<PersonDetailView> {
  bool _loading = true;
  String _error = '';
  PersonView? _view;
  List<Contact> _contacts = const [];
  String _contactError = '';
  final _purpose = TextEditingController(text: '业务联系');

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _purpose.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = '';
    });
    try {
      final view = await context.read<CrmRepository>().person(widget.id);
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

  Future<void> _loadContacts() async {
    setState(() => _contactError = '');
    try {
      final contacts = await context.read<CrmRepository>().contacts(
            widget.id,
            purpose: _purpose.text.trim(),
          );
      if (!mounted) return;
      setState(() => _contacts = contacts);
    } on ApiException catch (err) {
      if (!mounted) return;
      setState(() => _contactError = err.message);
    }
  }

  Future<void> _leave(Affiliation row) async {
    final values = await showCreateDialog(
      context: context,
      title: '结束任职',
      fields: const [CreateField('endDate', '结束日 YYYY-MM-DD')],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().leaveAffiliation(row.id, values['endDate'] ?? '');
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _assignRole(Affiliation row) async {
    final values = await showCreateDialog(
      context: context,
      title: '登记决策角色',
      fields: const [
        CreateField('businessLine', '业务线'),
        CreateField('role', '角色'),
        CreateField('evidence', '依据', maxLines: 2),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().assignRole(
            affiliationID: row.id,
            businessLine: values['businessLine'] ?? '',
            role: values['role'] ?? '',
            evidence: values['evidence'] ?? '',
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _prefer(Contact row) async {
    try {
      await context.read<CrmRepository>().updateContactPreference(
            id: row.id,
            version: row.version,
            preferred: !row.preferred,
            refused: row.refused,
          );
      await _loadContacts();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _join() async {
    final values = await showCreateDialog(
      context: context,
      title: '登记任职',
      fields: const [
        CreateField('businessID', '主体 UUID'),
        CreateField('title', '职务'),
        CreateField('department', '部门'),
        CreateField('startDate', '开始日 YYYY-MM-DD'),
        CreateField('evidence', '依据', maxLines: 2),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().joinAffiliation(
            personID: widget.id,
            businessID: values['businessID'] ?? '',
            startDate: values['startDate'] ?? '',
            title: values['title'] ?? '',
            department: values['department'] ?? '',
            evidence: values['evidence'] ?? '',
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _addContact() async {
    final values = await showCreateDialog(
      context: context,
      title: '登记联系方式',
      fields: [
        const CreateField('channel', '渠道 phone/sms/email/wechat', initial: 'phone'),
        const CreateField('value', '内容'),
        const CreateField('source', '来源'),
        CreateField('purpose', '用途', initial: _purpose.text.trim()),
        const CreateField('expiresAt', '到期 RFC3339'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().createContact(
            personID: widget.id,
            channel: values['channel'] ?? '',
            value: values['value'] ?? '',
            source: values['source'] ?? '',
            purpose: values['purpose'] ?? '',
            expiresAt: DateTime.tryParse(values['expiresAt'] ?? '') ??
                DateTime.now().toUtc().add(const Duration(days: 365)),
          );
      await _loadContacts();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final view = _view;
    return CrmPage(
      breadcrumb: '业务数据 / 人员 / 详情',
      title: view?.person.name ?? '人员详情',
      onBack: () => context.go('/people'),
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记任职', onPressed: _join),
        AppButton(label: '登记联系方式', kind: AppButtonKind.primary, onPressed: _addContact),
      ],
      children: [
        if (view != null) ...[
          SectionCard(
            title: '档案',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _kv('姓名', view.person.name),
                _kv('来源', dash(view.person.source)),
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
              onRowTap: (row) => context.go('/businesses/${row.businessID}'),
              columns: [
                AppColumn(
                  title: '职务',
                  width: 180,
                  cell: (row) => plainText('${row.title} ${row.department}'.trim()),
                ),
                AppColumn(
                  title: '期间',
                  width: 220,
                  cell: (row) => plainText(
                    '${row.startDate}${row.endDate == null ? '' : ' 至 ${row.endDate}'}',
                  ),
                ),
                AppColumn(
                  title: '操作',
                  width: 140,
                  cell: (row) => Wrap(
                    children: [
                      AppButton(
                        label: '角色',
                        kind: AppButtonKind.link,
                        onPressed: () => _assignRole(row),
                      ),
                      if (row.endDate == null)
                        AppButton(
                          label: '离职',
                          kind: AppButtonKind.link,
                          onPressed: () => _leave(row),
                        ),
                    ],
                  ),
                ),
              ],
            ),
          ),
          SectionCard(
            title: '决策角色',
            child: AppTable<DecisionRole>(
              rows: view.roles,
              rowKey: (row) => row.id,
              emptyText: '暂无角色',
              pageSizes: const [],
              columns: [
                AppColumn(
                  title: '业务线',
                  width: 160,
                  cell: (row) => plainText(row.businessLine),
                ),
                AppColumn(title: '角色', width: 140, cell: (row) => plainText(row.role)),
                AppColumn(
                  title: '依据',
                  width: 240,
                  cell: (row) => plainText(dash(row.evidence)),
                ),
              ],
            ),
          ),
          SectionCard(
            title: '联系方式',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                AppFilterBar(
                  fields: [
                    FieldBlock(
                      label: '许可用途',
                      child: SizedBox(
                        height: AppSizes.control,
                        child: TextField(
                          controller: _purpose,
                          decoration: appFieldDecoration(hint: '业务联系'),
                        ),
                      ),
                    ),
                  ],
                  actions: [
                    AppButton(
                      label: '查询联系方式',
                      kind: AppButtonKind.primary,
                      onPressed: _loadContacts,
                    ),
                  ],
                ),
                if (_contactError.isNotEmpty) ...[
                  const SizedBox(height: 12),
                  ErrorBanner(_contactError, onRetry: _loadContacts),
                ],
                const SizedBox(height: 16),
                AppTable<Contact>(
                  rows: _contacts,
                  rowKey: (row) => row.id,
                  emptyText: '按用途读取后显示联系方式',
                  pageSizes: const [],
                  columns: [
                    AppColumn(
                      title: '渠道',
                      width: 100,
                      cell: (row) => plainText(labelOf(contactChannelLabels, row.channel)),
                    ),
                    AppColumn(
                      title: '内容',
                      width: 200,
                      cell: (row) => plainText(row.refused ? '已拒联' : dash(row.value)),
                    ),
                    AppColumn(
                      title: '用途',
                      width: 140,
                      cell: (row) => plainText(dash(row.purpose)),
                    ),
                    AppColumn(
                      title: '首选',
                      width: 80,
                      cell: (row) => StatusTag(
                        text: row.preferred ? '首选' : '普通',
                        tone: row.preferred ? TagTone.success : TagTone.neutral,
                      ),
                    ),
                    AppColumn(
                      title: '操作',
                      width: 80,
                      cell: (row) => AppButton(
                        label: row.preferred ? '取消首选' : '设为首选',
                        kind: AppButtonKind.link,
                        onPressed: () => _prefer(row),
                      ),
                    ),
                  ],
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
