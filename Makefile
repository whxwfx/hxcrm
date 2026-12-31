.PHONY: test-backend test-backend-db check-doc-paths swagger

# 只跑后端包。不设置 IAM_TEST_DSN，缺库的测试保持跳过。
test-backend:
	./scripts/test-backend.sh

# 连本地一次性测试库。覆盖 IAM_TEST_DSN 可换地址。库没起来时失败。
test-backend-db:
	./scripts/test-backend.sh --with-db --race

# 核对 AGENT.MD、README、aiDoc 与 .cursor/rules 中的仓库相对路径。
check-doc-paths:
	python3 ./scripts/check_doc_paths.py

# 按当前 swag 注释生成 docs/swagger。需要本机已安装 swag。
# 运行中的服务在 DOCS_ENABLED=true 时挂载 /swagger/index.html。
swagger:
	swag init -g cmd/app/main.go -o docs/swagger --parseDependency --parseInternal
