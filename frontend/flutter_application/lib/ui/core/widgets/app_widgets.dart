import 'package:flutter/material.dart';

import '../theme.dart';

class SegmentOption<T> {
  const SegmentOption(this.value, this.label);
  final T value;
  final String label;
}

enum AppButtonKind { normal, primary, link, danger }

class AppButton extends StatelessWidget {
  const AppButton({
    super.key,
    required this.label,
    required this.onPressed,
    this.kind = AppButtonKind.normal,
  });

  final String label;
  final VoidCallback? onPressed;
  final AppButtonKind kind;

  @override
  Widget build(BuildContext context) {
    final enabled = onPressed != null;
    final Color foreground;
    final Color background;
    final Border? border;
    switch (kind) {
      case AppButtonKind.primary:
        foreground = Colors.white;
        background = enabled ? AppColors.primary : const Color(0xFFBDBDBD);
        border = null;
      case AppButtonKind.danger:
        foreground = enabled ? AppColors.danger : AppColors.secondary;
        background = enabled ? const Color(0xFFFFF5F4) : AppColors.fill;
        border = Border.all(
          color: enabled ? const Color(0xFFF0C7C2) : AppColors.line,
        );
      case AppButtonKind.link:
        foreground = enabled ? AppColors.text : AppColors.secondary;
        background = Colors.transparent;
        border = null;
      case AppButtonKind.normal:
        foreground = enabled ? AppColors.text : AppColors.secondary;
        background = enabled ? Colors.white : const Color(0xFFF7F7F7);
        border = Border.all(color: enabled ? AppColors.line : AppColors.border);
    }
    final radius = BorderRadius.circular(AppRadii.control);
    return Material(
      color: background,
      borderRadius: radius,
      child: InkWell(
        onTap: onPressed,
        borderRadius: radius,
        child: Container(
          height: kind == AppButtonKind.link ? 32 : AppSizes.control,
          padding: EdgeInsets.symmetric(
            horizontal: kind == AppButtonKind.link ? 6 : 14,
          ),
          decoration: BoxDecoration(borderRadius: radius, border: border),
          child: Center(
            widthFactor: 1,
            child: Text(
              label,
              style: TextStyle(
                fontSize: 14,
                fontWeight: FontWeight.w500,
                color: foreground,
              ),
            ),
          ),
        ),
      ),
    );
  }
}

const appFilterLabelExtent = 28.0;

int appFilterColumns(double width, {int maxColumns = 4}) {
  if (width >= 880) {
    return maxColumns;
  }
  if (width >= 560) {
    return 2;
  }
  return 1;
}

double appDialogWidth(BuildContext context, double preferred) {
  final screen = MediaQuery.sizeOf(context).width;
  final available = screen - 48;
  if (available < 280) {
    return screen - 24;
  }
  return available < preferred ? available : preferred;
}

EdgeInsets appPagePadding(double width) {
  if (width < 720) {
    return const EdgeInsets.fromLTRB(16, 16, 16, 28);
  }
  return const EdgeInsets.fromLTRB(32, 28, 32, 40);
}

Widget appFilterGrid(
  List<Widget> children, {
  int maxColumns = 4,
  int? columns,
  double spacing = 12,
}) {
  return LayoutBuilder(
    builder: (context, constraints) {
      final count =
          columns ??
          appFilterColumns(constraints.maxWidth, maxColumns: maxColumns);
      final width = (constraints.maxWidth - (count - 1) * spacing) / count;
      return Wrap(
        spacing: spacing,
        runSpacing: spacing,
        children: [
          for (final child in children) SizedBox(width: width, child: child),
        ],
      );
    },
  );
}

class AppFilterBar extends StatelessWidget {
  const AppFilterBar({
    super.key,
    required this.fields,
    this.actions = const [],
    this.maxColumns = 4,
  });

  final List<Widget> fields;
  final List<Widget> actions;
  final int maxColumns;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final columns = appFilterColumns(
          constraints.maxWidth,
          maxColumns: maxColumns,
        );
        final grid = appFilterGrid(
          fields,
          maxColumns: maxColumns,
          columns: columns,
        );
        if (actions.isEmpty) {
          return grid;
        }
        final buttons = Wrap(
          spacing: 8,
          runSpacing: 8,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: actions,
        );
        if (constraints.maxWidth < 640) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [grid, const SizedBox(height: 12), buttons],
          );
        }
        return Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(child: grid),
            const SizedBox(width: 16),
            Padding(
              padding: const EdgeInsets.only(top: appFilterLabelExtent),
              child: buttons,
            ),
          ],
        );
      },
    );
  }
}

class AppToolbar extends StatelessWidget {
  const AppToolbar({super.key, this.start = const [], this.end = const []});

  final List<Widget> start;
  final List<Widget> end;

  @override
  Widget build(BuildContext context) {
    final startGroup = Wrap(
      spacing: 8,
      runSpacing: 8,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: start,
    );
    final endGroup = Wrap(
      spacing: 8,
      runSpacing: 8,
      alignment: WrapAlignment.end,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: end,
    );
    return LayoutBuilder(
      builder: (context, constraints) {
        if (end.isEmpty || constraints.maxWidth < 720) {
          return Wrap(
            spacing: 8,
            runSpacing: 8,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [...start, ...end],
          );
        }
        return Row(
          crossAxisAlignment: CrossAxisAlignment.center,
          children: [
            Expanded(child: startGroup),
            const SizedBox(width: 16),
            endGroup,
          ],
        );
      },
    );
  }
}

class AppButtonGroup extends StatelessWidget {
  const AppButtonGroup({super.key, required this.children});

  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    return Wrap(
      spacing: 4,
      runSpacing: 4,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: children,
    );
  }
}

class StatValue extends StatelessWidget {
  const StatValue({
    super.key,
    required this.title,
    required this.value,
  });

  final String title;
  final num value;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          title,
          style: const TextStyle(fontSize: 14, color: AppColors.secondary),
        ),
        const SizedBox(height: 4),
        Text(
          '$value',
          style: const TextStyle(
            fontSize: 24,
            fontWeight: FontWeight.w500,
            color: AppColors.text,
          ),
        ),
      ],
    );
  }
}

class SectionCard extends StatelessWidget {
  const SectionCard({super.key, this.title, this.extra, required this.child});

  final String? title;
  final Widget? extra;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(24),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(AppRadii.card),
        border: Border.all(color: AppColors.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (title != null) ...[
            Row(
              children: [
                Expanded(
                  child: Text(
                    title!,
                    style: const TextStyle(
                      fontSize: 16,
                      fontWeight: FontWeight.w500,
                      color: AppColors.text,
                    ),
                  ),
                ),
                ?extra,
              ],
            ),
            const SizedBox(height: 16),
          ],
          child,
        ],
      ),
    );
  }
}

class ErrorBanner extends StatelessWidget {
  const ErrorBanner(this.message, {super.key, this.onRetry});

  final String message;
  final VoidCallback? onRetry;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
      decoration: BoxDecoration(
        color: const Color(0xFFFFF2F0),
        borderRadius: BorderRadius.circular(AppRadii.control),
        border: Border.all(color: const Color(0xFFFFD0CC)),
      ),
      child: Row(
        children: [
          Expanded(
            child: Text(
              message,
              style: const TextStyle(color: Color(0xFFCF1322), fontSize: 14),
            ),
          ),
          if (onRetry != null)
            AppButton(label: '重试', kind: AppButtonKind.link, onPressed: onRetry),
        ],
      ),
    );
  }
}

class CrmPage extends StatelessWidget {
  const CrmPage({
    super.key,
    required this.breadcrumb,
    required this.title,
    required this.children,
    this.onBack,
    this.actions = const [],
    this.error = '',
    this.onRetry,
    this.loading = false,
  });

  final String breadcrumb;
  final String title;
  final List<Widget> children;
  final VoidCallback? onBack;
  final List<Widget> actions;
  final String error;
  final VoidCallback? onRetry;
  final bool loading;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final narrow = constraints.maxWidth < 720;
        final titleRow = Row(
          crossAxisAlignment: CrossAxisAlignment.center,
          children: [
            if (onBack != null)
              IconButton(
                onPressed: onBack,
                visualDensity: VisualDensity.compact,
                icon: const Icon(
                  Icons.arrow_back,
                  size: 18,
                  color: AppColors.text,
                ),
              ),
            Expanded(
              child: Text(
                title,
                style: TextStyle(
                  fontSize: narrow ? 22 : 28,
                  fontWeight: FontWeight.w600,
                  color: AppColors.text,
                  height: 1.2,
                ),
              ),
            ),
            if (!narrow && actions.isNotEmpty) ...[
              const SizedBox(width: 16),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                alignment: WrapAlignment.end,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: actions,
              ),
            ],
          ],
        );
        return SingleChildScrollView(
          padding: appPagePadding(constraints.maxWidth),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(
                breadcrumb,
                style: const TextStyle(
                  fontSize: 13,
                  color: AppColors.secondary,
                ),
              ),
              const SizedBox(height: 10),
              titleRow,
              if (narrow && actions.isNotEmpty) ...[
                const SizedBox(height: 12),
                Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: actions,
                ),
              ],
              if (error.isNotEmpty) ...[
                const SizedBox(height: 16),
                ErrorBanner(error, onRetry: onRetry),
              ],
              if (loading) ...[
                const SizedBox(height: 16),
                const LinearProgressIndicator(
                  minHeight: 2,
                  color: AppColors.primary,
                  backgroundColor: Colors.transparent,
                ),
              ],
              SizedBox(height: narrow ? 16 : 24),
              for (var i = 0; i < children.length; i++) ...[
                if (i > 0) const SizedBox(height: 16),
                children[i],
              ],
            ],
          ),
        );
      },
    );
  }
}

class StretchRow extends StatelessWidget {
  const StretchRow({
    super.key,
    required this.children,
    this.minWidth = 960,
    this.gap = 16,
  });

  final List<Widget> children;
  final double minWidth;
  final double gap;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        if (constraints.maxWidth < (minWidth > 720 ? 720 : minWidth)) {
          return Column(
            children: [
              for (var i = 0; i < children.length; i++) ...[
                if (i > 0) SizedBox(height: gap),
                children[i],
              ],
            ],
          );
        }
        return IntrinsicHeight(
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (var i = 0; i < children.length; i++) ...[
                if (i > 0) SizedBox(width: gap),
                Expanded(child: children[i]),
              ],
            ],
          ),
        );
      },
    );
  }
}

enum TagTone { error, warning, success, processing, neutral }

class StatusTag extends StatelessWidget {
  const StatusTag({super.key, required this.text, required this.tone});

  final String text;
  final TagTone tone;

  @override
  Widget build(BuildContext context) {
    final (Color background, Color foreground, Color border) = switch (tone) {
      TagTone.error => (
        const Color(0xFFFFF2F0),
        const Color(0xFFCF1322),
        const Color(0xFFFFCCC7),
      ),
      TagTone.warning => (
        const Color(0xFFFFFBE6),
        const Color(0xFFD48806),
        const Color(0xFFFFE58F),
      ),
      TagTone.success => (
        const Color(0xFFF6FFED),
        const Color(0xFF389E0D),
        const Color(0xFFB7EB8F),
      ),
      TagTone.processing => (
        const Color(0xFFE6F4FF),
        const Color(0xFF0958D9),
        const Color(0xFF91CAFF),
      ),
      TagTone.neutral => (
        const Color(0xFFFAFAFA),
        AppColors.text,
        AppColors.line,
      ),
    };
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 1),
      decoration: BoxDecoration(
        color: background,
        borderRadius: BorderRadius.circular(4),
        border: Border.all(color: border),
      ),
      child: Text(
        text,
        style: TextStyle(fontSize: 12, color: foreground, height: 1.6),
      ),
    );
  }
}

class FieldBlock extends StatelessWidget {
  const FieldBlock({super.key, required this.label, required this.child});

  final String label;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        SizedBox(
          height: 20,
          child: Align(
            alignment: Alignment.centerLeft,
            child: Text(
              label,
              style: const TextStyle(
                fontSize: 14,
                height: 1.2,
                color: AppColors.text,
              ),
            ),
          ),
        ),
        const SizedBox(height: 8),
        child,
      ],
    );
  }
}

class AppColumn<T> {
  const AppColumn({
    required this.title,
    required this.cell,
    this.sortValue,
    this.align = TextAlign.left,
    this.width = 140,
  });

  final String title;
  final Widget Function(T row) cell;
  final Comparable? Function(T row)? sortValue;
  final TextAlign align;
  final double width;
}

const appPageSizes = [10, 20, 50, 100];

class AppPager extends StatelessWidget {
  const AppPager({
    super.key,
    required this.page,
    required this.pageSize,
    required this.total,
    required this.onPage,
    this.pageSizes = appPageSizes,
    this.onPageSize,
  });

  final int page;
  final int pageSize;
  final int total;
  final ValueChanged<int> onPage;
  final List<int> pageSizes;
  final ValueChanged<int>? onPageSize;

  @override
  Widget build(BuildContext context) {
    final pages = total <= 0 ? 1 : ((total + pageSize - 1) ~/ pageSize);
    return Padding(
      padding: const EdgeInsets.only(top: 12),
      child: Wrap(
        alignment: WrapAlignment.end,
        crossAxisAlignment: WrapCrossAlignment.center,
        spacing: 8,
        runSpacing: 8,
        children: [
          Text(
            '共 $total 条',
            style: const TextStyle(fontSize: 14, color: AppColors.secondary),
          ),
          IconButton(
            visualDensity: VisualDensity.compact,
            tooltip: '上一页',
            onPressed: page <= 1 ? null : () => onPage(page - 1),
            icon: const Icon(Icons.chevron_left),
          ),
          Text(
            '第 $page 页',
            style: const TextStyle(fontSize: 14, color: AppColors.text),
          ),
          Text(
            '共 $pages 页',
            style: const TextStyle(fontSize: 14, color: AppColors.secondary),
          ),
          IconButton(
            visualDensity: VisualDensity.compact,
            tooltip: '下一页',
            onPressed: page >= pages ? null : () => onPage(page + 1),
            icon: const Icon(Icons.chevron_right),
          ),
          if (onPageSize != null && pageSizes.length > 1)
            PopupMenuButton<int>(
              tooltip: '每页条数',
              initialValue: pageSize,
              onSelected: onPageSize,
              itemBuilder: (context) => [
                for (final size in pageSizes)
                  PopupMenuItem(value: size, child: Text('$size 条/页')),
              ],
              child: Container(
                height: 32,
                padding: const EdgeInsets.symmetric(horizontal: 10),
                decoration: BoxDecoration(
                  color: AppColors.fill,
                  borderRadius: BorderRadius.circular(AppRadii.control),
                ),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(
                      '$pageSize 条/页',
                      style: const TextStyle(
                        fontSize: 14,
                        color: AppColors.text,
                      ),
                    ),
                    const SizedBox(width: 4),
                    const Icon(
                      Icons.keyboard_arrow_down,
                      size: 18,
                      color: AppColors.secondary,
                    ),
                  ],
                ),
              ),
            ),
        ],
      ),
    );
  }
}

class ServerPager extends StatelessWidget {
  const ServerPager({
    super.key,
    required this.page,
    required this.pageSize,
    required this.total,
    required this.onPage,
    this.onPageSize,
  });

  final int page;
  final int pageSize;
  final int total;
  final ValueChanged<int> onPage;
  final ValueChanged<int>? onPageSize;

  @override
  Widget build(BuildContext context) {
    return AppPager(
      page: page,
      pageSize: pageSize,
      total: total,
      onPage: onPage,
      onPageSize: onPageSize,
    );
  }
}

class AppTable<T> extends StatefulWidget {
  const AppTable({
    super.key,
    required this.rows,
    required this.columns,
    required this.rowKey,
    this.emptyText = '暂无数据',
    this.pageSizes = appPageSizes,
    this.onRowTap,
    this.resetKey,
  });

  final List<T> rows;
  final List<AppColumn<T>> columns;
  final String Function(T row) rowKey;
  final String emptyText;
  final List<int> pageSizes;
  final void Function(T row)? onRowTap;
  final Object? resetKey;

  @override
  State<AppTable<T>> createState() => _AppTableState<T>();
}

class _AppTableState<T> extends State<AppTable<T>> {
  int? _sort;
  bool _asc = true;
  int _page = 0;
  late int _pageSize = widget.pageSizes.isEmpty ? 0 : widget.pageSizes.first;

  @override
  void didUpdateWidget(covariant AppTable<T> oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.resetKey != widget.resetKey) {
      _page = 0;
      _sort = null;
    }
    if (widget.pageSizes.isNotEmpty && !widget.pageSizes.contains(_pageSize)) {
      _pageSize = widget.pageSizes.first;
    }
    final pages = _pageCount(widget.rows.length);
    if (_page >= pages) {
      _page = pages - 1;
    }
  }

  int _pageCount(int length) {
    if (widget.pageSizes.isEmpty || _pageSize <= 0) {
      return 1;
    }
    final count = (length / _pageSize).ceil();
    return count < 1 ? 1 : count;
  }

  List<T> get _sorted {
    if (_sort == null) {
      return widget.rows;
    }
    final read = widget.columns[_sort!].sortValue;
    if (read == null) {
      return widget.rows;
    }
    final copy = [...widget.rows];
    copy.sort((a, b) {
      final result = _compare(read(a), read(b));
      return _asc ? result : -result;
    });
    return copy;
  }

  int _compare(Comparable? a, Comparable? b) {
    if (a is num && b is num) {
      return a.compareTo(b);
    }
    return '${a ?? ''}'.compareTo('${b ?? ''}');
  }

  @override
  Widget build(BuildContext context) {
    final sorted = _sorted;
    final pageRows = widget.pageSizes.isEmpty
        ? sorted
        : sorted.skip(_page * _pageSize).take(_pageSize).toList();
    return LayoutBuilder(
      builder: (context, constraints) {
        final base = widget.columns.fold<double>(
          0,
          (sum, column) => sum + column.width,
        );
        final width =
            constraints.maxWidth.isFinite && constraints.maxWidth > base
            ? constraints.maxWidth
            : base;
        final extra = width > base && widget.columns.isNotEmpty
            ? (width - base) / widget.columns.length
            : 0.0;
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ClipRRect(
              borderRadius: BorderRadius.circular(AppRadii.control),
              child: SingleChildScrollView(
                scrollDirection: Axis.horizontal,
                child: SizedBox(
                  width: width,
                  child: Column(
                    children: [
                      _header(extra),
                      if (pageRows.isEmpty)
                        Container(
                          width: width,
                          padding: const EdgeInsets.symmetric(vertical: 32),
                          alignment: Alignment.center,
                          child: Text(
                            widget.emptyText,
                            style: const TextStyle(
                              color: AppColors.secondary,
                              fontSize: 14,
                            ),
                          ),
                        )
                      else
                        for (final row in pageRows) _dataRow(row, extra),
                    ],
                  ),
                ),
              ),
            ),
            if (widget.pageSizes.isNotEmpty) _pager(sorted.length),
          ],
        );
      },
    );
  }

  Widget _header(double extra) {
    return Container(
      height: 46,
      color: AppColors.fill,
      child: Row(
        children: [
          for (var i = 0; i < widget.columns.length; i++)
            _headerCell(widget.columns[i], widget.columns[i].width + extra, i),
        ],
      ),
    );
  }

  Widget _headerCell(AppColumn<T> column, double width, int index) {
    final sorted = _sort == index;
    return InkWell(
      onTap: column.sortValue == null
          ? null
          : () => setState(() {
              if (_sort == index) {
                _asc = !_asc;
              } else {
                _sort = index;
                _asc = true;
              }
            }),
      child: SizedBox(
        width: width,
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 12),
          child: Row(
            mainAxisAlignment: column.align == TextAlign.right
                ? MainAxisAlignment.end
                : MainAxisAlignment.start,
            children: [
              Flexible(
                child: Text(
                  column.title,
                  overflow: TextOverflow.ellipsis,
                  style: const TextStyle(
                    fontSize: 14,
                    fontWeight: FontWeight.w500,
                    color: AppColors.text,
                  ),
                ),
              ),
              if (column.sortValue != null)
                Icon(
                  sorted
                      ? (_asc ? Icons.arrow_drop_up : Icons.arrow_drop_down)
                      : Icons.unfold_more,
                  size: 16,
                  color: AppColors.secondary,
                ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _dataRow(T row, double extra) {
    return InkWell(
      onTap: widget.onRowTap == null ? null : () => widget.onRowTap!(row),
      child: Container(
        constraints: const BoxConstraints(minHeight: 46),
        decoration: const BoxDecoration(
          border: Border(bottom: BorderSide(color: AppColors.border)),
        ),
        child: Row(
          children: [
            for (final column in widget.columns)
              SizedBox(
                width: column.width + extra,
                child: Padding(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 12,
                    vertical: 8,
                  ),
                  child: Align(
                    alignment: column.align == TextAlign.right
                        ? Alignment.centerRight
                        : Alignment.centerLeft,
                    child: column.cell(row),
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }

  Widget _pager(int total) {
    return AppPager(
      page: _page + 1,
      pageSize: _pageSize,
      total: total,
      pageSizes: widget.pageSizes,
      onPage: (page) => setState(() => _page = page - 1),
      onPageSize: widget.pageSizes.length < 2
          ? null
          : (value) => setState(() {
              _pageSize = value;
              _page = 0;
            }),
    );
  }
}

Widget plainText(String value) {
  return Text(
    value,
    style: const TextStyle(fontSize: 14, color: AppColors.text),
  );
}

TagTone relationTone(String state) {
  return switch (state) {
    'verified' => TagTone.success,
    'pending' => TagTone.warning,
    'rejected' => TagTone.error,
    _ => TagTone.neutral,
  };
}

TagTone importTone(String state) {
  return switch (state) {
    'completed' => TagTone.success,
    'processing' => TagTone.processing,
    'paused' => TagTone.warning,
    'rolled_back' => TagTone.error,
    _ => TagTone.neutral,
  };
}

TagTone responsibilityTone(String status) {
  return switch (status) {
    'assigned' => TagTone.success,
    'pending' => TagTone.warning,
    'unassigned' => TagTone.neutral,
    _ => TagTone.neutral,
  };
}

String shortID(String id) {
  if (id.length <= 8) return id;
  return id.substring(0, 8);
}
