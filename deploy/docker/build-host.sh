#!/usr/bin/env bash
# 在任意目录执行都可以。构建上下文固定为仓库根目录。
# 在 deploy/docker 下直接 docker build . 会报 "/go.sum": not found。
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$root"

if [[ ! -f go.mod || ! -f go.sum ]]; then
  echo "仓库根目录缺少 go.mod 或 go.sum: $root" >&2
  exit 1
fi

docker build --platform linux/amd64 -f deploy/docker/Dockerfile.host -t hxgoai-host "$root"

id="$(docker create --platform linux/amd64 hxgoai-host)"
docker cp "$id":/out/hxgoai "$root/hxgoai"
docker rm "$id" >/dev/null

file "$root/hxgoai"
