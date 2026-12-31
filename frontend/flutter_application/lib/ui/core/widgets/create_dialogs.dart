import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../../../data/models/api.dart';
import '../../features/session/session_controller.dart';
import '../theme.dart';
import 'app_widgets.dart';

Future<Map<String, String>?> showCreateDialog({
  required BuildContext context,
  required String title,
  required List<CreateField> fields,
}) {
  return showDialog<Map<String, String>>(
    context: context,
    builder: (context) => _CreateDialog(title: title, fields: fields),
  );
}

class CreateField {
  const CreateField(this.keyName, this.label, {this.initial = '', this.maxLines = 1});
  final String keyName;
  final String label;
  final String initial;
  final int maxLines;
}

class _CreateDialog extends StatefulWidget {
  const _CreateDialog({required this.title, required this.fields});
  final String title;
  final List<CreateField> fields;

  @override
  State<_CreateDialog> createState() => _CreateDialogState();
}

class _CreateDialogState extends State<_CreateDialog> {
  late final Map<String, TextEditingController> _controllers;

  @override
  void initState() {
    super.initState();
    final orgID = context.read<SessionController>().snapshot.orgID;
    _controllers = {
      for (final field in widget.fields)
        field.keyName: TextEditingController(
          text: field.keyName == 'orgID' && field.initial.isEmpty ? orgID : field.initial,
        ),
    };
  }

  @override
  void dispose() {
    for (final controller in _controllers.values) {
      controller.dispose();
    }
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: Text(widget.title),
      content: SizedBox(
        width: appDialogWidth(context, 420),
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              for (final field in widget.fields) ...[
                FieldBlock(
                  label: field.label,
                  child: TextField(
                    controller: _controllers[field.keyName],
                    maxLines: field.maxLines,
                    decoration: appFieldDecoration(),
                  ),
                ),
                const SizedBox(height: 12),
              ],
            ],
          ),
        ),
      ),
      actions: [
        AppButton(label: '取消', onPressed: () => Navigator.pop(context)),
        const SizedBox(width: 8),
        AppButton(
          label: '提交',
          kind: AppButtonKind.primary,
          onPressed: () {
            Navigator.pop(context, {
              for (final entry in _controllers.entries) entry.key: entry.value.text.trim(),
            });
          },
        ),
      ],
    );
  }
}

void showApiError(BuildContext context, Object error) {
  final message = error is ApiException ? error.message : error.toString();
  showTip(context, message);
}
