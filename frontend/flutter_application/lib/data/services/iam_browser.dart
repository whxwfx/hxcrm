import 'package:url_launcher/url_launcher.dart';

Future<String> openLogin(Uri login, Uri redirect, String state) async {
  if (!await launchUrl(login, webOnlyWindowName: '_self')) {
    throw StateError('无法打开 IAM');
  }
  return '';
}
