# Docker Compose 部署

配置加载、启动顺序见 [../README.md](../README.md)。这里只写 Compose 怎么起、怎么停、怎么查。

当前后端迁移要求 PostgreSQL。精简版和完整版都带 PostgreSQL。旧的 SQLite / MySQL 编排无法完成启动。

## 目录

```text
deploy/
├── docker/
│   ├── Dockerfile            # 后端容器镜像（Alpine）
│   ├── Dockerfile.host       # 宿主机静态二进制
│   ├── build-host.sh
│   └── frontend.Dockerfile   # 前端构建 + Nginx
└── docker-compose/
    ├── docker-compose.lite.yml
    ├── config.lite.env.example
    ├── docker-compose.full.yml
    ├── config.full.env.example
    └── nginx/nginx.conf
```

容器内工作目录是 `/app/opt/server`，配置目录参数是 `../../config/data`，对应 `/app/config/data`。Compose 把本目录的 `config.*.env` 挂到这个位置。

启动前确保容器用户 `app` 可以读写挂载的 `/app/logs`（宿主机仓库根目录下的 `logs/`）。日志文件无法创建时，后端会以非零状态退出。

## 精简版

后端 + PostgreSQL + 前端 Nginx。缓存和消息队列走进程内内存。

```bash
cd deploy/docker-compose
cp config.lite.env.example config.lite.env
# 按需修改 config.lite.env 里的数据库密码
docker compose -f docker-compose.lite.yml up -d --build
```

密码也可写在同级 `.env`：

```bash
POSTGRES_PASSWORD=change_me_postgres
HTTP_PORT=80
```

`DATABASE_DSN` 由 Compose 用同一密码注入，优先级高于 `config.lite.env`。

## 完整版

后端 + PostgreSQL + Redis + RabbitMQ + 前端。缓存走 Redis，消息队列走 RabbitMQ。

默认仍用 `SERVER_MODE=debug`，方便本机一条命令拉起。要按生产约束跑时，改 `config.full.env`：

- `SERVER_MODE=release`
- 替换样本数据库口令
- 禁止 `DATABASE_DEBUG_SQL_ENABLED=true`

```bash
cd deploy/docker-compose
cp config.full.env.example config.full.env
docker compose -f docker-compose.full.yml up -d --build
```

可选 `.env`：

```bash
POSTGRES_PASSWORD=change_me_postgres
RABBITMQ_DEFAULT_PASS=change_me_rabbit
# REDIS_PASSWORD=change_me_redis
HTTP_PORT=80
```

`DATABASE_DSN`、`CACHE_PASSWORD`、`MQ_URL` 由环境变量注入后端。

## 启动后访问

| 服务 | 地址 |
| --- | --- |
| Web 前端 | http://localhost |
| 存活检查 | http://localhost/healthz |
| 就绪检查 | http://localhost/readyz |
| 后端 API | http://localhost/api/v1/... |
| Catalog 示例 | http://localhost/api/v1/catalog-entry?id=entry-1 |
| RabbitMQ 管理 | 取消 `docker-compose.full.yml` 中 15672 端口注释后访问 http://localhost:15672 |

## 服务说明

### app

- `deploy/docker/Dockerfile`，Go 1.27 多阶段构建，非 root 用户
- 入口加载配置后启动 HTTP 和后台任务
- 健康检查：`GET /healthz`
- 日志挂到仓库根目录 `logs/`
- 静态路由映射工作目录下的 `static/`

### postgres / redis / rabbitmq

- 默认不向宿主机暴露端口
- 需要本机调试时，取消对应 `ports` 注释
- 数据在 `postgres-data`、`redis-data`、`rabbitmq-data`

### nginx

后端默认忽略客户端转发头。两套 Compose 将 Nginx 的固定地址传入 `SERVER_TRUSTED_PROXIES`。完整版使用 `172.30.91.10`，精简版使用 `172.30.92.10`，默认子网均为对应的 `/24`。如与现有网络冲突，在 Compose 的环境文件中同时指定 `HXGOAI_SUBNET` 和该子网内空闲的 `HXGOAI_NGINX_IP`。已有部署切换子网前需安排网络重建窗口，保留数据卷。

单独部署时只配置直接连接后端的可信代理 IP 或 CIDR，多个地址用逗号分隔。Nginx 用直连地址重建转发头。若前方还有负载均衡器，需先在入口限定可信来源并验证最终客户端地址。

- `frontend.Dockerfile` 执行 `npm ci && npm run build`
- `/api/`、`/static/`、`/healthz`、`/readyz` 反代到 `app:8080`
- 其余请求走前端 SPA

## 常用命令

```bash
# 重新构建后端
docker compose -f docker-compose.full.yml up -d --build app

# 查看后端最近写入的日志文件和 Nginx 日志
tail -n 100 "$(ls -t ../../logs/app-*.log | head -n 1)"
docker compose -f docker-compose.full.yml logs -f nginx

# 停止并保留数据卷
docker compose -f docker-compose.full.yml down

# 停止并删除数据卷（会清空数据库、缓存、消息和上传文件）
docker compose -f docker-compose.full.yml down -v
```

精简版把文件名换成 `docker-compose.lite.yml`。
