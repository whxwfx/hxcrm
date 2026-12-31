import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import '../../../data/models/api.dart';
import '../../../data/models/sales.dart';
import '../../../data/repositories/crm_repository.dart';
import '../../core/labels.dart';
import '../../core/theme.dart';
import '../../core/widgets/app_select.dart';
import '../../core/widgets/app_widgets.dart';
import '../../core/widgets/create_dialogs.dart';
import '../session/session_controller.dart';

class SalesLineListView extends StatefulWidget {
  const SalesLineListView({super.key});
  @override
  State<SalesLineListView> createState() => _SalesLineListViewState();
}

class _SalesLineListViewState extends State<SalesLineListView> {
  bool _loading = true;
  String _error = '';
  ListPage<SalesLine>? _data;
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
      final data = await context.read<CrmRepository>().salesLines(page: _page);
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
      title: '登记业务目录',
      fields: const [
        CreateField('orgID', '组织 UUID'),
        CreateField('name', '业务名称'),
        CreateField('sources', '来源，逗号分隔'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().createSalesLine(
            orgID: values['orgID'] ?? '',
            name: values['name'] ?? '',
            sources: (values['sources'] ?? '')
                .split(',')
                .map((item) => item.trim())
                .where((item) => item.isNotEmpty)
                .toList(),
          );
      await _load(1);
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final rows = _data?.items ?? const <SalesLine>[];
    return CrmPage(
      breadcrumb: '销售 / 业务目录',
      title: '业务目录',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记业务', kind: AppButtonKind.primary, onPressed: _create),
      ],
      children: [
        SectionCard(
          child: Column(
            children: [
              AppTable<SalesLine>(
                rows: rows,
                rowKey: (row) => row.id,
                emptyText: '没有可见业务目录',
                pageSizes: const [],
                columns: [
                  AppColumn(title: '名称', width: 180, cell: (row) => plainText(row.name)),
                  AppColumn(
                    title: '来源',
                    width: 240,
                    cell: (row) => plainText(row.sources.join('、')),
                  ),
                  AppColumn(
                    title: '阶段',
                    width: 240,
                    cell: (row) => plainText(row.stages.join(' → ')),
                  ),
                ],
              ),
              if (_data != null)
                ServerPager(
                  page: _data!.page,
                  pageSize: _data!.pageSize,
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

class LeadListView extends StatefulWidget {
  const LeadListView({super.key});
  @override
  State<LeadListView> createState() => _LeadListViewState();
}

class _LeadListViewState extends State<LeadListView> {
  bool _loading = true;
  String _error = '';
  ListPage<SalesLead>? _data;
  String _state = '';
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
      final data = await context.read<CrmRepository>().leads(page: _page, state: _state);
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
      title: '登记线索',
      fields: const [
        CreateField('businessID', '主体 UUID'),
        CreateField('lineID', '业务 UUID'),
        CreateField('source', '来源'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final id = await context.read<CrmRepository>().createLead(
            businessID: values['businessID'] ?? '',
            lineID: values['lineID'] ?? '',
            source: values['source'] ?? '',
          );
      if (!mounted) return;
      context.go('/leads/$id');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final rows = _data?.items ?? const <SalesLead>[];
    return CrmPage(
      breadcrumb: '销售 / 线索',
      title: '线索',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记线索', kind: AppButtonKind.primary, onPressed: _create),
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
                    SegmentOption('open', '待认领'),
                    SegmentOption('claimed', '已认领'),
                    SegmentOption('assessing', '评估中'),
                    SegmentOption('deferred', '已暂缓'),
                    SegmentOption('converted', '已转化'),
                    SegmentOption('invalid', '无效'),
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
              AppTable<SalesLead>(
                rows: rows,
                rowKey: (row) => row.id,
                emptyText: '没有可见线索',
                pageSizes: const [],
                onRowTap: (row) => context.go('/leads/${row.id}'),
                columns: [
                  AppColumn(
                    title: '状态',
                    width: 100,
                    cell: (row) => StatusTag(
                      text: labelOf(leadStateLabels, row.state),
                      tone: TagTone.neutral,
                    ),
                  ),
                  AppColumn(title: '来源', width: 140, cell: (row) => plainText(row.source)),
                  AppColumn(
                    title: '主体',
                    width: 200,
                    cell: (row) => plainText(row.businessID),
                  ),
                  AppColumn(
                    title: '负责人',
                    width: 180,
                    cell: (row) => plainText(dash(row.ownerID)),
                  ),
                  AppColumn(
                    title: '操作',
                    width: 80,
                    cell: (row) => AppButton(
                      label: '详情',
                      kind: AppButtonKind.link,
                      onPressed: () => context.go('/leads/${row.id}'),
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
                ),
            ],
          ),
        ),
      ],
    );
  }
}

class LeadDetailView extends StatefulWidget {
  const LeadDetailView({super.key, required this.id});
  final String id;
  @override
  State<LeadDetailView> createState() => _LeadDetailViewState();
}

class _LeadDetailViewState extends State<LeadDetailView> {
  bool _loading = true;
  String _error = '';
  LeadView? _view;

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
      final view = await context.read<CrmRepository>().lead(widget.id);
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

  Future<void> _act(String action) async {
    final view = _view;
    if (view == null) return;
    final values = action == 'claim'
        ? <String, String>{}
        : await showCreateDialog(
            context: context,
            title: '线索动作',
            fields: [
              const CreateField('note', '说明', maxLines: 3),
              if (action == 'defer') const CreateField('resumeWhen', '恢复条件'),
            ],
          );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().actLead(
            id: widget.id,
            version: view.lead.version,
            action: action,
            note: values['note'] ?? '',
            resumeWhen: values['resumeWhen'] ?? '',
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _allocate() async {
    final view = _view;
    if (view == null) return;
    final values = await showCreateDialog(
      context: context,
      title: '分配线索',
      fields: const [
        CreateField('ownerID', '负责人 UUID，可空表示回收'),
        CreateField('note', '说明', maxLines: 2),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().allocateLead(
            id: widget.id,
            version: view.lead.version,
            note: values['note'] ?? '',
            ownerID: values['ownerID'],
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _convert() async {
    final view = _view;
    if (view == null) return;
    final values = await showCreateDialog(
      context: context,
      title: '转化商机',
      fields: const [
        CreateField('needs', '需求', maxLines: 3),
        CreateField('nextStep', '下一步'),
        CreateField('decisionChain', '决策链'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final id = await context.read<CrmRepository>().convertLead(
            id: widget.id,
            version: view.lead.version,
            needs: values['needs'] ?? '',
            nextStep: values['nextStep'] ?? '',
            decisionChain: values['decisionChain'] ?? '',
          );
      if (!mounted) return;
      context.go('/opportunities/$id');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final view = _view;
    return CrmPage(
      breadcrumb: '销售 / 线索 / 详情',
      title: '线索详情',
      onBack: () => context.go('/leads'),
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '认领', onPressed: () => _act('claim')),
        AppButton(label: '评估', onPressed: () => _act('assess')),
        AppButton(label: '暂缓', onPressed: () => _act('defer')),
        AppButton(label: '恢复', onPressed: () => _act('resume')),
        AppButton(label: '无效', kind: AppButtonKind.danger, onPressed: () => _act('invalidate')),
        AppButton(label: '分配', onPressed: _allocate),
        AppButton(label: '转化', kind: AppButtonKind.primary, onPressed: _convert),
      ],
      children: [
        if (view != null) ...[
          SectionCard(
            title: '线索',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _kv('状态', labelOf(leadStateLabels, view.lead.state)),
                _kv('来源', view.lead.source),
                _kv('主体', view.lead.businessID),
                _kv('业务', view.lead.lineID),
                _kv('负责人', dash(view.lead.ownerID)),
                _kv('版本', '${view.lead.version}'),
                _kv('评估', dash(view.lead.assessment)),
                if (view.opportunityID != null) _kv('商机', view.opportunityID!),
              ],
            ),
          ),
          SectionCard(
            title: '历史',
            child: AppTable<SalesChange>(
              rows: view.history,
              rowKey: (row) => '${row.version}',
              emptyText: '暂无历史',
              pageSizes: const [],
              columns: [
                AppColumn(title: '动作', width: 120, cell: (row) => plainText(row.action)),
                AppColumn(title: '状态', width: 120, cell: (row) => plainText(row.state)),
                AppColumn(title: '说明', width: 240, cell: (row) => plainText(dash(row.note))),
              ],
            ),
          ),
        ],
      ],
    );
  }
}

class OpportunityListView extends StatefulWidget {
  const OpportunityListView({super.key});
  @override
  State<OpportunityListView> createState() => _OpportunityListViewState();
}

class _OpportunityListViewState extends State<OpportunityListView> {
  bool _loading = true;
  String _error = '';
  ListPage<Opportunity>? _data;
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
      final data = await context.read<CrmRepository>().opportunities(page: _page);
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
      title: '登记商机',
      fields: const [
        CreateField('businessID', '主体 UUID'),
        CreateField('lineID', '业务 UUID'),
        CreateField('needs', '需求', maxLines: 3),
        CreateField('nextStep', '下一步'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final id = await context.read<CrmRepository>().createOpportunity(
            businessID: values['businessID'] ?? '',
            lineID: values['lineID'] ?? '',
            needs: values['needs'] ?? '',
            nextStep: values['nextStep'] ?? '',
          );
      if (!mounted) return;
      context.go('/opportunities/$id');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final rows = _data?.items ?? const <Opportunity>[];
    return CrmPage(
      breadcrumb: '销售 / 商机',
      title: '商机',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记商机', kind: AppButtonKind.primary, onPressed: _create),
      ],
      children: [
        SectionCard(
          child: Column(
            children: [
              AppTable<Opportunity>(
                rows: rows,
                rowKey: (row) => row.id,
                emptyText: '没有可见商机',
                pageSizes: const [],
                onRowTap: (row) => context.go('/opportunities/${row.id}'),
                columns: [
                  AppColumn(title: '阶段', width: 120, cell: (row) => plainText(row.stage)),
                  AppColumn(title: '状态', width: 100, cell: (row) => plainText(row.state)),
                  AppColumn(title: '需求', width: 220, cell: (row) => plainText(dash(row.needs))),
                  AppColumn(
                    title: '金额',
                    width: 120,
                    cell: (row) => plainText('${row.amountCents} 分'),
                  ),
                  AppColumn(
                    title: '操作',
                    width: 80,
                    cell: (row) => AppButton(
                      label: '详情',
                      kind: AppButtonKind.link,
                      onPressed: () => context.go('/opportunities/${row.id}'),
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
                ),
            ],
          ),
        ),
      ],
    );
  }
}

class OpportunityDetailView extends StatefulWidget {
  const OpportunityDetailView({super.key, required this.id});
  final String id;
  @override
  State<OpportunityDetailView> createState() => _OpportunityDetailViewState();
}

class _OpportunityDetailViewState extends State<OpportunityDetailView> {
  bool _loading = true;
  String _error = '';
  OpportunityView? _view;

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
      final view = await context.read<CrmRepository>().opportunity(widget.id);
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

  Future<void> _act(String action) async {
    final view = _view;
    if (view == null) return;
    final values = await showCreateDialog(
      context: context,
      title: '商机动作',
      fields: [
        if (action == 'confirm') const CreateField('needs', '需求', maxLines: 2),
        if (action == 'confirm') const CreateField('decisionChain', '决策链'),
        if (action == 'advance') const CreateField('stage', '目标阶段'),
        if (action == 'advance' || action == 'resume') const CreateField('nextStep', '下一步'),
        if (action == 'forecast') const CreateField('amountCents', '金额（分）'),
        if (action == 'forecast') const CreateField('probability', '概率 0-100'),
        if (action == 'pause') const CreateField('reviewAt', '复查时间 RFC3339'),
        const CreateField('note', '说明', maxLines: 2),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().actOpportunity(
            id: widget.id,
            version: view.opportunity.version,
            action: action,
            stage: values['stage'] ?? '',
            needs: values['needs'] ?? '',
            decisionChain: values['decisionChain'] ?? '',
            nextStep: values['nextStep'] ?? '',
            amountCents: int.tryParse(values['amountCents'] ?? ''),
            probability: int.tryParse(values['probability'] ?? ''),
            reviewAt: DateTime.tryParse(values['reviewAt'] ?? ''),
            note: values['note'] ?? '',
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _restart() async {
    final view = _view;
    if (view == null) return;
    final values = await showCreateDialog(
      context: context,
      title: '重启商机',
      fields: const [
        CreateField('needs', '需求', maxLines: 2),
        CreateField('nextStep', '下一步'),
        CreateField('decisionChain', '决策链'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final id = await context.read<CrmRepository>().restartOpportunity(
            id: widget.id,
            version: view.opportunity.version,
            needs: values['needs'] ?? '',
            nextStep: values['nextStep'] ?? '',
            decisionChain: values['decisionChain'] ?? '',
          );
      if (!mounted) return;
      context.go('/opportunities/$id');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _member() async {
    final view = _view;
    if (view == null) return;
    final values = await showCreateDialog(
      context: context,
      title: '调整协作人',
      fields: const [
        CreateField('userID', '用户 UUID'),
        CreateField('remove', '移除填 true，否则 false', initial: 'false'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().setSalesMember(
            responsibilityID: view.opportunity.responsibilityID,
            version: view.opportunity.assignmentVersion,
            userID: values['userID'] ?? '',
            remove: (values['remove'] ?? '') == 'true',
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _win() async {
    final view = _view;
    if (view == null) return;
    final values = await showCreateDialog(
      context: context,
      title: '核实赢单',
      fields: const [
        CreateField('evidence', '签署凭证', maxLines: 2),
        CreateField('conditions', '成交条件', maxLines: 2),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().winOpportunity(
            id: widget.id,
            version: view.opportunity.version,
            evidence: values['evidence'] ?? '',
            conditions: values['conditions'] ?? '',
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
      breadcrumb: '销售 / 商机 / 详情',
      title: '商机详情',
      onBack: () => context.go('/opportunities'),
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '确认需求', onPressed: () => _act('confirm')),
        AppButton(label: '推进', onPressed: () => _act('advance')),
        AppButton(label: '预测', onPressed: () => _act('forecast')),
        AppButton(label: '暂停', onPressed: () => _act('pause')),
        AppButton(label: '恢复', onPressed: () => _act('resume')),
        AppButton(label: '失单', kind: AppButtonKind.danger, onPressed: () => _act('lose')),
        AppButton(label: '重启', onPressed: _restart),
        AppButton(label: '协作人', onPressed: _member),
        AppButton(label: '赢单', kind: AppButtonKind.primary, onPressed: _win),
      ],
      children: [
        if (view != null)
          SectionCard(
            title: '商机',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _kv('阶段', view.opportunity.stage),
                _kv('状态', view.opportunity.state),
                _kv('需求', dash(view.opportunity.needs)),
                _kv('下一步', dash(view.opportunity.nextStep)),
                _kv('决策链', dash(view.opportunity.decisionChain)),
                _kv('版本', '${view.opportunity.version}'),
                _kv('主体', view.opportunity.businessID),
              ],
            ),
          ),
      ],
    );
  }
}

class CustomerListView extends StatefulWidget {
  const CustomerListView({super.key});
  @override
  State<CustomerListView> createState() => _CustomerListViewState();
}

class _CustomerListViewState extends State<CustomerListView> {
  bool _loading = true;
  String _error = '';
  ListPage<Customer>? _data;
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
      final data = await context.read<CrmRepository>().customers(page: _page);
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
    final userID = context.read<SessionController>().snapshot.userID;
    final values = await showCreateDialog(
      context: context,
      title: '登记客户',
      fields: [
        const CreateField('businessID', '主体 UUID'),
        const CreateField('lineID', '业务 UUID'),
        CreateField('ownerID', '负责人 UUID', initial: userID),
        const CreateField('tier', '等级'),
        const CreateField('proofType', '凭证类型 historical/effective/exception'),
        const CreateField('evidence', '凭证', maxLines: 2),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final id = await context.read<CrmRepository>().createCustomer(
            businessID: values['businessID'] ?? '',
            lineID: values['lineID'] ?? '',
            ownerID: values['ownerID'] ?? '',
            tier: values['tier'] ?? '',
            proofType: values['proofType'] ?? '',
            evidence: values['evidence'] ?? '',
          );
      if (!mounted) return;
      context.go('/customers/$id');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final rows = _data?.items ?? const <Customer>[];
    return CrmPage(
      breadcrumb: '销售 / 客户',
      title: '客户',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记客户', kind: AppButtonKind.primary, onPressed: _create),
      ],
      children: [
        SectionCard(
          child: Column(
            children: [
              AppTable<Customer>(
                rows: rows,
                rowKey: (row) => row.id,
                emptyText: '没有可见客户',
                pageSizes: const [],
                onRowTap: (row) => context.go('/customers/${row.id}'),
                columns: [
                  AppColumn(title: '等级', width: 100, cell: (row) => plainText(row.tier)),
                  AppColumn(title: '状态', width: 100, cell: (row) => plainText(row.state)),
                  AppColumn(title: '主体', width: 220, cell: (row) => plainText(row.businessID)),
                  AppColumn(
                    title: '操作',
                    width: 80,
                    cell: (row) => AppButton(
                      label: '详情',
                      kind: AppButtonKind.link,
                      onPressed: () => context.go('/customers/${row.id}'),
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
                ),
            ],
          ),
        ),
      ],
    );
  }
}

class CustomerDetailView extends StatefulWidget {
  const CustomerDetailView({super.key, required this.id});
  final String id;
  @override
  State<CustomerDetailView> createState() => _CustomerDetailViewState();
}

class _CustomerDetailViewState extends State<CustomerDetailView> {
  bool _loading = true;
  String _error = '';
  CustomerView? _view;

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
      final view = await context.read<CrmRepository>().customer(widget.id);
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

  Future<void> _act(String action) async {
    final view = _view;
    if (view == null) return;
    final values = await showCreateDialog(
      context: context,
      title: '客户动作',
      fields: [
        const CreateField('note', '说明', maxLines: 2),
        if (action != 'tier') const CreateField('lineID', '业务 UUID'),
        if (action == 'tier') const CreateField('tier', '新等级'),
        if (action == 'verify') const CreateField('proofType', '凭证类型'),
        if (action == 'verify') const CreateField('evidence', '凭证'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().actCustomer(
            id: widget.id,
            version: view.customer.version,
            action: action,
            note: values['note'] ?? '',
            lineID: values['lineID'],
            tier: values['tier'] ?? '',
            proofType: values['proofType'] ?? '',
            evidence: values['evidence'] ?? '',
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _member() async {
    final view = _view;
    if (view == null) return;
    final values = await showCreateDialog(
      context: context,
      title: '调整协作人',
      fields: const [
        CreateField('userID', '用户 UUID'),
        CreateField('remove', '移除填 true，否则 false', initial: 'false'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().setSalesMember(
            responsibilityID: view.customer.responsibilityID,
            version: view.customer.assignmentVersion,
            userID: values['userID'] ?? '',
            remove: (values['remove'] ?? '') == 'true',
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
      breadcrumb: '销售 / 客户 / 详情',
      title: '客户详情',
      onBack: () => context.go('/customers'),
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '调级', onPressed: () => _act('tier')),
        AppButton(label: '核准业务', onPressed: () => _act('verify')),
        AppButton(label: '暂停', onPressed: () => _act('pause')),
        AppButton(label: '恢复', onPressed: () => _act('resume')),
        AppButton(label: '结束业务', kind: AppButtonKind.danger, onPressed: () => _act('end')),
        AppButton(label: '协作人', onPressed: _member),
      ],
      children: [
        if (view != null) ...[
          SectionCard(
            title: '客户',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _kv('等级', view.customer.tier),
                _kv('状态', view.customer.state),
                _kv('主体', view.customer.businessID),
                _kv('版本', '${view.customer.version}'),
              ],
            ),
          ),
          SectionCard(
            title: '业务凭证',
            child: AppTable<CustomerLine>(
              rows: view.lines,
              rowKey: (row) => row.lineID,
              emptyText: '暂无业务',
              pageSizes: const [],
              columns: [
                AppColumn(title: '业务', width: 200, cell: (row) => plainText(row.lineID)),
                AppColumn(title: '状态', width: 100, cell: (row) => plainText(row.state)),
                AppColumn(title: '凭证', width: 140, cell: (row) => plainText(row.proofType)),
              ],
            ),
          ),
        ],
      ],
    );
  }
}

class ActivityListView extends StatefulWidget {
  const ActivityListView({super.key});
  @override
  State<ActivityListView> createState() => _ActivityListViewState();
}

class _ActivityListViewState extends State<ActivityListView> {
  bool _loading = true;
  String _error = '';
  ListPage<Activity>? _data;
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
      final data = await context.read<CrmRepository>().activities(page: _page);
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
      title: '登记跟进',
      fields: const [
        CreateField('businessID', '主体 UUID'),
        CreateField('kind', '类型 meeting/visit/call/message/note'),
        CreateField('summary', '摘要', maxLines: 3),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final id = await context.read<CrmRepository>().createActivity(
            businessID: values['businessID'] ?? '',
            kind: values['kind'] ?? '',
            occurredAt: DateTime.now().toUtc(),
            summary: values['summary'] ?? '',
          );
      if (!mounted) return;
      context.go('/activities/$id');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final rows = _data?.items ?? const <Activity>[];
    return CrmPage(
      breadcrumb: '销售 / 跟进',
      title: '跟进',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记跟进', kind: AppButtonKind.primary, onPressed: _create),
      ],
      children: [
        SectionCard(
          child: Column(
            children: [
              AppTable<Activity>(
                rows: rows,
                rowKey: (row) => row.id,
                emptyText: '没有可见跟进',
                pageSizes: const [],
                onRowTap: (row) => context.go('/activities/${row.id}'),
                columns: [
                  AppColumn(title: '类型', width: 100, cell: (row) => plainText(row.kind)),
                  AppColumn(title: '摘要', width: 280, cell: (row) => plainText(dash(row.summary))),
                  AppColumn(title: '主体', width: 200, cell: (row) => plainText(row.businessID)),
                ],
              ),
              if (_data != null)
                ServerPager(
                  page: _data!.page,
                  pageSize: _data!.pageSize,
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

class ActivityDetailView extends StatefulWidget {
  const ActivityDetailView({super.key, required this.id});
  final String id;
  @override
  State<ActivityDetailView> createState() => _ActivityDetailViewState();
}

class _ActivityDetailViewState extends State<ActivityDetailView> {
  bool _loading = true;
  String _error = '';
  ActivityView? _view;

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
      final view = await context.read<CrmRepository>().activity(widget.id);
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

  Future<void> _attach() async {
    final values = await showCreateDialog(
      context: context,
      title: '上传附件',
      fields: const [
        CreateField('name', '文件名'),
        CreateField('purpose', '用途'),
        CreateField('content', '文本内容', maxLines: 4),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CrmRepository>().addAttachment(
            activityID: widget.id,
            name: values['name'] ?? '',
            purpose: values['purpose'] ?? '',
            content: utf8.encode(values['content'] ?? ''),
            expiresAt: DateTime.now().toUtc().add(const Duration(days: 365)),
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _openAttachment(SalesAttachment row) async {
    try {
      final content = await context.read<CrmRepository>().attachmentContent(row.id);
      if (!mounted) return;
      showTip(context, content.isEmpty ? row.name : content);
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final view = _view;
    return CrmPage(
      breadcrumb: '销售 / 跟进 / 详情',
      title: '跟进详情',
      onBack: () => context.go('/activities'),
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '上传附件', kind: AppButtonKind.primary, onPressed: _attach),
      ],
      children: [
        if (view != null) ...[
          SectionCard(
            title: '记录',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _kv('类型', view.activity.kind),
                _kv('摘要', view.partial ? '部分可见，正文受保护' : dash(view.activity.summary)),
                _kv('主体', view.activity.businessID),
              ],
            ),
          ),
          SectionCard(
            title: '附件',
            child: AppTable<SalesAttachment>(
              rows: view.attachments,
              rowKey: (row) => row.id,
              emptyText: '暂无附件',
              pageSizes: const [],
              onRowTap: _openAttachment,
              columns: [
                AppColumn(title: '名称', width: 180, cell: (row) => plainText(row.name)),
                AppColumn(title: '用途', width: 140, cell: (row) => plainText(row.purpose)),
              ],
            ),
          ),
        ],
      ],
    );
  }
}

class ActionListView extends StatefulWidget {
  const ActionListView({super.key});
  @override
  State<ActionListView> createState() => _ActionListViewState();
}

class _ActionListViewState extends State<ActionListView> {
  bool _loading = true;
  String _error = '';
  ListPage<SalesTask>? _data;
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
      final data = await context.read<CrmRepository>().actions(page: _page);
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
      title: '登记行动',
      fields: const [
        CreateField('businessID', '主体 UUID'),
        CreateField('kind', '类型 commitment/visit/todo/contact'),
        CreateField('title', '标题'),
        CreateField('dueAt', '截止时间 RFC3339'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final due = DateTime.tryParse(values['dueAt'] ?? '') ??
          DateTime.now().toUtc().add(const Duration(days: 1));
      final id = await context.read<CrmRepository>().createAction(
            businessID: values['businessID'] ?? '',
            kind: values['kind'] ?? '',
            title: values['title'] ?? '',
            dueAt: due,
          );
      if (!mounted) return;
      context.go('/actions/$id');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final rows = _data?.items ?? const <SalesTask>[];
    return CrmPage(
      breadcrumb: '销售 / 行动',
      title: '行动',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记行动', kind: AppButtonKind.primary, onPressed: _create),
      ],
      children: [
        SectionCard(
          child: Column(
            children: [
              AppTable<SalesTask>(
                rows: rows,
                rowKey: (row) => row.id,
                emptyText: '没有可见行动',
                pageSizes: const [],
                onRowTap: (row) => context.go('/actions/${row.id}'),
                columns: [
                  AppColumn(title: '标题', width: 200, cell: (row) => plainText(row.title)),
                  AppColumn(title: '类型', width: 120, cell: (row) => plainText(row.kind)),
                  AppColumn(title: '状态', width: 100, cell: (row) => plainText(row.state)),
                  AppColumn(
                    title: '逾期',
                    width: 80,
                    cell: (row) => plainText(row.overdue ? '是' : '否'),
                  ),
                ],
              ),
              if (_data != null)
                ServerPager(
                  page: _data!.page,
                  pageSize: _data!.pageSize,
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

class ActionDetailView extends StatefulWidget {
  const ActionDetailView({super.key, required this.id});
  final String id;
  @override
  State<ActionDetailView> createState() => _ActionDetailViewState();
}

class _ActionDetailViewState extends State<ActionDetailView> {
  bool _loading = true;
  String _error = '';
  SalesTaskView? _view;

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
      final view = await context.read<CrmRepository>().action(widget.id);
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

  Future<void> _act(String action) async {
    final view = _view;
    if (view == null) return;
    String note = '';
    if (action == 'cancel') {
      final values = await showCreateDialog(
        context: context,
        title: '取消行动',
        fields: const [CreateField('note', '说明', maxLines: 2)],
      );
      if (values == null || !mounted) return;
      note = values['note'] ?? '';
    }
    try {
      await context.read<CrmRepository>().actAction(
            id: widget.id,
            version: view.task.version,
            action: action,
            note: note,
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
      breadcrumb: '销售 / 行动 / 详情',
      title: view?.task.title ?? '行动详情',
      onBack: () => context.go('/actions'),
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '开始', onPressed: () => _act('start')),
        AppButton(label: '完成', kind: AppButtonKind.primary, onPressed: () => _act('complete')),
        AppButton(label: '取消', kind: AppButtonKind.danger, onPressed: () => _act('cancel')),
      ],
      children: [
        if (view != null)
          SectionCard(
            title: '行动',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _kv('状态', view.task.state),
                _kv('类型', view.task.kind),
                _kv('主体', view.task.businessID),
                _kv('版本', '${view.task.version}'),
              ],
            ),
          ),
      ],
    );
  }
}

class InboxView extends StatefulWidget {
  const InboxView({super.key});
  @override
  State<InboxView> createState() => _InboxViewState();
}

class _InboxViewState extends State<InboxView> {
  bool _loading = true;
  String _error = '';
  ListPage<SalesNotice>? _data;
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
      final data = await context.read<CrmRepository>().inbox(page: _page);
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

  Future<void> _open(SalesNotice notice) async {
    try {
      final repo = context.read<CrmRepository>();
      final target = await repo.openInbox(notice.id);
      await repo.readInbox(notice.id);
      if (!mounted) return;
      context.go('/actions/${target.task.id}');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final rows = _data?.items ?? const <SalesNotice>[];
    return CrmPage(
      breadcrumb: '销售 / 收件箱',
      title: '收件箱',
      error: _error,
      onRetry: _load,
      loading: _loading,
      children: [
        SectionCard(
          child: Column(
            children: [
              AppTable<SalesNotice>(
                rows: rows,
                rowKey: (row) => row.id,
                emptyText: '没有站内提醒',
                pageSizes: const [],
                onRowTap: _open,
                columns: [
                  AppColumn(title: '任务', width: 220, cell: (row) => plainText(row.taskID)),
                  AppColumn(title: '周期', width: 160, cell: (row) => plainText(row.cycle)),
                  AppColumn(
                    title: '已读',
                    width: 80,
                    cell: (row) => plainText(row.readAt == null ? '否' : '是'),
                  ),
                  AppColumn(
                    title: '操作',
                    width: 80,
                    cell: (row) => AppButton(
                      label: '打开',
                      kind: AppButtonKind.link,
                      onPressed: () => _open(row),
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
