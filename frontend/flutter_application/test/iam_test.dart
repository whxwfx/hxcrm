import 'package:flutter_application/data/models/api.dart';
import 'package:flutter_application/data/services/api_client.dart';
import 'package:flutter_application/data/services/session_store.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  test('401 轮换后仅用新令牌重试一次', () async {
    var token = 'first';
    var count = 0;
    var refreshed = 0;
    final api = ApiClient(
      baseUrl: () => 'https://crm.test',
      token: () => token,
      renew: (_) async {
        refreshed++;
        token = 'second';
      },
      httpClient: MockClient((r) async {
        count++;
        expect(r.headers['X-CRM-Request'], '1');
        expect(
          r.headers['Authorization'],
          count == 1 ? 'Bearer first' : 'Bearer second',
        );
        return count == 1
            ? http.Response('{}', 401)
            : http.Response('{"code":200,"data":"ok"}', 200);
      }),
    );
    expect(await api.get('/api/v1/crm/me', parse: (v) => v), 'ok');
    expect(count, 2);
    expect(refreshed, 1);
  });
  for (final status in [401, 403, 503]) {
    test('鉴权失败 $status 不循环刷新或重复写入', () async {
      int calls = 0, expired = 0;
      final api = ApiClient(
        baseUrl: () => 'https://crm.test',
        token: () => '',
        renew: (_) async {},
        expired: () {
          expired++;
        },
        httpClient: MockClient((r) async {
          calls++;
          return http.Response('{}', status);
        }),
      );
      await expectLater(
        api.post('/api/v1/crm/businesses', parse: (v) => v),
        throwsA(isA<ApiException>()),
      );
      expect(calls, status == 401 ? 2 : 1);
      expect(expired, status == 401 ? 1 : 0);
    });
  }
  test('不恢复旧登录凭据，组织选择按用户隔离', () async {
    SharedPreferences.setMockInitialValues({
      'crm.token': 'obsolete',
      'crm.userID': 'old',
    });
    final store = SessionStore();
    expect((await store.load()).isConnected, isFalse);
    expect(
      (await SharedPreferences.getInstance()).containsKey('crm.token'),
      isFalse,
    );
    await store.save(
      const SessionSnapshot(
        baseUrl: '',
        orgID: 'org',
        userID: 'new',
        darkMode: false,
      ),
    );
    expect(await store.org('new'), 'org');
    expect(await store.org('old'), '');
  });
}
