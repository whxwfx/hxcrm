import 'dart:async';
import 'dart:io';

import 'package:url_launcher/url_launcher.dart';

import '../models/api.dart';

// 回环地址需与 IAM 为此客户端登记的地址完全一致。
Future<String> openLogin(Uri login, Uri redirect, String state) async {
  final server = await HttpServer.bind(
    InternetAddress.loopbackIPv4,
    redirect.port,
  );
  final result = Completer<String>();
  try {
    server.listen((request) async {
      final params = request.uri.queryParameters;
      final ticket = params['ticket'] ?? '';
      final ok =
          request.method == 'GET' &&
          request.uri.path == redirect.path &&
          params['state'] == state &&
          ticket.isNotEmpty &&
          ticket.length <= 128 &&
          !result.isCompleted;
      request.response.headers
        ..contentType = ContentType.text
        ..set('Cache-Control', 'no-store')
        ..set('Referrer-Policy', 'no-referrer');
      request.response.statusCode = ok ? 200 : 400;
      request.response.write(ok ? '请返回 HXCRM 完成登录。' : '无效的登录回调。');
      if (ok) result.complete(ticket);
      await request.response.close();
    });
    if (!await launchUrl(login, mode: LaunchMode.externalApplication)) {
      throw ApiException(httpStatus: 0, code: 0, message: '无法打开系统浏览器。');
    }
    return await result.future.timeout(const Duration(minutes: 5));
  } finally {
    await server.close();
  }
}
