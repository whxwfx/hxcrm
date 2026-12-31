# 前端服务层示例（frontend/web）

讲解前端如何接后端 API。

## 两条路径

1. **优先：OpenAPI 生成** —— 后端改完 Swagger 注释并 `swag init` 后，在 `frontend/web` 运行 `npm run openapi`，生成到 `src/services/ant-design-pro/`。该目录**禁止手工编辑**。
2. **补充：手写服务层** —— 生成层未覆盖或页面私有的接口，写在页面同级 `service.ts`，用 `@umijs/max` 的 `request`。

## 要点

1. **请求配置统一**：拦截器、错误提示、401 跳转都在 `src/requestErrorConfig.ts`，不要另起 axios 实例
2. **错误处理统一**：业务码 → 文案映射与后端 `internal/domain/ecode` 对应，页面不要散落 `code === 20100` 这类判断，只处理自己关心的分支
3. **类型对齐契约**：手写服务层的 TS 类型必须与后端 response DTO 的 json tag 一致，分页用 `boundary.md` 定义的 `{ items, total, page, pageSize, isHasMore, isHasPrev }`
4. **不接本地 mock**：页面直接请求后端，不新增 `_mock.ts` 或 `mock/` 处理器

## 讲解性骨架

```ts
// src/pages/<module>/<feature>/service.ts
import { request } from '@umijs/max';

// 契约：{ code, message, data }，data: spec.Result[T]
export async function listXxx(params: ListXxxParams) {
  return request<API.XxxListResult>('/api/v1/xxx', {
    method: 'GET',
    params,
  });
}
```

## 检查清单

- [ ] 能走生成的优先走生成的，未改动生成目录
- [ ] 手写类型与后端 json tag 一致
- [ ] 未绕过 `requestErrorConfig.ts` 自行处理错误
- [ ] 未新增本地 mock