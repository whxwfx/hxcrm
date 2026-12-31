#!/bin/bash
# 从只读的 hxiam 工作树构建临时服务，只使用新容器和临时凭据。
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
root="$PWD"
iam="$(cd "${HXIAM_DIR:-../hxiam}" && pwd)"
work=$(mktemp -d "${TMPDIR:-/tmp}/hxcrm-iam.XXXXXXXX")
cleanup() {
  if [ -n "${iam_pid:-}" ]; then
    kill "$iam_pid" 2>/dev/null || true
    wait "$iam_pid" 2>/dev/null || true
  fi
  if [ -n "${dbid:-}" ]; then docker stop -t 2 "$dbid" >/dev/null; fi
  rm -rf -- "$work"
}
trap cleanup EXIT
(cd "$iam" && go build -mod=readonly -buildvcs=false -o "$work/iam" ./cmd/app)
cat >"$work/newuser.go" <<'GO'
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/whxwfx/hxiam/pkg/password"
    "github.com/whxwfx/hxiam/pkg/secret"
)

func main() {
    h, err := password.NewArgon2id(password.DefaultParams, nil, 1)
    if err != nil { panic(err) }
    hash, err := h.Hash(context.Background(), secret.Secret(os.Getenv("FIXTURE_PASSWORD")))
    if err != nil { panic(err) }
    fmt.Print(hash)
}
GO
go build -mod=readonly -o "$work/newuser" "$work/newuser.go"
cd "$work"
export POSTGRES_PASSWORD=$(openssl rand -hex 24)
dbid=$(docker run --pull=never --rm -d -e POSTGRES_PASSWORD -p 127.0.0.1::5432 postgres:latest)
for i in {1..50};do if docker exec "$dbid" pg_isready -h 127.0.0.1 -U postgres >/dev/null;then break;fi;sleep 1;done
addr=$(docker port "$dbid" 5432/tcp)
export DATABASE_DSN="postgres://postgres:$POSTGRES_PASSWORD@$addr/postgres?sslmode=disable"
export MIGRATIONS_DIR="$iam/migrations"
mkdir -p data
export HXCRM_FIXTURE_PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')
cat >data/config.env <<ENV
SERVER_HOST=127.0.0.1
SERVER_PORT=$HXCRM_FIXTURE_PORT
SERVER_MODE=debug
LOGGER_OUTPUT_PATHS=stdout
CACHE_ENABLED=memory
MQ_URL=memory
AUTH_HTTP_ENABLED=true
IAM_SERVICE_ENABLED=true
IAM_SERVICE_ALLOWED_CIDRS=127.0.0.1/32
TOKEN_ISSUER=https://iam.test
TOKEN_AUDIENCE=iam-api
KEYS_MASTER_KEY=$(openssl rand -base64 32)
KEYS_SECRET_KEYS=k1:$(openssl rand -base64 32)
KEYS_SECRET_ACTIVE=k1
WEB_ALLOWED_ORIGINS=https://iam.test
WEBAUTHN_RPID=iam.test
WEBAUTHN_NAME=HXIAM
WEBAUTHN_ORIGINS=https://iam.test
WEB_PUBLIC_URL=https://iam.test
WEB_URL=https://iam.test
ENV
# 不继承宿主的 IAM 配置、通知或缓存地址。
iamcmd=(env -i "PATH=$PATH" "HOME=$work" "DATABASE_DSN=$DATABASE_DSN" "MIGRATIONS_DIR=$MIGRATIONS_DIR" ./iam)
"${iamcmd[@]}" ./data > server.log 2>&1 &
iam_pid=$!
for i in {1..50};do
 if ! kill -0 "$iam_pid" 2>/dev/null; then tail -c 850 server.log;exit 1;fi
 if curl -fs "http://127.0.0.1:$HXCRM_FIXTURE_PORT/readyz" >/dev/null;then break;fi
 sleep 1
done
"${iamcmd[@]}" admin ./data app create --code crm --name CRM --policy auto_enroll --operator test --yes > admin.log 2>&1 || { tail -c 600 admin.log;exit 1; }
"${iamcmd[@]}" admin ./data app client-create --code crm --kind web --name crm-web --confidential --redirect-uri https://crm.test/api/v1/sso/callback --operator test --yes > client.log 2>&1
"${iamcmd[@]}" admin ./data service-client create --name hxcrm-api --application crm --objects 'crm.*' --read-users --operator test --yes >service.log 2>&1
"${iamcmd[@]}" admin ./data app client-create --code crm --kind mobile --name crm-mobile --redirect-uri http://127.0.0.1:43871/callback --operator test --yes > native.log 2>&1
export FIXTURE_NATIVE=$(awk '/^client_id:/{print $2}' native.log)
export FIXTURE_CLIENT=$(awk '/^client_id:/{print $2}' client.log)
export FIXTURE_CLIENT_SECRET=$(awk '/^client_secret:/{print $2}' client.log)
export FIXTURE_SERVICE=$(awk '/^service_id:/{print $2}' service.log)
export FIXTURE_SECRET=$(awk '/^service_secret:/{print $2}' service.log)
export FIXTURE_PASSWORD=$(openssl rand -hex 20)
hashval=$(./newuser)
docker exec -i "$dbid" psql -q -v ON_ERROR_STOP=1 -U postgres <<SQL
WITH u AS (INSERT INTO users(username,status,registered_via,activated_at) VALUES('crmtester','active','admin',now()) RETURNING id)
INSERT INTO user_credentials(user_id,password_hash) SELECT id,'$hashval' FROM u;
INSERT INTO identifier_claims(kind,value_norm,user_id) SELECT 'username',username,id FROM users WHERE username='crmtester' ON CONFLICT DO NOTHING;
INSERT INTO roles(code,name) VALUES('crm_test','CRM test');
INSERT INTO user_roles(user_id,role_id) SELECT u.id,r.id FROM users u CROSS JOIN roles r WHERE u.username='crmtester' AND r.code='crm_test';
INSERT INTO permissions(object,action) VALUES('crm.events','read'),('crm.tasks','manage'),('crm.directory','read');
INSERT INTO grants(subject_type,subject_id,permission_id) SELECT 'role',r.id,p.id FROM roles r CROSS JOIN permissions p WHERE r.code='crm_test' AND p.object LIKE 'crm.%';
INSERT INTO data_scopes(role_id,resource,scope_type) SELECT id,'crm.events','all' FROM roles WHERE code='crm_test';
INSERT INTO data_scopes(role_id,resource,scope_type) SELECT id,'crm.tasks','self' FROM roles WHERE code='crm_test';
INSERT INTO data_scopes(role_id,resource,scope_type) SELECT id,'crm.directory','self' FROM roles WHERE code='crm_test';
INSERT INTO field_rules(role_id,resource,field,effect) SELECT id,'crm.directory','name','allow' FROM roles WHERE code='crm_test';
UPDATE authorization_versions SET version=version+1 WHERE id=1;
SQL
echo 'isolated IAM ready'
cd "$root"
unset MIGRATIONS_DIR DATABASE_DSN
go test -mod=readonly -count=1 ./internal/app -run '^TestIAMLiveFixture$'
