import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:flutter_application/app.dart';
import 'package:flutter_application/data/models/api.dart';
import 'package:flutter_application/data/models/crm.dart';
import 'package:flutter_application/data/models/sales.dart';
import 'package:flutter_application/data/repositories/crm_repository.dart';
import 'package:flutter_application/data/services/api_client.dart';
import 'package:flutter_application/data/services/session_store.dart';
import 'package:flutter_application/ui/features/session/session_controller.dart';

class _FakeRepo extends CrmRepository {
  _FakeRepo()
      : super(ApiClient(baseUrl: () => 'http://127.0.0.1', token: () => 'token'));

  @override
  Future<CurrentUser> me() async => const CurrentUser(userID: 'user-1');

  @override
  Future<List<SearchHit>> searchAll(String keyword) async => [
        SearchHit(
          kind: '主体',
          id: 'b1',
          title: '康宁药店',
          subtitle: '长沙',
          route: '/businesses/b1',
        ),
      ];

  @override
  Future<ListPage<Business>> businesses({
    String search = '',
    int page = 1,
    int pageSize = 20,
  }) async {
    return const ListPage(
      items: [
        Business(
          id: 'b1',
          orgID: 'org',
          ownerID: 'user-1',
          name: '康宁药店',
          createdAt: null,
          code: 'HN001',
          address: '长沙',
          phone: '',
          status: 'active',
          version: 1,
        ),
      ],
      total: 1,
      page: 1,
      pageSize: 20,
      isHasMore: false,
      isHasPrev: false,
    );
  }

  @override
  Future<ListPage<Person>> people({
    String search = '',
    int page = 1,
    int pageSize = 20,
  }) async {
    return const ListPage(
      items: [],
      total: 0,
      page: 1,
      pageSize: 20,
      isHasMore: false,
      isHasPrev: false,
    );
  }

  @override
  Future<ListPage<Relation>> relations({
    int page = 1,
    int pageSize = 20,
    String? nodeType,
    String? nodeID,
    String? kind,
    String? state,
  }) async {
    return const ListPage(
      items: [],
      total: 0,
      page: 1,
      pageSize: 20,
      isHasMore: false,
      isHasPrev: false,
    );
  }

  @override
  Future<WorkbenchView> workbench({int page = 1, int pageSize = 20}) async {
    return const WorkbenchView(
      tasks: ListPage(
        items: [],
        total: 0,
        page: 1,
        pageSize: 20,
        isHasMore: false,
        isHasPrev: false,
      ),
      overdue: 0,
      today: 0,
      open: 0,
      unread: 0,
    );
  }

  @override
  Future<ListPage<Responsibility>> responsibilities({
    String? ownerID,
    String? status,
    int page = 1,
  }) async {
    return const ListPage(
      items: [],
      total: 0,
      page: 1,
      pageSize: 20,
      isHasMore: false,
      isHasPrev: false,
    );
  }
}

SessionController _session({required bool connected}) {
  late final SessionController session;
  session = SessionController(
    store: SessionStore(),
    repositoryOf: () => _FakeRepo(),
  );
  session.ready = true;
  session.snapshot = SessionSnapshot(
    baseUrl: 'http://127.0.0.1:8080',
    orgID: 'org',
    userID: connected ? 'user-1' : '',
    darkMode: false,
  );
  return session;
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  SharedPreferences.setMockInitialValues({});

  test('ListPage 读取统一分页字段', () {
    final page = ListPage.fromJson(
      {
        'items': [
          {'id': '1', 'name': '示例', 'orgID': 'o', 'ownerID': 'u', 'createdAt': '2026-01-01T00:00:00Z'},
        ],
        'total': 1,
        'page': 1,
        'pageSize': 20,
        'isHasMore': false,
        'isHasPrev': false,
      },
      Brand.fromJson,
    );
    expect(page.items.single.name, '示例');
    expect(page.isHasMore, isFalse);
  });

  testWidgets('未接入时显示登录页', (tester) async {
    await tester.pumpWidget(HxCrmApp(session: _session(connected: false), repository: _FakeRepo()));
    await tester.pumpAndSettle();
    expect(find.text('欢迎回来'), findsOneWidget);
    expect(find.text('使用 IAM 登录'), findsOneWidget);
  });

  testWidgets('接入后展示工作台并可检索', (tester) async {
    tester.view.physicalSize = const Size(1280, 800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.resetPhysicalSize);

    await tester.pumpWidget(HxCrmApp(session: _session(connected: true), repository: _FakeRepo()));
    await tester.pumpAndSettle();

    expect(find.text('工作台'), findsWidgets);
    expect(find.text('商业主体'), findsWidgets);
    expect(find.text('业务数据 / 工作台'), findsOneWidget);

    await tester.enterText(find.byType(TextField), '康宁');
    await tester.tap(find.text('查询'));
    await tester.pumpAndSettle();

    expect(find.text('康宁药店'), findsOneWidget);

    await tester.tap(find.text('商业主体').first);
    await tester.pumpAndSettle();
    expect(find.text('业务数据 / 商业主体'), findsOneWidget);
    expect(find.text('登记主体'), findsOneWidget);
    expect(find.text('康宁药店'), findsOneWidget);
    expect(find.text('HN001'), findsOneWidget);
  });
}
