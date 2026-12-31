class ApiException implements Exception {
  ApiException({
    required this.httpStatus,
    required this.code,
    required this.message,
  });

  final int httpStatus;
  final int code;
  final String message;

  bool get isUnauthorized => httpStatus == 401 || code == 3000;
  bool get isForbidden => httpStatus == 403;
  bool get isConflict => httpStatus == 409;
  bool get isUnavailable => httpStatus == 503;

  @override
  String toString() => message;
}

class ListPage<T> {
  const ListPage({
    required this.items,
    required this.total,
    required this.page,
    required this.pageSize,
    required this.isHasMore,
    required this.isHasPrev,
  });

  final List<T> items;
  final int total;
  final int page;
  final int pageSize;
  final bool isHasMore;
  final bool isHasPrev;

  factory ListPage.fromJson(
    Map<String, dynamic> json,
    T Function(Map<String, dynamic>) parse,
  ) {
    final raw = json['items'];
    final items = <T>[];
    if (raw is List) {
      for (final item in raw) {
        if (item is Map<String, dynamic>) {
          items.add(parse(item));
        } else if (item is Map) {
          items.add(parse(Map<String, dynamic>.from(item)));
        }
      }
    }
    return ListPage<T>(
      items: items,
      total: asInt(json['total']),
      page: asInt(json['page'], fallback: 1),
      pageSize: asInt(json['pageSize'], fallback: 20),
      isHasMore: json['isHasMore'] == true,
      isHasPrev: json['isHasPrev'] == true,
    );
  }
}

Map<String, dynamic> asMap(Object? value) {
  if (value is Map<String, dynamic>) return value;
  if (value is Map) return Map<String, dynamic>.from(value);
  return <String, dynamic>{};
}

List<Map<String, dynamic>> asMapList(Object? value) {
  if (value is! List) return const [];
  return [
    for (final item in value)
      if (item is Map<String, dynamic>)
        item
      else if (item is Map)
        Map<String, dynamic>.from(item),
  ];
}

String asString(Object? value, {String fallback = ''}) {
  if (value == null) return fallback;
  return value.toString();
}

String? asStringOrNull(Object? value) {
  if (value == null) return null;
  final text = value.toString();
  return text.isEmpty ? null : text;
}

int asInt(Object? value, {int fallback = 0}) {
  if (value is int) return value;
  if (value is num) return value.toInt();
  return int.tryParse(value?.toString() ?? '') ?? fallback;
}

int? asIntOrNull(Object? value) {
  if (value == null) return null;
  if (value is int) return value;
  if (value is num) return value.toInt();
  return int.tryParse(value.toString());
}

double? asDoubleOrNull(Object? value) {
  if (value == null) return null;
  if (value is double) return value;
  if (value is num) return value.toDouble();
  return double.tryParse(value.toString());
}

bool asBool(Object? value) => value == true;

List<String> asStringList(Object? value) {
  if (value is! List) return const [];
  return [for (final item in value) item.toString()];
}

DateTime? asDateTime(Object? value) {
  if (value == null) return null;
  return DateTime.tryParse(value.toString());
}
