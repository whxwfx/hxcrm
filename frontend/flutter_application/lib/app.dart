import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import 'data/repositories/assistant_repository.dart';
import 'data/repositories/commerce_repository.dart';
import 'data/repositories/crm_repository.dart';
import 'data/repositories/intelligence_repository.dart';
import 'data/repositories/pilot_repository.dart';
import 'data/services/api_client.dart';
import 'data/services/session_store.dart';
import 'ui/core/theme.dart';
import 'ui/features/assistant/assistant_view.dart';
import 'ui/features/automation/automation_views.dart';
import 'ui/features/commerce/commerce_views.dart';
import 'ui/features/communication/communication_views.dart';
import 'ui/features/directory/directory_views.dart';
import 'ui/features/home/home_view.dart';
import 'ui/features/imports/import_views.dart';
import 'ui/features/intelligence/intelligence_views.dart';
import 'ui/features/people/people_views.dart';
import 'ui/features/relations/relation_views.dart';
import 'ui/features/responsibilities/responsibility_views.dart';
import 'ui/features/sales/sales_views.dart';
import 'ui/features/session/connect_view.dart';
import 'ui/features/session/session_controller.dart';
import 'ui/features/settings/settings_view.dart';
import 'ui/features/shell/app_shell.dart';

class HxCrmApp extends StatefulWidget {
  const HxCrmApp({super.key, this.session, this.repository});

  final SessionController? session;
  final CrmRepository? repository;

  @override
  State<HxCrmApp> createState() => _HxCrmAppState();
}

class _HxCrmAppState extends State<HxCrmApp> {
  late final SessionController _session;
  late final CrmRepository _repository;
  late final CommerceRepository _commerce;
  late final IntelligenceRepository _intelligence;
  late final AssistantRepository _assistant;
  late final PilotRepository _pilot;
  late final GoRouter _router;
  late final bool _ownsSession;

  @override
  void initState() {
    super.initState();
    _ownsSession = widget.session == null;
    if (widget.session != null) {
      _session = widget.session!;
      final api = ApiClient(baseUrl: () => '', token: () => '');
      _repository = widget.repository ?? CrmRepository(api);
      _commerce = CommerceRepository(api);
      _intelligence = IntelligenceRepository(api);
      _assistant = AssistantRepository(api);
      _pilot = PilotRepository(api);
    } else {
      late final SessionController session;
      final api = ApiClient(
        baseUrl: () => session.snapshot.baseUrl,
        token: () => session.iam.access,
        generation: () => session.iam.generation,
        renew: (before) => session.iam.renew(before),
        expired: () => session.expired(),
      );
      final repository = CrmRepository(api);
      session = SessionController(
        store: SessionStore(),
        repositoryOf: () => repository,
      );
      _session = session;
      _repository = widget.repository ?? repository;
      _commerce = CommerceRepository(api);
      _intelligence = IntelligenceRepository(api);
      _assistant = AssistantRepository(api);
      _pilot = PilotRepository(api);
      _session.restore();
    }

    _router = GoRouter(
      initialLocation: '/',
      refreshListenable: _session,
      redirect: (context, state) {
        if (!_session.ready) return null;
        final loggingIn = state.matchedLocation == '/connect';
        if (!_session.isConnected) return loggingIn ? null : '/connect';
        if (loggingIn) return '/';
        return null;
      },
      routes: [
        GoRoute(path: '/connect', builder: (context, state) => const ConnectView()),
        ShellRoute(
          builder: (context, state, child) => AppShell(child: child),
          routes: [
            GoRoute(path: '/', builder: (context, state) => const HomeView()),
            GoRoute(path: '/businesses', builder: (context, state) => const BusinessListView()),
            GoRoute(
              path: '/businesses/:id',
              builder: (context, state) =>
                  BusinessDetailView(id: state.pathParameters['id']!),
            ),
            GoRoute(path: '/locations', builder: (context, state) => const LocationListView()),
            GoRoute(
              path: '/locations/:id',
              builder: (context, state) =>
                  LocationDetailView(id: state.pathParameters['id']!),
            ),
            GoRoute(path: '/people', builder: (context, state) => const PeopleListView()),
            GoRoute(
              path: '/people/:id',
              builder: (context, state) =>
                  PersonDetailView(id: state.pathParameters['id']!),
            ),
            GoRoute(path: '/brands', builder: (context, state) => const BrandListView()),
            GoRoute(
              path: '/brands/:id',
              builder: (context, state) =>
                  BrandDetailView(id: state.pathParameters['id']!),
            ),
            GoRoute(path: '/relations', builder: (context, state) => const RelationListView()),
            GoRoute(
              path: '/relations/:id',
              builder: (context, state) =>
                  RelationDetailView(id: state.pathParameters['id']!),
            ),
            GoRoute(path: '/paths', builder: (context, state) => const PathQueryView()),
            GoRoute(path: '/imports', builder: (context, state) => const ImportListView()),
            GoRoute(
              path: '/imports/:id',
              builder: (context, state) =>
                  ImportDetailView(id: state.pathParameters['id']!),
            ),
            GoRoute(
              path: '/responsibilities',
              builder: (context, state) => const ResponsibilityListView(),
            ),
            GoRoute(path: '/sales-lines', builder: (context, state) => const SalesLineListView()),
            GoRoute(path: '/leads', builder: (context, state) => const LeadListView()),
            GoRoute(
              path: '/leads/:id',
              builder: (context, state) => LeadDetailView(id: state.pathParameters['id']!),
            ),
            GoRoute(path: '/opportunities', builder: (context, state) => const OpportunityListView()),
            GoRoute(
              path: '/opportunities/:id',
              builder: (context, state) =>
                  OpportunityDetailView(id: state.pathParameters['id']!),
            ),
            GoRoute(path: '/customers', builder: (context, state) => const CustomerListView()),
            GoRoute(
              path: '/customers/:id',
              builder: (context, state) =>
                  CustomerDetailView(id: state.pathParameters['id']!),
            ),
            GoRoute(path: '/activities', builder: (context, state) => const ActivityListView()),
            GoRoute(
              path: '/activities/:id',
              builder: (context, state) =>
                  ActivityDetailView(id: state.pathParameters['id']!),
            ),
            GoRoute(path: '/actions', builder: (context, state) => const ActionListView()),
            GoRoute(
              path: '/actions/:id',
              builder: (context, state) => ActionDetailView(id: state.pathParameters['id']!),
            ),
            GoRoute(path: '/inbox', builder: (context, state) => const InboxView()),
            GoRoute(path: '/products', builder: (context, state) => const ProductListView()),
            GoRoute(path: '/quotes', builder: (context, state) => const QuoteListView()),
            GoRoute(
              path: '/quotes/:id',
              builder: (context, state) => QuoteDetailView(id: state.pathParameters['id']!),
            ),
            GoRoute(path: '/contracts', builder: (context, state) => const ContractListView()),
            GoRoute(
              path: '/contracts/:id',
              builder: (context, state) =>
                  ContractDetailView(id: state.pathParameters['id']!),
            ),
            GoRoute(path: '/cooperations', builder: (context, state) => const CooperationListView()),
            GoRoute(
              path: '/cooperations/:id',
              builder: (context, state) =>
                  CooperationDetailView(id: state.pathParameters['id']!),
            ),
            GoRoute(path: '/metrics', builder: (context, state) => const MetricListView()),
            GoRoute(
              path: '/metrics/:id',
              builder: (context, state) => MetricDetailView(id: state.pathParameters['id']!),
            ),
            GoRoute(path: '/market', builder: (context, state) => const MarketListView()),
            GoRoute(
              path: '/market/:id',
              builder: (context, state) => MarketDetailView(id: state.pathParameters['id']!),
            ),
            GoRoute(path: '/intelligence', builder: (context, state) => const IntelSourceListView()),
            GoRoute(
              path: '/intelligence/events',
              builder: (context, state) => const IntelEventListView(),
            ),
            GoRoute(
              path: '/intelligence/events/:id',
              builder: (context, state) =>
                  IntelEventDetailView(id: state.pathParameters['id']!),
            ),
            GoRoute(
              path: '/intelligence/notices',
              builder: (context, state) => const IntelNoticeListView(),
            ),
            GoRoute(path: '/assistant', builder: (context, state) => const AssistantView()),
            GoRoute(path: '/communication', builder: (context, state) => const CommunicationListView()),
            GoRoute(
              path: '/communication/:id',
              builder: (context, state) =>
                  CommunicationDetailView(id: state.pathParameters['id']!),
            ),
            GoRoute(path: '/automation', builder: (context, state) => const AutomationView()),
            GoRoute(path: '/settings', builder: (context, state) => const SettingsView()),
          ],
        ),
      ],
    );
  }

  @override
  void dispose() {
    _router.dispose();
    if (_ownsSession) _session.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return MultiProvider(
      providers: [
        ChangeNotifierProvider.value(value: _session),
        Provider.value(value: _repository),
        Provider.value(value: _commerce),
        Provider.value(value: _intelligence),
        Provider.value(value: _assistant),
        Provider.value(value: _pilot),
      ],
      child: AnimatedBuilder(
        animation: _session,
        builder: (context, _) {
          if (!_session.ready && _ownsSession) {
            return MaterialApp(
              debugShowCheckedModeBanner: false,
              theme: buildTheme(),
              home: const Scaffold(body: Center(child: CircularProgressIndicator())),
            );
          }
          return MaterialApp.router(
            title: 'HXCRM',
            debugShowCheckedModeBanner: false,
            theme: buildTheme(),
            themeMode: ThemeMode.light,
            routerConfig: _router,
          );
        },
      ),
    );
  }
}
