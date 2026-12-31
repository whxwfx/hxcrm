import 'package:flutter/material.dart';

import '../theme.dart';
import 'app_widgets.dart';

class AppSelectShell extends StatelessWidget {
  const AppSelectShell({
    super.key,
    required this.label,
    required this.onTap,
    this.muted = false,
    this.onClear,
    this.trailing = Icons.keyboard_arrow_down,
    this.width,
  });

  final String label;
  final VoidCallback onTap;
  final bool muted;
  final VoidCallback? onClear;
  final IconData trailing;
  final double? width;

  @override
  Widget build(BuildContext context) {
    final radius = BorderRadius.circular(AppRadii.control);
    return SizedBox(
      width: width,
      height: AppSizes.control,
      child: Material(
        color: AppColors.fill,
        borderRadius: radius,
        child: InkWell(
          onTap: onTap,
          borderRadius: radius,
          child: Padding(
            padding: EdgeInsets.only(left: 12, right: onClear == null ? 10 : 4),
            child: Row(
              children: [
                Expanded(
                  child: Text(
                    label,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(
                      fontSize: 14,
                      color: muted ? AppColors.secondary : AppColors.text,
                    ),
                  ),
                ),
                if (onClear != null)
                  InkWell(
                    onTap: onClear,
                    borderRadius: BorderRadius.circular(AppRadii.pill),
                    child: const SizedBox(
                      width: 28,
                      height: 28,
                      child: Icon(
                        Icons.close,
                        size: 16,
                        color: AppColors.secondary,
                      ),
                    ),
                  )
                else
                  Icon(trailing, size: 18, color: AppColors.secondary),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class AppSelect extends StatelessWidget {
  const AppSelect({
    super.key,
    required this.value,
    required this.hint,
    required this.options,
    required this.onChanged,
    this.width,
    this.clearable = true,
  });

  final String value;
  final String hint;
  final List<SegmentOption<String>> options;
  final ValueChanged<String> onChanged;
  final double? width;
  final bool clearable;

  @override
  Widget build(BuildContext context) {
    final match = options.where((item) => item.value == value);
    final label = value.isEmpty || match.isEmpty ? hint : match.first.label;
    final muted = value.isEmpty || match.isEmpty;
    return AppSelectShell(
      width: width,
      label: label,
      muted: muted,
      onClear: clearable && value.isNotEmpty ? () => onChanged('') : null,
      onTap: () async {
        final picked = await showDialog<String>(
          context: context,
          builder: (context) =>
              _SearchSelectDialog(hint: hint, options: options, value: value),
        );
        if (picked != null) {
          onChanged(picked);
        }
      },
    );
  }
}

class _SearchSelectDialog extends StatefulWidget {
  const _SearchSelectDialog({
    required this.hint,
    required this.options,
    required this.value,
  });

  final String hint;
  final List<SegmentOption<String>> options;
  final String value;

  @override
  State<_SearchSelectDialog> createState() => _SearchSelectDialogState();
}

class _SearchSelectDialogState extends State<_SearchSelectDialog> {
  String _query = '';

  @override
  Widget build(BuildContext context) {
    final query = _query.trim().toLowerCase();
    final rows = [
      for (final option in widget.options)
        if (query.isEmpty || option.label.toLowerCase().contains(query)) option,
    ];
    return AlertDialog(
      title: Text(widget.hint),
      content: SizedBox(
        width: appDialogWidth(context, 360),
        height: 360,
        child: Column(
          children: [
            TextField(
              autofocus: true,
              decoration: appFieldDecoration(hint: '搜索'),
              onChanged: (value) => setState(() => _query = value),
            ),
            const SizedBox(height: 8),
            Expanded(
              child: ListView(
                children: [
                  for (final option in rows)
                    ListTile(
                      dense: true,
                      selected: option.value == widget.value,
                      title: Text(option.label),
                      onTap: () => Navigator.pop(context, option.value),
                    ),
                ],
              ),
            ),
          ],
        ),
      ),
      actions: [
        AppButton(
          label: '取消',
          onPressed: () => Navigator.pop(context),
        ),
      ],
    );
  }
}
