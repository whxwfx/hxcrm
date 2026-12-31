import 'dart:convert';
import 'dart:math';

import 'package:http/http.dart' as http;

import '../models/api.dart';

typedef TokenReader = String Function();
typedef BaseUrlReader = String Function();

class ApiClient {
  ApiClient({
    required this.baseUrl,
    required this.token,
    this.renew,
    this.generation,
    this.expired,
    http.Client? httpClient,
  }) : _http = httpClient ?? http.Client();

  final BaseUrlReader baseUrl;
  final TokenReader token;
  final Future<void> Function(int)? renew;
  final int Function()? generation;
  final void Function()? expired;
  final http.Client _http;

  Future<T> get<T>(
    String path, {
    Map<String, String>? query,
    required T Function(Object? data) parse,
  }) {
    return send('GET', path, query: query, parse: parse);
  }

  Future<T> post<T>(
    String path, {
    Object? body,
    Map<String, String>? query,
    required T Function(Object? data) parse,
  }) {
    return send('POST', path, query: query, body: body, parse: parse);
  }

  Future<T> patch<T>(
    String path, {
    Object? body,
    required T Function(Object? data) parse,
  }) {
    return send('PATCH', path, body: body, parse: parse);
  }

  Future<T> put<T>(
    String path, {
    Object? body,
    required T Function(Object? data) parse,
  }) {
    return send('PUT', path, body: body, parse: parse);
  }

  Future<String> getText(String path, {Map<String, String>? query}) async {
    final before = generation?.call() ?? 0;
    final uri = _uri(path, query);
    final headers = <String, String>{
      'Accept': 'text/csv, application/json',
      'X-CRM-Request': '1',
      'X-Request-ID': _requestId(),
    };
    final access = token().trim();
    if (access.isNotEmpty) {
      headers['Authorization'] = 'Bearer $access';
    }
    late http.Response response;
    try {
      response = await _http.get(uri, headers: headers);
    } catch (error) {
      throw ApiException(httpStatus: 0, code: 0, message: '无法连接后端：$error');
    }
    if (response.statusCode == 401 && renew != null) {
      try {
        await renew!(before);
      } on ApiException catch (e) {
        if (e.isUnauthorized) expired?.call();
        rethrow;
      } catch (_) {
        throw ApiException(httpStatus: 0, code: 0, message: 'IAM 会话刷新失败。');
      }
      return getText(path, query: query);
    }
    if (response.statusCode == 401) expired?.call();
    if (response.statusCode < 200 || response.statusCode >= 300) {
      var message = '请求失败（HTTP ${response.statusCode}）';
      try {
        final envelope = asMap(jsonDecode(response.body));
        message = asString(envelope['message'], fallback: message);
      } catch (_) {}
      throw ApiException(
        httpStatus: response.statusCode,
        code: response.statusCode,
        message: message,
      );
    }
    return response.body;
  }

  Future<T> postRaw<T>(
    String path, {
    required List<int> body,
    required String contentType,
    Map<String, String>? query,
    required T Function(Object? data) parse,
  }) {
    return send(
      'POST',
      path,
      query: query,
      rawBody: body,
      contentType: contentType,
      parse: parse,
    );
  }

  Future<T> send<T>(
    String method,
    String path, {
    Map<String, String>? query,
    Object? body,
    List<int>? rawBody,
    String? contentType,
    required T Function(Object? data) parse,
    bool retried = false,
  }) async {
    final before = generation?.call() ?? 0;
    final uri = _uri(path, query);
    final headers = <String, String>{
      'Accept': 'application/json',
      'X-CRM-Request': '1',
      'X-Request-ID': _requestId(),
    };
    final access = token().trim();
    if (access.isNotEmpty) {
      headers['Authorization'] = 'Bearer $access';
    }
    if (rawBody != null) {
      headers['Content-Type'] = contentType ?? 'application/octet-stream';
    } else if (body != null) {
      headers['Content-Type'] = 'application/json; charset=utf-8';
    }

    late http.Response response;
    try {
      final encoded = rawBody ?? (body == null ? null : jsonEncode(body));
      switch (method) {
        case 'GET':
          response = await _http.get(uri, headers: headers);
        case 'POST':
          response = await _http.post(uri, headers: headers, body: encoded);
        case 'PATCH':
          response = await _http.patch(uri, headers: headers, body: encoded);
        case 'PUT':
          response = await _http.put(uri, headers: headers, body: encoded);
        default:
          throw ApiException(
            httpStatus: 0,
            code: 0,
            message: '不支持的请求方法 $method',
          );
      }
    } on ApiException {
      rethrow;
    } catch (error) {
      throw ApiException(httpStatus: 0, code: 0, message: '无法连接后端：$error');
    }

    if (response.statusCode == 401 && renew != null && !retried) {
      try {
        await renew!(before);
      } on ApiException catch (e) {
        if (e.isUnauthorized) expired?.call();
        rethrow;
      } catch (_) {
        throw ApiException(httpStatus: 0, code: 0, message: 'IAM 会话刷新失败。');
      }
      return send(
        method,
        path,
        body: body,
        rawBody: rawBody,
        contentType: contentType,
        query: query,
        parse: parse,
        retried: true,
      );
    }
    if (response.statusCode == 401) expired?.call();

    Map<String, dynamic> envelope = {};
    if (response.body.isNotEmpty) {
      try {
        envelope = asMap(jsonDecode(response.body));
      } catch (_) {
        throw ApiException(
          httpStatus: response.statusCode,
          code: 0,
          message: '后端返回了无法解析的内容',
        );
      }
    }

    final code = asInt(envelope['code'], fallback: response.statusCode);
    final message = asString(
      envelope['message'],
      fallback: '请求失败（HTTP ${response.statusCode}）',
    );
    final ok =
        response.statusCode >= 200 &&
        response.statusCode < 300 &&
        (envelope.isEmpty || code == 200);
    if (!ok) {
      throw ApiException(
        httpStatus: response.statusCode,
        code: code,
        message: message,
      );
    }
    return parse(envelope['data']);
  }

  Uri _uri(String path, Map<String, String>? query) {
    final root = baseUrl().replaceAll(RegExp(r'/$'), '');
    final normalized = path.startsWith('/') ? path : '/$path';
    return Uri.parse(
      '$root$normalized',
    ).replace(queryParameters: query == null || query.isEmpty ? null : query);
  }

  String _requestId() {
    const chars = 'abcdefghijklmnopqrstuvwxyz0123456789';
    final rand = Random();
    return List.generate(16, (_) => chars[rand.nextInt(chars.length)]).join();
  }
}
