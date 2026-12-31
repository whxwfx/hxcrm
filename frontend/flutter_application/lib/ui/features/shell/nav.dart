import 'package:flutter/material.dart';

class NavItem {
  const NavItem({
    required this.path,
    required this.label,
    required this.icon,
  });
  final String path;
  final String label;
  final IconData icon;
}

const workspaceNav = [
  NavItem(path: '/', label: '工作台', icon: Icons.dashboard_outlined),
  NavItem(path: '/businesses', label: '商业主体', icon: Icons.apartment_outlined),
  NavItem(path: '/locations', label: '经营场所', icon: Icons.place_outlined),
  NavItem(path: '/people', label: '人员', icon: Icons.person_outline),
  NavItem(path: '/brands', label: '品牌', icon: Icons.sell_outlined),
  NavItem(path: '/relations', label: '关系', icon: Icons.hub_outlined),
  NavItem(path: '/paths', label: '关系路径', icon: Icons.route_outlined),
  NavItem(path: '/imports', label: '导入批次', icon: Icons.upload_file_outlined),
  NavItem(path: '/responsibilities', label: '主责交接', icon: Icons.assignment_ind_outlined),
  NavItem(path: '/sales-lines', label: '业务目录', icon: Icons.account_tree_outlined),
  NavItem(path: '/leads', label: '线索', icon: Icons.flag_outlined),
  NavItem(path: '/opportunities', label: '商机', icon: Icons.trending_up_outlined),
  NavItem(path: '/customers', label: '客户', icon: Icons.groups_outlined),
  NavItem(path: '/activities', label: '跟进', icon: Icons.forum_outlined),
  NavItem(path: '/actions', label: '行动', icon: Icons.task_alt_outlined),
  NavItem(path: '/inbox', label: '收件箱', icon: Icons.inbox_outlined),
  NavItem(path: '/products', label: '产品', icon: Icons.inventory_2_outlined),
  NavItem(path: '/quotes', label: '报价', icon: Icons.request_quote_outlined),
  NavItem(path: '/contracts', label: '合同', icon: Icons.description_outlined),
  NavItem(path: '/cooperations', label: '合作', icon: Icons.handshake_outlined),
  NavItem(path: '/metrics', label: '经营指标', icon: Icons.insights_outlined),
  NavItem(path: '/market', label: '市场快照', icon: Icons.map_outlined),
  NavItem(path: '/intelligence', label: '情报来源', icon: Icons.public_outlined),
  NavItem(path: '/intelligence/events', label: '情报事件', icon: Icons.article_outlined),
  NavItem(path: '/intelligence/notices', label: '情报通知', icon: Icons.notifications_outlined),
  NavItem(path: '/assistant', label: '助手', icon: Icons.auto_awesome_outlined),
  NavItem(path: '/communication', label: '通信中心', icon: Icons.call_outlined),
  NavItem(path: '/automation', label: '规则自动化', icon: Icons.rule_outlined),
  NavItem(path: '/settings', label: '设置', icon: Icons.settings_outlined),
];
