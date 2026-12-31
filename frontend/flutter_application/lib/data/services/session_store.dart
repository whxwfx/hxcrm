import 'package:flutter/foundation.dart';
import 'package:shared_preferences/shared_preferences.dart';

class SessionSnapshot {
  const SessionSnapshot({
    required this.baseUrl,
    required this.orgID,
    required this.userID,
    required this.darkMode,
    this.displayName = '',
    this.permissions = const [],
  });

  final String baseUrl;
  final String orgID;
  final String userID;
  final bool darkMode;
  final String displayName;
  final List<String> permissions;

  bool get isConnected => userID.isNotEmpty;
}

final defaultApiBase = kIsWeb
    ? Uri.base.origin
    : const String.fromEnvironment('API_BASE');

class SessionStore {
  Future<SessionSnapshot> load() async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.remove('crm.token');
    await prefs.remove('crm.userID');
    return SessionSnapshot(
      baseUrl: defaultApiBase,
      orgID: '',
      userID: '',
      darkMode: prefs.getBool('crm.darkMode') ?? false,
    );
  }

  Future<String> org(String user) async =>
      (await SharedPreferences.getInstance()).getString('crm.orgID.$user') ??
      '';

  Future<void> save(SessionSnapshot snapshot) async {
    final prefs = await SharedPreferences.getInstance();
    if (snapshot.isConnected) {
      await prefs.setString('crm.orgID.${snapshot.userID}', snapshot.orgID);
    }
    await prefs.setBool('crm.darkMode', snapshot.darkMode);
  }
}
