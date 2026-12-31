import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import '../../core/theme.dart';
import '../session/session_controller.dart';
import 'nav.dart';

class AppShell extends StatelessWidget {
  const AppShell({super.key, required this.child});
  final Widget child;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final wide = constraints.maxWidth >= 960;
        final sidebarWidth = constraints.maxWidth >= 1200 ? 260.0 : 228.0;
        return Scaffold(
          backgroundColor: AppColors.page,
          drawer: wide
              ? null
              : Drawer(
                  backgroundColor: AppColors.sidebar,
                  child: Builder(
                    builder: (drawerContext) => _Sidebar(
                      onClose: () => Navigator.pop(drawerContext),
                    ),
                  ),
                ),
          body: Row(
            children: [
              if (wide) SizedBox(width: sidebarWidth, child: const _Sidebar()),
              Expanded(
                child: Column(
                  children: [
                    if (!wide) const _MobileBar(),
                    Expanded(child: child),
                  ],
                ),
              ),
            ],
          ),
        );
      },
    );
  }
}

class _MobileBar extends StatelessWidget {
  const _MobileBar();

  @override
  Widget build(BuildContext context) {
    return Container(
      height: 56,
      padding: const EdgeInsets.symmetric(horizontal: 8),
      decoration: const BoxDecoration(
        color: AppColors.page,
        border: Border(bottom: BorderSide(color: AppColors.border)),
      ),
      child: const Row(
        children: [
          _MenuButton(),
          SizedBox(width: 4),
          Text(
            'HXCRM',
            style: TextStyle(fontSize: 16, fontWeight: FontWeight.w600),
          ),
        ],
      ),
    );
  }
}

class _MenuButton extends StatelessWidget {
  const _MenuButton();

  @override
  Widget build(BuildContext context) {
    return IconButton(
      tooltip: '菜单',
      onPressed: () => Scaffold.of(context).openDrawer(),
      icon: const Icon(Icons.menu),
    );
  }
}

class _Sidebar extends StatelessWidget {
  const _Sidebar({this.onClose});
  final VoidCallback? onClose;

  @override
  Widget build(BuildContext context) {
    final session = context.watch<SessionController>();
    final location = GoRouterState.of(context).uri.path;
    final selectedPath = _selectedPath(location);
    return Material(
      color: AppColors.sidebar,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(20, 20, 16, 16),
            child: Row(
              children: [
                Container(
                  width: 28,
                  height: 28,
                  alignment: Alignment.center,
                  decoration: BoxDecoration(
                    color: AppColors.primary,
                    borderRadius: BorderRadius.circular(8),
                  ),
                  child: const Text(
                    '客',
                    style: TextStyle(
                      color: Colors.white,
                      fontSize: 14,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
                const SizedBox(width: 10),
                const Text(
                  'HXCRM',
                  style: TextStyle(
                    fontSize: 16,
                    fontWeight: FontWeight.w600,
                    color: AppColors.text,
                  ),
                ),
              ],
            ),
          ),
          const Padding(
            padding: EdgeInsets.fromLTRB(24, 4, 16, 8),
            child: Text(
              '业务数据',
              style: TextStyle(fontSize: 12, color: AppColors.secondary),
            ),
          ),
          Expanded(
            child: ListView(
              padding: const EdgeInsets.symmetric(horizontal: 10),
              children: [
                for (final item in workspaceNav)
                  _item(context, item, item.path == selectedPath),
              ],
            ),
          ),
          Padding(
            padding: const EdgeInsets.fromLTRB(12, 8, 12, 16),
            child: Row(
              children: [
                Expanded(
                  child: PopupMenuButton<String>(
                    tooltip: '',
                    onSelected: (value) {
                      if (value == 'settings') {
                        _go(context, '/settings');
                      } else if (value == 'logout') {
                        session.disconnect();
                      }
                    },
                    itemBuilder: (context) => const [
                      PopupMenuItem(value: 'settings', child: Text('设置')),
                      PopupMenuItem(value: 'logout', child: Text('退出登录')),
                    ],
                    child: Padding(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 8,
                        vertical: 8,
                      ),
                      child: Text(
                        session.snapshot.userID.isEmpty
                            ? '已登录'
                            : _short(session.snapshot.userID),
                        overflow: TextOverflow.ellipsis,
                        style: const TextStyle(
                          fontSize: 14,
                          color: AppColors.text,
                        ),
                      ),
                    ),
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }

  Widget _item(BuildContext context, NavItem item, bool selected) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 2),
      child: Material(
        color: selected ? AppColors.hover : Colors.transparent,
        borderRadius: BorderRadius.circular(10),
        child: InkWell(
          borderRadius: BorderRadius.circular(10),
          hoverColor: AppColors.hover,
          onTap: () {
            _go(context, item.path);
          },
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
            child: Row(
              children: [
                Icon(
                  item.icon,
                  size: 18,
                  color: selected ? AppColors.text : AppColors.secondary,
                ),
                const SizedBox(width: 10),
                Text(
                  item.label,
                  style: TextStyle(
                    fontSize: 14,
                    fontWeight: selected ? FontWeight.w600 : FontWeight.w400,
                    color: selected ? AppColors.text : AppColors.secondary,
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  void _go(BuildContext context, String path) {
    onClose?.call();
    context.go(path);
  }

  String _short(String id) => id.length <= 12 ? id : '${id.substring(0, 8)}…';

  String _selectedPath(String location) {
    var best = '/';
    for (final item in workspaceNav) {
      if (location == item.path ||
          (item.path != '/' && location.startsWith('${item.path}/'))) {
        if (item.path.length >= best.length) best = item.path;
      }
    }
    return best;
  }
}
