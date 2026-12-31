# 前端页面示例（frontend/web）

讲解 Ant Design Pro（Umi Max v4 + antd v6）标准页面组织。强约束以 `frontend/web/AGENTS.md` 为准。

## 要点

1. **路由先行**：页面先在 `frontend/web/config/routes.ts` 声明，`name` 对应 `menu.xxx` i18n key，需要权限时加 `access` 字段
2. **数据加载**：列表页优先用 ProTable 的 `request` prop，返回 `{ data, success, total }`；复杂服务端状态用 `@tanstack/react-query`
3. **服务层分离**：接口优先走 `src/services/`（OpenAPI 生成），页面特定接口放同级 `service.ts`
4. **权限**：`src/access.ts` 定义权限函数，页面/路由通过 `access` 消费，不在组件里散落角色判断
5. **i18n**：所有用户可见文案用 `useIntl().formatMessage({ id, defaultMessage })`，8 个 locale 文件都要补 key
6. **样式**：Tailwind v4 做布局 → `antd-style` createStyles 做主题相关样式 → 不新增 Less
7. **mock**：开发期页面同级 `_mock.ts`，或全局 `mock/`；`npm run dev` 可关 mock 联真实后端

## 讲解性骨架

```tsx
// src/pages/<module>/<feature>/index.tsx
import { ProTable } from '@ant-design/pro-components';
import { useIntl } from '@umijs/max';
import { listXxx } from './service';

const Page: React.FC = () => {
  const { formatMessage } = useIntl();
  return (
    <ProTable
      rowKey="id"
      request={async (params) => {
        const res = await listXxx({ ...params });
        // 响应契约见 aiDoc/frontend-backend/boundary.md：
        // body: { code, message, data }，分页 data: { items, total, isHasMore, ... }
        return { data: res.data?.items, total: res.data?.total, success: res.code === 200 };
      }}
      columns={[/* formatMessage 文案 + valueType */]}
    />
  );
};
export default Page;
```

## 新增页面的检查清单

- [ ] `frontend/web/config/routes.ts` 已声明且 i18n key 齐全
- [ ] 未编辑 `src/services/ant-design-pro/`（生成的）
- [ ] `npm run lint`（Biome + tsc）通过
- [ ] 权限通过 access 消费，未硬编码角色
- [ ] 分页翻页读 `isHasMore`，未基于 total 自行推断