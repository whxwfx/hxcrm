const resourceTypeLabels = {
  'customer': '客户',
  'opportunity': '商机',
  'contract': '合同',
  'task': '任务',
};

const responsibilityStatusLabels = {
  'assigned': '已分配',
  'pending': '待接收',
  'unassigned': '待分配',
};

const relationKindLabels = {
  'holder': '持有',
  'operator': '运营',
  'franchise': '加盟',
  'license': '授权',
  'equity': '持股',
  'control': '控制',
  'association': '协会成员',
};

const relationStateLabels = {
  'pending': '待核实',
  'verified': '已核实',
  'rejected': '已驳回',
};

const importStateLabels = {
  'preview': '预览',
  'processing': '处理中',
  'paused': '已暂停',
  'completed': '已完成',
  'rolled_back': '已回退',
};

const nodeTypeLabels = {
  'business': '主体',
  'person': '人员',
  'brand': '品牌',
};

const contactChannelLabels = {
  'phone': '电话',
  'sms': '短信',
  'email': '邮箱',
  'wechat': '微信',
};

const leadStateLabels = {
  'open': '待认领',
  'claimed': '已认领',
  'assessing': '评估中',
  'deferred': '已暂缓',
  'converted': '已转化',
  'invalid': '无效',
};

String labelOf(Map<String, String> table, String value) =>
    table[value] ?? value;
