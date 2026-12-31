# 开发工作流

## 后端切片

1. 从调用场景开始，确认业务动作、输入、输出、权限与失败语义。外部接口同时确定 HTTP DTO、状态码和业务码。
2. 复用领域实体、`spec` 形状及错误码，按实际调用定义 UseCase 和 Repo 契约。
3. 实现用例并用假仓储覆盖关键分支。为仓储实现验证数据库映射、找不到或冲突的语义。涉及写入时验证事务、重试及并发下的业务约束。
4. 在 controller 中完成参数检查、DTO 映射和路由注册。在 `internal/app` 绑定具体实现。需要修改表结构时同步补迁移。
5. 核对入口、Swagger 与真实响应。同步对应的设计文档；有跨栈变更时更新 [前后端契约](../frontend-backend/boundary.md)，再按实际 OpenAPI 配置生成前端客户端。

主模块有可编译源码后，运行 `go list ./cmd/... ./config/... ./internal/... ./pkg/... ./test/... ./migrations/...`、`./scripts/test-backend.sh`、`go vet ./cmd/... ./config/... ./internal/... ./pkg/... ./test/... ./migrations/...`。不要在仓库根执行 `./...`。确认 `go list` 列出了预期包，再用以下命令查看用例的直接和传递依赖：

```bash
go list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/usecase/...
go list -deps ./internal/usecase/...
```

注意控制层、仓储实现及技术驱动是否经根包或共享类型进入用例依赖。当前骨架可单独验证 [Go 依赖倒置示例](../examples/backend/dependency-inversion-example.md)。

## Web 管理端

从 `frontend/web` 运行 `npm run dev` 启动开发服务，`npm run lint` 检查代码与类型。页面走 `/api/v1`。OpenAPI 来源可用并与后端版本匹配时，运行 `npm run openapi` 更新生成的服务层。脚本定义见 [package.json](../../frontend/web/package.json)。

联调以前后端对同一版本的路由、DTO、权限和错误处理的验证结果为准。

## Flutter 用户端

从 `frontend/flutter_application` 运行 `flutter pub get`、`flutter run`、`flutter test`。页面走 `/api/v1`，响应 `{ code, message, data }`，分页读 `spec.Result[T]`。受保护请求携带 IAM 用户 `Authorization: Bearer` 令牌。本机 Flutter Web 需要后端允许 `localhost` / `127.0.0.1` 来源。契约见 [前后端契约](../frontend-backend/boundary.md)。
