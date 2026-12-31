#!/usr/bin/env bash
# 用一次性的 PostgreSQL 容器核对迁移脚本和后端测试。
# 旧版本引用了已经不存在的 internal/identity、internal/lifecycle 等目录，
# 并且在仓库根目录之外执行 go mod tidy 和 go test ./...。这里改为只覆盖后端包。
# 需要本机有 docker 和 Go。用法：scripts/identity/verify_ddl.sh
#           PG_VERSIONS="16 latest" scripts/identity/verify_ddl.sh
# 默认使用本机已有的 postgres:16 与 postgres:latest。
# 不启用容器时：export IAM_TEST_DSN=postgres://... 后单独运行下面的 go test。
set -euo pipefail
cd "$(dirname "$0")/../.."
REPORT="${VERIFY_DDL_REPORT:-${TMPDIR:-/tmp}/hxgoai-verify-ddl.txt}"
PKGS=(./cmd/... ./config/... ./internal/... ./pkg/... ./test/... ./migrations/...)
PG_VERSIONS="${PG_VERSIONS:-16 latest}"
PORT="${PG_PORT:-54329}"
: > "$REPORT"
log() { echo "$@" | tee -a "$REPORT"; }

log "== hxgoai DDL verification $(date -u +%FT%TZ) =="
log "go: $(go version)"

log "-- gofmt (files listed below need formatting):"
gofmt -l cmd config internal pkg test migrations | tee -a "$REPORT"
log "-- go vet"
go vet -mod=readonly "${PKGS[@]}" 2>&1 | tee -a "$REPORT"
log "-- backend tests without a database"
env -u IAM_TEST_DSN -u IAM_TEST_REQUIRE_DB -u CI go test -mod=readonly "${PKGS[@]}" -count=1 2>&1 | tee -a "$REPORT"

for v in $PG_VERSIONS; do
  name="hxgoai-verify-pg-$v"
  log
  log "================ PostgreSQL $v ================"
  docker rm -f "$name" >/dev/null 2>&1 || true
  docker run -d --rm --name "$name" -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=iam_test -p "$PORT":5432 "postgres:$v" >/dev/null
  trap 'docker rm -f "$name" >/dev/null 2>&1 || true' EXIT
  for _ in $(seq 1 60); do docker exec "$name" pg_isready -U postgres -d iam_test >/dev/null 2>&1 && break; sleep 1; done
  sleep 2
  psqlx() { docker exec -i "$name" psql -v ON_ERROR_STOP=1 -q -U postgres -d iam_test; }
  log "-- migrations: up -> down -> up round trip"
  for f in migrations/*.up.sql;            do log "up   $f"; psqlx < "$f" 2>&1 | tee -a "$REPORT"; done
  for f in $(ls -r migrations/*.down.sql); do log "down $f"; psqlx < "$f" 2>&1 | tee -a "$REPORT"; done
  for f in migrations/*.up.sql;            do log "up   $f"; psqlx < "$f" 2>&1 | tee -a "$REPORT"; done
  for f in $(ls -r migrations/*.down.sql); do psqlx < "$f" >/dev/null 2>&1; done
  export IAM_TEST_DSN="postgres://postgres:postgres@localhost:$PORT/iam_test?sslmode=disable"
  export IAM_TEST_REQUIRE_DB=1
  log "-- backend tests including database tests"
  go test -mod=readonly "${PKGS[@]}" -p 1 -count=1 2>&1 | tee -a "$REPORT"
  log "-- race detector on the concurrency tests"
  go test -mod=readonly "${PKGS[@]}" -p 1 -count=1 -race -run 'Concurrent|Race|Atomic' 2>&1 | tee -a "$REPORT"
  docker rm -f "$name" >/dev/null 2>&1 || true
done
log
log "DONE. Review $REPORT. SKIP means IAM_TEST_DSN was not picked up."
