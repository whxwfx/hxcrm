import 'package:flutter/foundation.dart';

import '../../../data/models/api.dart';
import '../../../data/repositories/crm_repository.dart';
import '../../../data/services/iam_session.dart';
import '../../../data/services/session_store.dart';

class SessionController extends ChangeNotifier {
  SessionController({required this._store, required this.repositoryOf});

  final SessionStore _store;
  final CrmRepository Function() repositoryOf;
  final iam = IamSession();
  bool ready = false;
  bool connecting = false;
  String? error;
  SessionSnapshot snapshot = SessionSnapshot(
    baseUrl: defaultApiBase,
    orgID: '',
    userID: '',
    darkMode: false,
  );

  bool get isConnected => snapshot.isConnected;
  bool get darkMode => snapshot.darkMode;

  Future<void> restore() async {
    try {
      snapshot = await _store.load();
      if (kIsWeb) await _identify();
    } on ApiException catch (e) {
      if (!e.isUnauthorized) error = e.message;
    } catch (_) {
      error = '无法恢复登录。';
    } finally {
      ready = true;
      notifyListeners();
    }
  }

  Future<void> _identify() async {
    final me = await repositoryOf().me();
    if (me.userID.isEmpty) throw const FormatException();
    var orgID = await _store.org(me.userID);
    if (orgID.isEmpty) {
      try {
        final page = await repositoryOf().businesses(pageSize: 1);
        if (page.items.isNotEmpty) orgID = page.items.first.orgID;
      } on ApiException {
        orgID = '';
      }
    }
    snapshot = SessionSnapshot(
      baseUrl: defaultApiBase,
      orgID: orgID,
      userID: me.userID,
      displayName: me.displayName,
      permissions: me.permissions,
      darkMode: darkMode,
    );
    if (orgID.isNotEmpty) await _store.save(snapshot);
  }

  Future<void> connect() async {
    if (connecting) return;
    connecting = true;
    error = null;
    notifyListeners();
    try {
      if (!kIsWeb &&
          (Uri.tryParse(defaultApiBase)?.scheme != 'https' ||
              Uri.parse(defaultApiBase).host.isEmpty)) {
        throw ApiException(
          httpStatus: 0,
          code: 0,
          message: '请配置 HTTPS 的 CRM 后端地址。',
        );
      }
      await iam.login();
      if (!kIsWeb) await _identify();
    } catch (e) {
      iam.clear();
      error = e is ApiException ? e.message : '登录未完成，请重试。';
    } finally {
      connecting = false;
      notifyListeners();
    }
  }

  Future<void> updateOrgID(String orgID) => _update(orgID.trim(), darkMode);
  Future<void> setDarkMode(bool value) => _update(snapshot.orgID, value);
  Future<void> _update(String org, bool dark) async {
    snapshot = SessionSnapshot(
      baseUrl: snapshot.baseUrl,
      orgID: org,
      userID: snapshot.userID,
      displayName: snapshot.displayName,
      permissions: snapshot.permissions,
      darkMode: dark,
    );
    await _store.save(snapshot);
    notifyListeners();
  }

  void expired() {
    iam.clear();
    snapshot = SessionSnapshot(
      baseUrl: defaultApiBase,
      orgID: '',
      userID: '',
      darkMode: darkMode,
    );
    notifyListeners();
  }

  Future<void> disconnect() async {
    error = null;
    try {
      await iam.logout();
    } catch (e) {
      if (e is! ApiException || !e.isUnauthorized) {
        error = '无法确认 IAM 已退出，请在身份中心检查当前会话。';
      }
    } finally {
      expired();
    }
  }
}
