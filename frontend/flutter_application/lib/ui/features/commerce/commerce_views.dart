import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import '../../../data/models/api.dart';
import '../../../data/models/commerce.dart';
import '../../../data/repositories/commerce_repository.dart';
import '../../core/theme.dart';
import '../../core/widgets/app_widgets.dart';
import '../../core/widgets/create_dialogs.dart';
import '../session/session_controller.dart';

class ProductListView extends StatefulWidget {
  const ProductListView({super.key});
  @override
  State<ProductListView> createState() => _ProductListViewState();
}

class _ProductListViewState extends State<ProductListView> {
  bool _loading = true;
  String _error = '';
  ListPage<Product>? _data;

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
      final data = await context.read<CommerceRepository>().products();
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
      title: '登记产品',
      fields: const [
        CreateField('orgID', '组织 UUID'),
        CreateField('lineID', '业务 UUID'),
        CreateField('name', '名称'),
        CreateField('unit', '单位'),
        CreateField('currency', '币种', initial: 'CNY'),
        CreateField('priceCents', '单价（分）'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CommerceRepository>().createProduct(
            orgID: values['orgID'] ?? '',
            lineID: values['lineID'] ?? '',
            name: values['name'] ?? '',
            unit: values['unit'] ?? '',
            currency: values['currency'] ?? '',
            priceCents: int.tryParse(values['priceCents'] ?? '') ?? 0,
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    return CrmPage(
      breadcrumb: '商务 / 产品',
      title: '产品',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记产品', kind: AppButtonKind.primary, onPressed: _create),
      ],
      children: [
        SectionCard(
          child: AppTable<Product>(
            rows: _data?.items ?? const [],
            rowKey: (row) => row.id,
            emptyText: '没有可见产品',
            pageSizes: const [],
            columns: [
              AppColumn(title: '名称', width: 180, cell: (row) => plainText(row.name)),
              AppColumn(title: '单位', width: 80, cell: (row) => plainText(row.unit)),
              AppColumn(
                title: '单价',
                width: 140,
                cell: (row) => plainText('${row.priceCents} ${row.currency} 分'),
              ),
            ],
          ),
        ),
      ],
    );
  }
}

class QuoteListView extends StatefulWidget {
  const QuoteListView({super.key});
  @override
  State<QuoteListView> createState() => _QuoteListViewState();
}

class _QuoteListViewState extends State<QuoteListView> {
  bool _loading = true;
  String _error = '';
  ListPage<Quote>? _data;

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
      final data = await context.read<CommerceRepository>().quotes();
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
      title: '登记报价',
      fields: const [
        CreateField('businessID', '主体 UUID'),
        CreateField('lineID', '业务 UUID'),
        CreateField('productID', '产品 UUID'),
        CreateField('quantity', '数量'),
        CreateField('unitCents', '单价（分）'),
        CreateField('validUntil', '有效期 RFC3339'),
        CreateField('note', '说明', maxLines: 2),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final id = await context.read<CommerceRepository>().createQuote(
            businessID: values['businessID'] ?? '',
            lineID: values['lineID'] ?? '',
            validUntil: DateTime.tryParse(values['validUntil'] ?? '') ??
                DateTime.now().toUtc().add(const Duration(days: 30)),
            note: values['note'] ?? '',
            items: [
              {
                'productID': values['productID'] ?? '',
                'quantity': int.tryParse(values['quantity'] ?? '') ?? 1,
                'unitCents': int.tryParse(values['unitCents'] ?? '') ?? 0,
              },
            ],
          );
      if (!mounted) return;
      context.go('/quotes/$id');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    return CrmPage(
      breadcrumb: '商务 / 报价',
      title: '报价',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记报价', kind: AppButtonKind.primary, onPressed: _create),
      ],
      children: [
        SectionCard(
          child: AppTable<Quote>(
            rows: _data?.items ?? const [],
            rowKey: (row) => row.id,
            emptyText: '没有可见报价',
            pageSizes: const [],
            onRowTap: (row) => context.go('/quotes/${row.id}'),
            columns: [
              AppColumn(title: '主体', width: 200, cell: (row) => plainText(row.businessID)),
              AppColumn(
                title: '金额',
                width: 140,
                cell: (row) => plainText('${row.totalCents} ${row.currency} 分'),
              ),
              AppColumn(title: '版本', width: 80, cell: (row) => plainText('${row.revision}')),
            ],
          ),
        ),
      ],
    );
  }
}

class QuoteDetailView extends StatefulWidget {
  const QuoteDetailView({super.key, required this.id});
  final String id;
  @override
  State<QuoteDetailView> createState() => _QuoteDetailViewState();
}

class _QuoteDetailViewState extends State<QuoteDetailView> {
  bool _loading = true;
  String _error = '';
  QuoteView? _view;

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
      final view = await context.read<CommerceRepository>().quote(widget.id);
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
    final view = _view;
    return CrmPage(
      breadcrumb: '商务 / 报价 / 详情',
      title: '报价详情',
      onBack: () => context.go('/quotes'),
      error: _error,
      onRetry: _load,
      loading: _loading,
      children: [
        if (view != null) ...[
          SectionCard(
            title: '报价',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _kv('主体', view.quote.businessID),
                _kv('金额', '${view.quote.totalCents} ${view.quote.currency} 分'),
                _kv('说明', dash(view.quote.note)),
              ],
            ),
          ),
          SectionCard(
            title: '明细',
            child: AppTable<QuoteItem>(
              rows: view.items,
              rowKey: (row) => row.productID,
              emptyText: '暂无明细',
              pageSizes: const [],
              columns: [
                AppColumn(title: '产品', width: 180, cell: (row) => plainText(row.productName)),
                AppColumn(title: '数量', width: 80, cell: (row) => plainText('${row.quantity}')),
                AppColumn(title: '单价', width: 100, cell: (row) => plainText('${row.unitCents}')),
              ],
            ),
          ),
        ],
      ],
    );
  }
}

class ContractListView extends StatefulWidget {
  const ContractListView({super.key});
  @override
  State<ContractListView> createState() => _ContractListViewState();
}

class _ContractListViewState extends State<ContractListView> {
  bool _loading = true;
  String _error = '';
  ListPage<Contract>? _data;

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
      final data = await context.read<CommerceRepository>().contracts();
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
      title: '起草合同',
      fields: const [
        CreateField('quoteID', '报价 UUID'),
        CreateField('number', '合同编号'),
        CreateField('kind', '类型 original/revision/amendment/renewal', initial: 'original'),
        CreateField('terms', '条款', maxLines: 3),
        CreateField('partyA', '甲方主体 UUID'),
        CreateField('partyB', '乙方主体 UUID'),
        CreateField('startAt', '起始 RFC3339'),
        CreateField('endAt', '终止 RFC3339'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final id = await context.read<CommerceRepository>().createContract(
            quoteID: values['quoteID'] ?? '',
            kind: values['kind'] ?? 'original',
            number: values['number'] ?? '',
            terms: values['terms'] ?? '',
            startAt: DateTime.tryParse(values['startAt'] ?? '') ?? DateTime.now().toUtc(),
            endAt: DateTime.tryParse(values['endAt'] ?? '') ??
                DateTime.now().toUtc().add(const Duration(days: 365)),
            parties: [
              {'businessID': values['partyA'] ?? '', 'role': 'party'},
              {'businessID': values['partyB'] ?? '', 'role': 'party'},
            ],
          );
      if (!mounted) return;
      context.go('/contracts/$id');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    return CrmPage(
      breadcrumb: '商务 / 合同',
      title: '合同',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '起草合同', kind: AppButtonKind.primary, onPressed: _create),
      ],
      children: [
        SectionCard(
          child: AppTable<Contract>(
            rows: _data?.items ?? const [],
            rowKey: (row) => row.id,
            emptyText: '没有可见合同',
            pageSizes: const [],
            onRowTap: (row) => context.go('/contracts/${row.id}'),
            columns: [
              AppColumn(title: '编号', width: 160, cell: (row) => plainText(row.number)),
              AppColumn(title: '状态', width: 100, cell: (row) => plainText(row.state)),
              AppColumn(title: '类型', width: 120, cell: (row) => plainText(row.kind)),
            ],
          ),
        ),
      ],
    );
  }
}

class ContractDetailView extends StatefulWidget {
  const ContractDetailView({super.key, required this.id});
  final String id;
  @override
  State<ContractDetailView> createState() => _ContractDetailViewState();
}

class _ContractDetailViewState extends State<ContractDetailView> {
  bool _loading = true;
  String _error = '';
  ContractView? _view;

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
      final view = await context.read<CommerceRepository>().contract(widget.id);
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
      title: '合同动作',
      fields: const [CreateField('note', '说明', maxLines: 2)],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CommerceRepository>().actContract(
            id: widget.id,
            version: view.contract.version,
            action: action,
            note: values['note'] ?? '',
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _sign() async {
    final view = _view;
    if (view == null) return;
    final values = await showCreateDialog(
      context: context,
      title: '登记签署',
      fields: const [CreateField('evidence', '签署凭证', maxLines: 2)],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CommerceRepository>().signContract(
            id: widget.id,
            version: view.contract.version,
            signatures: [
              for (final party in view.parties)
                {
                  'businessID': party.businessID,
                  'evidence': values['evidence'] ?? '',
                },
            ],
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
      title: '合同审批',
      fields: const [CreateField('note', '说明', maxLines: 2)],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CommerceRepository>().reviewContract(
            id: widget.id,
            version: view.contract.version,
            decision: decision,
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
      breadcrumb: '商务 / 合同 / 详情',
      title: view?.contract.number ?? '合同详情',
      onBack: () => context.go('/contracts'),
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '提交', onPressed: () => _act('submit')),
        AppButton(label: '通过', onPressed: () => _review('approve')),
        AppButton(label: '驳回', kind: AppButtonKind.danger, onPressed: () => _review('reject')),
        AppButton(label: '签署', onPressed: _sign),
        AppButton(label: '生效', kind: AppButtonKind.primary, onPressed: () => _act('activate')),
        AppButton(label: '履行', onPressed: () => _act('fulfill')),
        AppButton(label: '到期', onPressed: () => _act('expire')),
        AppButton(label: '终止', kind: AppButtonKind.danger, onPressed: () => _act('terminate')),
        AppButton(label: '完成', onPressed: () => _act('complete')),
      ],
      children: [
        if (view != null)
          SectionCard(
            title: '合同',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _kv('状态', view.contract.state),
                _kv('条款', dash(view.contract.terms)),
                _kv('版本', '${view.contract.version}'),
                _kv('金额', '${view.contract.totalCents} 分'),
              ],
            ),
          ),
      ],
    );
  }
}

class CooperationListView extends StatefulWidget {
  const CooperationListView({super.key});
  @override
  State<CooperationListView> createState() => _CooperationListViewState();
}

class _CooperationListViewState extends State<CooperationListView> {
  bool _loading = true;
  String _error = '';
  ListPage<Cooperation>? _data;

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
      final data = await context.read<CommerceRepository>().cooperations();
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
      title: '登记合作',
      fields: const [
        CreateField('customerID', '客户 UUID'),
        CreateField('lineID', '业务 UUID'),
        CreateField('scope', '范围'),
        CreateField('contractID', '合同 UUID，可空'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final id = await context.read<CommerceRepository>().createCooperation(
            customerID: values['customerID'] ?? '',
            lineID: values['lineID'] ?? '',
            scope: values['scope'] ?? '',
            contractID: values['contractID'],
          );
      if (!mounted) return;
      context.go('/cooperations/$id');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    return CrmPage(
      breadcrumb: '商务 / 合作',
      title: '合作',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记合作', kind: AppButtonKind.primary, onPressed: _create),
      ],
      children: [
        SectionCard(
          child: AppTable<Cooperation>(
            rows: _data?.items ?? const [],
            rowKey: (row) => row.id,
            emptyText: '没有可见合作',
            pageSizes: const [],
            onRowTap: (row) => context.go('/cooperations/${row.id}'),
            columns: [
              AppColumn(title: '状态', width: 120, cell: (row) => plainText(row.state)),
              AppColumn(title: '范围', width: 200, cell: (row) => plainText(dash(row.scope))),
              AppColumn(title: '客户', width: 200, cell: (row) => plainText(row.customerID)),
            ],
          ),
        ),
      ],
    );
  }
}

class CooperationDetailView extends StatefulWidget {
  const CooperationDetailView({super.key, required this.id});
  final String id;
  @override
  State<CooperationDetailView> createState() => _CooperationDetailViewState();
}

class _CooperationDetailViewState extends State<CooperationDetailView> {
  bool _loading = true;
  String _error = '';
  CooperationView? _view;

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
      final view = await context.read<CommerceRepository>().cooperation(widget.id);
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
      title: '合作动作',
      fields: const [
        CreateField('note', '说明', maxLines: 2),
        CreateField('locationID', '场所 UUID，可空'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CommerceRepository>().actCooperation(
            id: widget.id,
            version: view.cooperation.version,
            action: action,
            note: values['note'] ?? '',
            locationID: values['locationID'],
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
      title: '调整合作协作人',
      fields: const [
        CreateField('userID', '用户 UUID'),
        CreateField('remove', '移除填 true，否则 false', initial: 'false'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CommerceRepository>().setCooperationMember(
            id: widget.id,
            assignmentVersion: view.cooperation.assignmentVersion,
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
      breadcrumb: '商务 / 合作 / 详情',
      title: '合作详情',
      onBack: () => context.go('/cooperations'),
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '安装', onPressed: () => _act('install')),
        AppButton(label: '培训', onPressed: () => _act('train')),
        AppButton(label: '上线', kind: AppButtonKind.primary, onPressed: () => _act('live')),
        AppButton(label: '暂停', onPressed: () => _act('pause')),
        AppButton(label: '恢复', onPressed: () => _act('resume')),
        AppButton(label: '投诉', onPressed: () => _act('complaint')),
        AppButton(label: '续约', onPressed: () => _act('renew')),
        AppButton(label: '协作人', onPressed: _member),
        AppButton(label: '终止', kind: AppButtonKind.danger, onPressed: () => _act('terminate')),
      ],
      children: [
        if (view != null)
          SectionCard(
            title: '合作',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _kv('状态', view.cooperation.state),
                _kv('上线场所', '${view.live}'),
                _kv('版本', '${view.cooperation.version}'),
              ],
            ),
          ),
      ],
    );
  }
}

class MetricListView extends StatefulWidget {
  const MetricListView({super.key});
  @override
  State<MetricListView> createState() => _MetricListViewState();
}

class _MetricListViewState extends State<MetricListView> {
  bool _loading = true;
  String _error = '';
  ListPage<MetricSource>? _data;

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
      final data = await context.read<CommerceRepository>().metricSources();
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
      title: '登记指标来源',
      fields: const [
        CreateField('orgID', '组织 UUID'),
        CreateField('lineID', '业务 UUID'),
        CreateField('system', '系统'),
        CreateField('metric', '指标'),
        CreateField('unit', '单位'),
        CreateField('permission', '授权凭据引用'),
        CreateField('expiresAt', '到期 RFC3339'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CommerceRepository>().createMetricSource(
            orgID: values['orgID'] ?? '',
            lineID: values['lineID'] ?? '',
            system: values['system'] ?? '',
            metric: values['metric'] ?? '',
            unit: values['unit'] ?? '',
            permission: values['permission'] ?? '',
            expiresAt: DateTime.tryParse(values['expiresAt'] ?? '') ??
                DateTime.now().toUtc().add(const Duration(days: 365)),
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    return CrmPage(
      breadcrumb: '商务 / 经营指标',
      title: '经营指标',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '登记来源', kind: AppButtonKind.primary, onPressed: _create),
      ],
      children: [
        SectionCard(
          child: AppTable<MetricSource>(
            rows: _data?.items ?? const [],
            rowKey: (row) => row.id,
            emptyText: '没有可见指标来源',
            pageSizes: const [],
            onRowTap: (row) => context.go('/metrics/${row.id}'),
            columns: [
              AppColumn(title: '系统', width: 140, cell: (row) => plainText(row.system)),
              AppColumn(title: '指标', width: 140, cell: (row) => plainText(row.metric)),
              AppColumn(title: '单位', width: 80, cell: (row) => plainText(row.unit)),
            ],
          ),
        ),
      ],
    );
  }
}

class MetricDetailView extends StatefulWidget {
  const MetricDetailView({super.key, required this.id});
  final String id;
  @override
  State<MetricDetailView> createState() => _MetricDetailViewState();
}

class _MetricDetailViewState extends State<MetricDetailView> {
  bool _loading = true;
  String _error = '';
  List<MetricBinding> _bindings = const [];
  List<MetricEvent> _events = const [];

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
      final repo = context.read<CommerceRepository>();
      final bindings = await repo.metricBindings(widget.id);
      final events = await repo.metricEvents(widget.id);
      if (!mounted) return;
      setState(() {
        _bindings = bindings.items;
        _events = events.items;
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

  Future<void> _bind() async {
    final values = await showCreateDialog(
      context: context,
      title: '确认映射',
      fields: const [
        CreateField('externalID', '外部标识'),
        CreateField('businessID', '主体 UUID'),
        CreateField('evidence', '依据', maxLines: 2),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CommerceRepository>().bindMetric(
            id: widget.id,
            externalID: values['externalID'] ?? '',
            businessID: values['businessID'] ?? '',
            evidence: values['evidence'] ?? '',
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _sync() async {
    final values = await showCreateDialog(
      context: context,
      title: '同步指标事件',
      fields: const [
        CreateField('eventID', '事件 ID'),
        CreateField('externalID', '外部标识'),
        CreateField('period', '期间 YYYY-MM'),
        CreateField('revision', '修订号', initial: '1'),
        CreateField('value', '值'),
        CreateField('complete', '完整填 true', initial: 'true'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      await context.read<CommerceRepository>().syncMetric(
            id: widget.id,
            eventID: values['eventID'] ?? '',
            externalID: values['externalID'] ?? '',
            period: values['period'] ?? '',
            revision: int.tryParse(values['revision'] ?? '') ?? 1,
            value: int.tryParse(values['value'] ?? '') ?? 0,
            complete: (values['complete'] ?? '') == 'true',
            occurredAt: DateTime.now().toUtc(),
          );
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  Future<void> _reconcile() async {
    final values = await showCreateDialog(
      context: context,
      title: '对账',
      fields: const [
        CreateField('period', '期间 YYYY-MM'),
        CreateField('expected', '期望条数'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final view = await context.read<CommerceRepository>().reconcileMetric(
            id: widget.id,
            period: values['period'] ?? '',
            expected: int.tryParse(values['expected'] ?? '') ?? 0,
          );
      if (!mounted) return;
      showTip(context, '对账完成：期望 ${view.expected}，实收 ${view.received}');
      await _load();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    return CrmPage(
      breadcrumb: '商务 / 经营指标 / 详情',
      title: '指标来源',
      onBack: () => context.go('/metrics'),
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '同步事件', onPressed: _sync),
        AppButton(label: '对账', onPressed: _reconcile),
        AppButton(label: '确认映射', kind: AppButtonKind.primary, onPressed: _bind),
      ],
      children: [
        SectionCard(
          title: '映射',
          child: AppTable<MetricBinding>(
            rows: _bindings,
            rowKey: (row) => row.id,
            emptyText: '暂无映射',
            pageSizes: const [],
            columns: [
              AppColumn(title: '外部标识', width: 160, cell: (row) => plainText(row.externalID)),
              AppColumn(title: '主体', width: 200, cell: (row) => plainText(row.businessID)),
            ],
          ),
        ),
        SectionCard(
          title: '事件',
          child: AppTable<MetricEvent>(
            rows: _events,
            rowKey: (row) => row.id,
            emptyText: '暂无事件',
            pageSizes: const [],
            columns: [
              AppColumn(title: '期间', width: 100, cell: (row) => plainText(row.period)),
              AppColumn(title: '状态', width: 100, cell: (row) => plainText(row.state)),
              AppColumn(title: '值', width: 80, cell: (row) => plainText('${row.value}')),
            ],
          ),
        ),
      ],
    );
  }
}

class MarketListView extends StatefulWidget {
  const MarketListView({super.key});
  @override
  State<MarketListView> createState() => _MarketListViewState();
}

class _MarketListViewState extends State<MarketListView> {
  bool _loading = true;
  String _error = '';
  ListPage<MarketSnapshot>? _data;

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
      final data = await context.read<CommerceRepository>().marketSnapshots();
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
    final orgID = context.read<SessionController>().snapshot.orgID;
    final values = await showCreateDialog(
      context: context,
      title: '生成市场快照',
      fields: [
        CreateField('orgID', '组织 UUID', initial: orgID),
        const CreateField('lineID', '业务 UUID'),
        const CreateField('region', '区域'),
        const CreateField('definition', '口径'),
        const CreateField('period', '期间 YYYY-MM'),
        const CreateField('businessID', '样本主体 UUID'),
      ],
    );
    if (values == null || !mounted) return;
    try {
      final id = await context.read<CommerceRepository>().createMarketSnapshot(
            orgID: values['orgID'] ?? '',
            lineID: values['lineID'] ?? '',
            region: values['region'] ?? '',
            definition: values['definition'] ?? '',
            period: values['period'] ?? '',
            denominatorKnown: false,
            targets: [
              {'businessID': values['businessID'] ?? ''},
            ],
          );
      if (!mounted) return;
      context.go('/market/$id');
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    return CrmPage(
      breadcrumb: '商务 / 市场快照',
      title: '市场快照',
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '生成快照', kind: AppButtonKind.primary, onPressed: _create),
      ],
      children: [
        SectionCard(
          child: AppTable<MarketSnapshot>(
            rows: _data?.items ?? const [],
            rowKey: (row) => row.id,
            emptyText: '没有可见快照',
            pageSizes: const [],
            onRowTap: (row) => context.go('/market/${row.id}'),
            columns: [
              AppColumn(title: '区域', width: 140, cell: (row) => plainText(row.region)),
              AppColumn(title: '期间', width: 100, cell: (row) => plainText(row.period)),
              AppColumn(title: '口径', width: 200, cell: (row) => plainText(row.definition)),
            ],
          ),
        ),
      ],
    );
  }
}

class MarketDetailView extends StatefulWidget {
  const MarketDetailView({super.key, required this.id});
  final String id;
  @override
  State<MarketDetailView> createState() => _MarketDetailViewState();
}

class _MarketDetailViewState extends State<MarketDetailView> {
  bool _loading = true;
  String _error = '';
  MarketView? _view;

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
      final view = await context.read<CommerceRepository>().marketSnapshot(widget.id);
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

  Future<void> _export() async {
    try {
      final csv = await context.read<CommerceRepository>().exportMarketSnapshot(widget.id);
      if (!mounted) return;
      showTip(context, csv.isEmpty ? '导出为空' : csv.split('\n').take(3).join(' / '));
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final view = _view;
    return CrmPage(
      breadcrumb: '商务 / 市场快照 / 详情',
      title: '市场快照',
      onBack: () => context.go('/market'),
      error: _error,
      onRetry: _load,
      loading: _loading,
      actions: [
        AppButton(label: '导出 CSV', kind: AppButtonKind.primary, onPressed: _export),
      ],
      children: [
        if (view != null) ...[
          SectionCard(
            title: '汇总',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _kv('样本', '${view.summary.sample}'),
                _kv('签约', '${view.summary.signed}'),
                _kv('覆盖', '${view.summary.covered}'),
                _kv('上线场所', '${view.summary.liveSites}'),
              ],
            ),
          ),
          SectionCard(
            title: '明细',
            child: AppTable<MarketRow>(
              rows: view.rows.items,
              rowKey: (row) => row.businessID,
              emptyText: '暂无明细',
              pageSizes: const [],
              onRowTap: (row) => context.go('/businesses/${row.businessID}'),
              columns: [
                AppColumn(title: '主体', width: 180, cell: (row) => plainText(row.name)),
                AppColumn(title: '线索', width: 80, cell: (row) => plainText('${row.leads}')),
                AppColumn(title: '赢单', width: 80, cell: (row) => plainText('${row.won}')),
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
