# 宿主机部署（Debian / 宝塔）

目标机按 Debian 13（trixie）、`x86_64` 准备。程序跑在宿主机，不进 Alpine 容器。当前后端只接受 PostgreSQL。

配置含义、启动顺序和命令见 [README.md](./README.md)。这里写这台机器上的操作步骤。

## 1. 打出 Linux 程序和前端

目标是 `linux/amd64`。SQLite 驱动已关闭，交叉编译用 `CGO_ENABLED=0`，产物静态链接。本机需要 Go 1.27+。在 Apple Silicon 的 Mac 上，下面的命令打出的也是 x86-64。

在仓库根目录执行：

```bash
cd /path/to/hxgoai
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w" -o hxgoai ./cmd/app
file ./hxgoai
```

`file` 应显示 `ELF 64-bit LSB executable, x86-64, statically linked`。出现 `aarch64` 或 `Mach-O` 时不要上传。

上面只作用于这一次 `go build`。如果之前用 `export` 或 `go env -w` 改过目标，本机 `go test`、`go run` 会继续打 Linux。切回这台 Mac：

```bash
go env -u GOOS GOARCH CGO_ENABLED
unset GOOS GOARCH CGO_ENABLED
go env GOOS GOARCH CGO_ENABLED
```

最后一行应是 `darwin`、`arm64`、以及本机原来的 `CGO_ENABLED`。

本机没有 Go 时，用 Docker 打同一份二进制。上下文必须是仓库根目录。在 `deploy/docker` 里对 Dockerfile 点 Build 会报 `"/go.sum": not found`。构建失败后镜像不存在，接着 `docker create hxgoai-host` 会去仓库拉取并报 `denied`。Alpine 那份 `deploy/docker/Dockerfile` 只给容器用。

```bash
bash deploy/docker/build-host.sh
```

脚本会切到仓库根目录，把二进制写到根目录的 `./hxgoai`。等价手工命令：

```bash
cd /path/to/hxgoai
docker build --platform linux/amd64 -f deploy/docker/Dockerfile.host -t hxgoai-host .
id=$(docker create --platform linux/amd64 hxgoai-host)
docker cp "$id":/out/hxgoai ./hxgoai
docker rm "$id"
file ./hxgoai
```

前端：

```bash
cd frontend/web
npm ci
npm run build
```

产物在 `frontend/web/dist`。管理端请求走同域 `/api/`，由 Nginx 反代到后端。

## 2. 服务器目录

工作目录用项目根下的 `opt/server`。启动时传入 `../../config/data`。

```text
/www/wwwroot/hxgoai/
├── config/
│   └── data/config.env
├── logs/
├── opt/server/
│   ├── hxgoai
│   └── static/
└── web/                 # dist 里的全部文件
```

上传：二进制、`config/data/config.env`、空的 `logs`、`opt/server/static`，以及 `dist` 里的文件。建表 SQL 已嵌入二进制；只有设置 `MIGRATIONS_DIR` 时才需要把 `migrations/` 放到该目录。配置样本见 [config.env.example](./config.env.example)，复制后再改。

```bash
chmod +x /www/wwwroot/hxgoai/opt/server/hxgoai
ldd /www/wwwroot/hxgoai/opt/server/hxgoai | head
chown -R www:www /www/wwwroot/hxgoai
```

`ldd` 对这份静态二进制会提示 `not a dynamic executable`。出现 `not found` 或缺 `.so` 时，说明传错了二进制。

## 3. 准备依赖

软件商店安装：

- **PostgreSQL 14+**。建库 `hxgoai`。
- **Redis**。`CACHE_ENABLED=redis` 时必须连上。
- **Nginx**。

单机可以不装 RabbitMQ，此时把 `MQ_URL` 设为 `memory`。写成 `amqp://...` 后如果连不上，启动失败。

确认服务：

```bash
psql --version
sudo -u postgres psql -c 'select version();'
redis-cli ping
```

`redis-cli ping` 应返回 `PONG`。Redis 有密码时写入 `CACHE_PASSWORD`。

然后改 `config/data/config.env`：

- `DATABASE_DSN` 用 PostgreSQL，例如 `postgres://hxgoai:密码@127.0.0.1:5432/hxgoai?sslmode=disable`
- `CACHE_ENABLED=redis`，`CACHE_HOST=127.0.0.1`，`CACHE_PORT=6379`
- `SERVER_HOST=127.0.0.1`，`SERVER_PORT=16888`，只给本机 Nginx 访问
- `SERVER_MODE=release`
- `LOGGER_LEVEL=info`、`LOGGER_OUTPUT_PATHS=../../logs/app.log`、`LOGGER_MAX_SIZE_MB=100`
- `DOCS_ENABLED=false`

不要把开发机 `config.env` 里的数据库密码原样拿到公网。

## 4. 启动服务

服务进程只提供 HTTP 和后台任务。启动时进程会自己建表。需要单独跑迁移时使用 `cmd/migrate`。

```bash
cd /www/wwwroot/hxgoai/opt/server
sudo -u www ./hxgoai ../../config/data
```

另开一个终端检查服务。启动错误可在项目根目录的 `logs/app-YYYY-MM-DD*.log` 中查看。

```bash
curl -sS http://127.0.0.1:16888/healthz
curl -sS http://127.0.0.1:16888/readyz
curl -sS 'http://127.0.0.1:16888/api/v1/catalog-entry?id=entry-1'
```

软件商店安装「进程守护管理器」，添加：

- 启动命令：`/www/wwwroot/hxgoai/opt/server/hxgoai ../../config/data`
- 运行目录：`/www/wwwroot/hxgoai/opt/server`
- 运行用户：`www`

安全组不要放行 `16888`。

## 5. 网站

新建网站，根目录设为 `/www/wwwroot/hxgoai/web`，PHP 选纯静态。站点配置里的 `server` 换成：

```nginx
root /www/wwwroot/hxgoai/web;
index index.html;
client_max_body_size 20m;

location /api/ {
    proxy_pass http://127.0.0.1:16888;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection $connection_upgrade;
    proxy_read_timeout 300s;
    proxy_buffering off;
}

location /static/ {
    proxy_pass http://127.0.0.1:16888;
}

location = /healthz {
    proxy_pass http://127.0.0.1:16888;
}

location = /readyz {
    proxy_pass http://127.0.0.1:16888;
}

location /
{
    try_files $uri $uri/ /index.html;
}
```

`$connection_upgrade` 要在主配置的 `http` 段里定义。宝塔默认一般已有这段；`nginx -t` 报 unknown variable 时，加到主配置：

```nginx
map $http_upgrade $connection_upgrade {
    default upgrade;
    '' close;
}
```

`/api/` 覆盖 `/api/v1`。在宝塔里给这个站点申请 SSL。
