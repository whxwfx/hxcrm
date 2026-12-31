#!/usr/bin/env bash
# 按文件名顺序执行 migrations/*.up.sql。已执行的版本记在 schema_migrations，不会重复执行。
# 用法：scripts/migrate.sh
# 连接串优先用环境变量 DATABASE_DSN，否则读取 config/data/config.env。
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

if [[ -z "${DATABASE_DSN:-}" ]]; then
	line="$(grep -E '^DATABASE_DSN=' config/data/config.env | tail -n 1 || true)"
	DATABASE_DSN="${line#DATABASE_DSN=}"
	DATABASE_DSN="${DATABASE_DSN#\"}"
	DATABASE_DSN="${DATABASE_DSN%\"}"
fi
if [[ -z "${DATABASE_DSN}" ]]; then
	echo "DATABASE_DSN is required" >&2
	exit 2
fi

export DATABASE_DSN
export MIGRATIONS_DIR="$root/migrations"
exec go run ./cmd/migrate
