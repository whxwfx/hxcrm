# frontend 示例

本目录聚焦 `frontend/web/`（Ant Design Pro 6 / React 19 / Umi Max）的写法讲解。

强约束与命令以 `frontend/web/AGENTS.md` 为准，这里只做标准写法讲解：

- `service-example.md`: 服务层接入（OpenAPI 生成 vs 手写 service.ts，以及 request DTO 与后端 spec 的契约关系）
- `page-example.md`: 页面组织（routes 声明、ProTable 数据加载、access、i18n）
- `component-example.md`: 通用组件（一目录一组件、外部 store 解耦、index.ts 统一导出）

对应代码位置：

- `frontend/web/config/routes.ts`
- `frontend/web/src/pages/**`
- `frontend/web/src/services/**`（`ant-design-pro/` 为生成目录，禁止手工编辑）
- `frontend/web/src/components/**`、`src/utils/**`、`src/requestErrorConfig.ts`

Flutter 客户端（`frontend/flutter_application/`）是独立用户端，不复用本目录的 Ant Design Pro 写法。接口契约遵循 `frontend-backend/boundary.md`。页面按浅色侧栏、面包屑加大标题、筛选条、表格和分区卡片组织，服务层手写并对齐 Go json tag。
