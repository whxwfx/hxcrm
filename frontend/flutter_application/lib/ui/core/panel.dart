import 'package:flutter/material.dart';

Future<void> showSidePanel(
  BuildContext context, {
  required String title,
  required Widget child,
  List<Widget> actions = const [],
}) {
  return showGeneralDialog<void>(
    context: context,
    barrierDismissible: true,
    barrierLabel: '关闭',
    barrierColor: const Color(0x66000000),
    pageBuilder: (context, animation, secondaryAnimation) {
      final screen = MediaQuery.sizeOf(context).width;
      final wide = screen > 820;
      final width = wide ? 760.0 : screen;
      return Align(
        alignment: Alignment.centerRight,
        child: Material(
          color: Colors.white,
          borderRadius: wide
              ? const BorderRadius.horizontal(left: Radius.circular(16))
              : BorderRadius.zero,
          child: SizedBox(
            width: width,
            height: double.infinity,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Padding(
                  padding: EdgeInsets.fromLTRB(wide ? 24 : 16, 12, 8, 12),
                  child: Row(
                    children: [
                      Expanded(
                        child: Text(
                          title,
                          style: const TextStyle(
                            fontSize: 16,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ),
                      ...actions,
                      IconButton(
                        onPressed: () => Navigator.pop(context),
                        icon: const Icon(Icons.close),
                      ),
                    ],
                  ),
                ),
                const Divider(height: 1),
                Expanded(
                  child: SingleChildScrollView(
                    padding: EdgeInsets.all(wide ? 24 : 16),
                    child: child,
                  ),
                ),
              ],
            ),
          ),
        ),
      );
    },
  );
}
