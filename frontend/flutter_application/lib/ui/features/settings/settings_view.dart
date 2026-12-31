import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../../../data/models/api.dart';
import '../../../data/repositories/crm_repository.dart';
import '../../core/theme.dart';
import '../../core/widgets/app_widgets.dart';
import '../../core/widgets/create_dialogs.dart';
import '../session/session_controller.dart';

class SettingsView extends StatefulWidget {
  const SettingsView({super.key});
  @override
  State<SettingsView> createState() => _SettingsViewState();
}

class _SettingsViewState extends State<SettingsView> {
  late final TextEditingController _orgID;
  final _frequency = TextEditingController();
  final _offset = TextEditingController();
  final _quietStart = TextEditingController();
  final _quietEnd = TextEditingController();
  String _reminderError = '';

  @override
  void initState() {
    super.initState();
    _orgID = TextEditingController(
      text: context.read<SessionController>().snapshot.orgID,
    );
    _loadReminders();
  }

  @override
  void dispose() {
    _orgID.dispose();
    _frequency.dispose();
    _offset.dispose();
    _quietStart.dispose();
    _quietEnd.dispose();
    super.dispose();
  }

  Future<void> _loadReminders() async {
    try {
      final setting = await context.read<CrmRepository>().reminderSettings();
      if (!mounted) return;
      setState(() {
        _frequency.text = setting.frequency;
        _offset.text = '${setting.offsetMinutes}';
        _quietStart.text = '${setting.quietStart}';
        _quietEnd.text = '${setting.quietEnd}';
        _reminderError = '';
      });
    } on ApiException catch (err) {
      if (!mounted) return;
      setState(() => _reminderError = err.message);
    }
  }

  Future<void> _saveReminders() async {
    try {
      await context.read<CrmRepository>().configureReminders(
            frequency: _frequency.text.trim(),
            offsetMinutes: int.tryParse(_offset.text.trim()) ?? 0,
            quietStart: int.tryParse(_quietStart.text.trim()) ?? 0,
            quietEnd: int.tryParse(_quietEnd.text.trim()) ?? 0,
          );
      if (!mounted) return;
      showTip(context, '提醒设置已保存');
      await _loadReminders();
    } catch (err) {
      if (mounted) showApiError(context, err);
    }
  }

  @override
  Widget build(BuildContext context) {
    final session = context.watch<SessionController>();
    return CrmPage(
      breadcrumb: '业务数据 / 设置',
      title: '设置',
      children: [
        SectionCard(
          title: '会话',
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              _kv(
                '用户',
                session.snapshot.displayName.isEmpty
                    ? (session.snapshot.userID.isEmpty ? '未登录' : session.snapshot.userID)
                    : session.snapshot.displayName,
              ),
              _kv('用户 ID', session.snapshot.userID.isEmpty ? '未登录' : session.snapshot.userID),
              _kv('后端', session.snapshot.baseUrl),
              _kv(
                '权限',
                session.snapshot.permissions.isEmpty
                    ? '—'
                    : session.snapshot.permissions.join('、'),
              ),
            ],
          ),
        ),
        SectionCard(
          title: '默认组织',
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              FieldBlock(
                label: '组织 UUID',
                child: TextField(
                  controller: _orgID,
                  decoration: appFieldDecoration(hint: '默认组织 UUID'),
                ),
              ),
              const SizedBox(height: 16),
              Align(
                alignment: Alignment.centerLeft,
                child: AppButton(
                  label: '保存组织',
                  kind: AppButtonKind.primary,
                  onPressed: () => session.updateOrgID(_orgID.text),
                ),
              ),
            ],
          ),
        ),
        SectionCard(
          title: '站内提醒',
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (_reminderError.isNotEmpty) ...[
                ErrorBanner(_reminderError, onRetry: _loadReminders),
                const SizedBox(height: 12),
              ],
              FieldBlock(
                label: '频率 once/hourly/daily/off',
                child: TextField(
                  controller: _frequency,
                  decoration: appFieldDecoration(hint: 'daily'),
                ),
              ),
              const SizedBox(height: 12),
              FieldBlock(
                label: '提前分钟',
                child: TextField(
                  controller: _offset,
                  decoration: appFieldDecoration(hint: '0'),
                ),
              ),
              const SizedBox(height: 12),
              FieldBlock(
                label: '免打扰开始小时',
                child: TextField(
                  controller: _quietStart,
                  decoration: appFieldDecoration(hint: '22'),
                ),
              ),
              const SizedBox(height: 12),
              FieldBlock(
                label: '免打扰结束小时',
                child: TextField(
                  controller: _quietEnd,
                  decoration: appFieldDecoration(hint: '8'),
                ),
              ),
              const SizedBox(height: 16),
              Align(
                alignment: Alignment.centerLeft,
                child: AppButton(
                  label: '保存提醒',
                  kind: AppButtonKind.primary,
                  onPressed: _saveReminders,
                ),
              ),
            ],
          ),
        ),
        SectionCard(
          child: Align(
            alignment: Alignment.centerLeft,
            child: AppButton(
              label: '退出当前会话',
              kind: AppButtonKind.danger,
              onPressed: session.disconnect,
            ),
          ),
        ),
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
