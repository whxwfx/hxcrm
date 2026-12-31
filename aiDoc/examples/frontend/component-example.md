# 前端组件示例（frontend/web/src/components）

讲解通用组件的组织标准。真实样例：`components/StepUpModal/index.tsx`、`components/index.ts`。

## 要点

1. **一目录一组件**：组件目录内 `index.tsx` 为入口；`components/index.ts` 是统一目录，新增组件必须在此导出
2. **全局单例组件挂布局**：如 `StepUpModal` 是全局唯一宿主，挂在布局 `childrenRender`；触发方（请求层）不需要知道宿主在哪
3. **跨组件状态放外部 store**：开关状态放 `utils/`（如 `utils/stepUp` 的 `subscribeStepUp` / `isStepUpOpen` / `settleStepUp`），组件用 `useSyncExternalStore` 订阅，只负责渲染与交互
4. **业务码判断不散落**：从后端错误取 `{ code, message }` 的逻辑收在组件或请求层一处，不散落数字码判断
5. **i18n**：用户可见文案走 `useIntl()`；样式遵循 Tailwind v4 → `antd-style` → 不新增 Less

## 讲解性骨架（节选自 StepUpModal 真实模式）

```tsx
// src/components/StepUpModal/index.tsx
/**
 * MFA 步进验证弹框（全局唯一宿主，挂在布局 childrenRender）。
 * /rbac、/system 非 GET 请求被 41000 拒绝时，请求层打开本框；
 * 验证通过换新令牌后由请求层重放原请求，调用方无感知。
 * 开关状态在 utils/stepUp 的外部 store，这里只负责渲染与交互。
 */
const StepUpModal: React.FC = () => {
  const intl = useIntl();
  const open = useSyncExternalStore(subscribeStepUp, isStepUpOpen);
  const close = (ok: boolean) => settleStepUp(ok);
  // 渲染 Modal + Form，调 services/security 的 verifyMFA
};

// src/components/index.ts —— 统一目录导出
export { default as StepUpModal } from './StepUpModal';
```

## 协作与契约

- 组件调 `src/services/`（OpenAPI 生成或手写），不直接发裸请求
- 全局交互类组件（StepUp、租户切换、消息铃铛）与请求层（`requestErrorConfig.ts`）通过 utils 外部 store 解耦
- 后端契约变化（如步进验证错误码）同步更新组件注释与 `utils` store

## 新增组件的检查清单

- [ ] `components/index.ts` 已导出
- [ ] 状态不冗余存两份（外部 store 或组件内部，二选一）
- [ ] 未在组件里硬编码角色/权限判断（走 `access`）
- [ ] i18n key 已在各 locale 补齐
- [ ] `npm run lint`（Biome + tsc）通过
