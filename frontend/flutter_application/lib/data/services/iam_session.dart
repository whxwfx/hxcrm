import 'dart:convert';
import 'dart:math';

import 'package:crypto/crypto.dart';
import 'package:flutter/foundation.dart';
import 'package:http/http.dart' as http;

import '../models/api.dart';
import 'iam_browser.dart' if (dart.library.io) 'iam_native.dart';

class IamSession {
  static const _issuer = String.fromEnvironment('IAM_LOGIN_URL');
  static const _client = String.fromEnvironment('IAM_CLIENT_ID');
  static const _application = String.fromEnvironment('IAM_APPLICATION');
  static final _redirect = Uri.parse('http://127.0.0.1:43871/callback');

  String access = '';
  String _refresh = '';
  String _user = '';
  Future<void>? _pending;
  int _generation = 0;

  int get generation => _generation;

  String _random() {
    final rng = Random.secure();
    return base64Url
        .encode(List.generate(32, (_) => rng.nextInt(256)))
        .replaceAll('=', '');
  }

  Future<void> login() async {
    if (kIsWeb) {
      await openLogin(Uri.base.resolve('/api/v1/sso/login'), _redirect, '');
      return;
    }
    final root = Uri.tryParse(_issuer);
    if (root == null ||
        root.scheme != 'https' ||
        root.host.isEmpty ||
        root.userInfo.isNotEmpty ||
        _client.isEmpty ||
        _application.isEmpty) {
      throw ApiException(
        httpStatus: 0,
        code: 0,
        message: '请配置 IAM 登录地址、应用编码与原生客户端 ID。',
      );
    }
    final state = _random();
    final verifier = _random();
    final challenge = base64Url
        .encode(sha256.convert(ascii.encode(verifier)).bytes)
        .replaceAll('=', '');
    final login = root
        .resolve('/user/sso')
        .replace(
          queryParameters: {
            'client_id': _client,
            'redirect_uri': _redirect.toString(),
            'code_challenge': challenge,
            'state': state,
          },
        );
    final ticket = await openLogin(login, _redirect, state);
    await _post('exchange', {
      'ticket': ticket,
      'codeVerifier': verifier,
      'redirectURI': _redirect.toString(),
    });
  }

  Future<void> renew(int before) async {
    if (before != _generation) return;
    if (!kIsWeb && _refresh.isEmpty) throw _expired();
    await (_pending ??= _post('refresh', {
      'refreshToken': _refresh,
    }).whenComplete(() => _pending = null));
  }

  Future<void> logout() async {
    try {
      await _pending?.catchError((_) {});
      if (kIsWeb || _refresh.isNotEmpty) {
        await _post('logout', {'refreshToken': _refresh, 'scope': 'client'});
      }
    } finally {
      clear();
    }
  }

  void clear() {
    _generation++;
    access = _refresh = _user = '';
  }

  ApiException _expired() =>
      ApiException(httpStatus: 401, code: 401, message: '会话已结束，请重新登录。');

  Future<void> _post(String action, Map<String, String> input) async {
    final base = kIsWeb ? Uri.base : Uri.parse(_issuer);
    final request = http.Request('POST', base.resolve('/api/v1/sso/$action'))
      ..followRedirects = false
      ..headers['Content-Type'] = 'application/json'
      ..headers['X-CRM-Request'] = '1'
      ..body = jsonEncode(kIsWeb ? {} : {'clientID': _client, ...input});
    final result = await request
        .send()
        .then(http.Response.fromStream)
        .timeout(const Duration(seconds: 15));
    if (result.statusCode == 401) throw _expired();
    if (result.statusCode != 200) {
      throw ApiException(
        httpStatus: result.statusCode,
        code: 0,
        message: 'IAM 会话操作失败，请稍后重试。',
      );
    }
    final body = asMap(jsonDecode(result.body));
    if (body['code'] != 200) throw _expired();
    if (!kIsWeb && action != 'logout') {
      final data = asMap(body['data']);
      final next = asString(data['accessToken']);
      final refresh = asString(data['refreshToken']);
      final user = asString(data['userID']);
      if (data['application'] != _application ||
          next.isEmpty ||
          refresh.isEmpty ||
          user.isEmpty ||
          (_user.isNotEmpty && user != _user)) {
        throw _expired();
      }
      access = next;
      _refresh = refresh;
      _user = user;
    }
    _generation++;
  }
}
