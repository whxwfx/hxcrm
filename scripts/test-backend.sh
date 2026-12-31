#!/bin/sh
# 只跑后端包。默认不设置 IAM_TEST_DSN，缺库的测试保持跳过。
# --with-db 使用本地一次性测试库；库没起来时失败，而不是跳过。
# --race 打开竞态检测。可用环境变量 IAM_TEST_DSN 覆盖地址。不要指向生产库。
set -eu
cd "$(dirname "$0")/.."
pkgs="./cmd/... ./config/... ./internal/... ./pkg/... ./test/... ./migrations/..."
race=""
with_db=""
for arg in "$@"; do
	case "$arg" in
	--with-db) with_db=1 ;;
	--race) race="-race" ;;
	*)
		echo "usage: $0 [--with-db] [--race]" >&2
		exit 2
		;;
	esac
done
if [ -n "$with_db" ]; then
	IAM_TEST_DSN="${IAM_TEST_DSN:-postgres://postgres:pgtest_only_local@127.0.0.1:55432/iamtest?sslmode=disable}"
	export IAM_TEST_DSN
	IAM_TEST_REQUIRE_DB=1
	export IAM_TEST_REQUIRE_DB
	exec go test -mod=readonly -count=1 -p 1 $race $pkgs
fi
unset IAM_TEST_DSN IAM_TEST_REQUIRE_DB
exec go test -mod=readonly -count=1 $race $pkgs
