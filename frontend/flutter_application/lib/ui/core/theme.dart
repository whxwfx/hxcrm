import 'package:flutter/material.dart';

class AppColors {
  static const page = Color(0xFFFFFFFF);
  static const sidebar = Color(0xFFF9F9F9);
  static const fill = Color(0xFFF4F4F4);
  static const hover = Color(0xFFECECEC);
  static const text = Color(0xFF0D0D0D);
  static const secondary = Color(0xFF5D5D5D);
  static const border = Color(0xFFECECEC);
  static const line = Color(0xFFE5E5E5);
  static const primary = Color(0xFF0D0D0D);
  static const success = Color(0xFF0F7B4A);
  static const header = Color(0xFFF7F7F8);
  static const danger = Color(0xFFB42318);
}

class AppRadii {
  static const card = 16.0;
  static const control = 12.0;
  static const pill = 999.0;
}

class AppSizes {
  static const control = 40.0;
}

const appFontFamily = 'PingFang SC';
const appFontFallback = <String>[
  'Hiragino Sans GB',
  'Microsoft YaHei',
  'Noto Sans SC',
  'Noto Sans CJK SC',
  'Source Han Sans SC',
  'sans-serif',
];

ThemeData buildTheme() {
  const scheme = ColorScheme.light(
    primary: AppColors.primary,
    onPrimary: Colors.white,
    secondary: AppColors.secondary,
    surface: AppColors.page,
    onSurface: AppColors.text,
    error: AppColors.danger,
  );
  return ThemeData(
    useMaterial3: true,
    colorScheme: scheme,
    scaffoldBackgroundColor: AppColors.page,
    dividerColor: AppColors.border,
    splashFactory: InkRipple.splashFactory,
    fontFamily: appFontFamily,
    fontFamilyFallback: appFontFallback,
    textTheme: const TextTheme(
      bodyMedium: TextStyle(
        fontFamily: appFontFamily,
        fontFamilyFallback: appFontFallback,
        fontSize: 14,
        height: 1.4,
        letterSpacing: 0,
        color: AppColors.text,
      ),
      bodyLarge: TextStyle(
        fontFamily: appFontFamily,
        fontFamilyFallback: appFontFallback,
        fontSize: 16,
        height: 1.4,
        letterSpacing: 0,
        color: AppColors.text,
      ),
      titleLarge: TextStyle(
        fontFamily: appFontFamily,
        fontFamilyFallback: appFontFallback,
        fontSize: 24,
        fontWeight: FontWeight.w600,
        height: 1.3,
        letterSpacing: 0,
        color: AppColors.text,
      ),
    ),
    dialogTheme: DialogThemeData(
      backgroundColor: Colors.white,
      actionsPadding: const EdgeInsets.fromLTRB(24, 8, 24, 20),
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(AppRadii.card),
      ),
    ),
    snackBarTheme: SnackBarThemeData(
      behavior: SnackBarBehavior.floating,
      backgroundColor: AppColors.primary,
      contentTextStyle: const TextStyle(color: Colors.white, fontSize: 14),
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(AppRadii.control),
      ),
    ),
    checkboxTheme: CheckboxThemeData(
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(4)),
      side: const BorderSide(color: AppColors.line),
    ),
    popupMenuTheme: PopupMenuThemeData(
      color: Colors.white,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(AppRadii.control),
      ),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        backgroundColor: AppColors.primary,
        foregroundColor: Colors.white,
        minimumSize: const Size(0, AppSizes.control),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadii.control),
        ),
      ),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        foregroundColor: AppColors.text,
        minimumSize: const Size(0, AppSizes.control),
        side: const BorderSide(color: AppColors.line),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadii.control),
        ),
      ),
    ),
    textButtonTheme: TextButtonThemeData(
      style: TextButton.styleFrom(
        foregroundColor: AppColors.text,
        minimumSize: const Size(0, 36),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadii.control),
        ),
      ),
    ),
  );
}

void showTip(BuildContext context, String text) {
  ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
}

InputDecoration appFieldDecoration({String? hint}) {
  final border = OutlineInputBorder(
    borderRadius: BorderRadius.circular(AppRadii.control),
    borderSide: BorderSide.none,
  );
  return InputDecoration(
    hintText: hint,
    isDense: true,
    filled: true,
    fillColor: AppColors.fill,
    contentPadding: const EdgeInsets.symmetric(horizontal: 12, vertical: 11),
    hintStyle: const TextStyle(color: AppColors.secondary, fontSize: 14),
    constraints: const BoxConstraints(minHeight: AppSizes.control),
    border: border,
    enabledBorder: border,
    focusedBorder: OutlineInputBorder(
      borderRadius: BorderRadius.circular(AppRadii.control),
      borderSide: const BorderSide(color: AppColors.primary),
    ),
  );
}

String dash(String? value) {
  final text = value?.trim() ?? '';
  return text.isEmpty ? '—' : text;
}
