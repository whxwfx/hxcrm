# 部署说明

本目录放运行资产：宿主机二进制、容器镜像、Compose 编排。当前进程要求 **PostgreSQL**。

| 文件 | 用途 |
| --- | --- |
| [deploy.md](./deploy.md) | Debian / 宝塔宿主机：编译、目录、配置、守护进程、Nginx |
| [docker/](./docker/) | 后端镜像、宿主机交叉编译、前端 Nginx 镜像 |
| [docker-compose/](./docker-compose/README.md) | 本机或单机 Compose：精简版、完整版 |
| [k8s/](./k8s/README.md) | Kubernetes 参考清单。只检查了 YAML 语法，没有在真实集群里验证 |
| [config.env.example](./config.env.example) | 宿主机 `config/data/config.env` 样本。复制后改连接信息 |

本地开发启动见仓库根目录 `README.md`。这里只写部署态。

## 三种跑法

| 方式 | 适用 | 数据库 | 缓存 | 消息队列 |
| --- | --- | --- | --- | --- |
| 宿主机二进制 | 宝塔 / Debian，程序不进容器 | 本机 PostgreSQL | Redis 或内存 | 可省略。写成 RabbitMQ 后连不上则启动失败 |
| Compose 精简版 | 单机体验、联调 | 容器内 PostgreSQL | 进程内内存 | 进程内内存 |
| Compose 完整版 | 单机接近生产 | 容器内 PostgreSQL | Redis | RabbitMQ |

`SERVER_MODE=release` 时禁止数据库 SQL 调试，并拒绝示例口令。`metrics.addr` 监听非回环地址时必须配置 `METRICS_TOKEN`。

## 配置

进程只在启动时读一次配置，不监听文件变化。

1. 第一个命令行参数是配置目录。省略时默认 `config/data`。容器和宝塔从 `opt/server` 启动，因此显式传入 `../../config/data`。
2. 读取该目录下的 `config.env`（`KEY=VALUE`）。
3. **已经存在的环境变量优先**，不会被文件覆盖。
4. 未出现的键用代码默认值。
5. `--port` 可覆盖监听端口。

键名由结构路径把 `.` 换成 `_` 并大写，例如 `server.port` → `SERVER_PORT`。

工作目录决定相对路径。容器和宝塔都把程序放在项目根下的 `opt/server`，因此：

- 配置目录：启动参数传入 `../../config/data`。省略参数时，进程默认读工作目录下的 `config/data`
- 日志：`../../logs`
- 静态文件：进程把 `/static` 映射到工作目录旁的 `static/`。从 `opt/server` 启动时，这个相对路径是 `static`，对应项目根下的 `opt/server/static`。宿主机部署时把 `static` 放在 `opt/server` 里，或从项目根启动并改配置目录参数。

推荐始终显式传入配置目录，并固定工作目录。

### 启动前必须具备

| 项 | 要求 |
| --- | --- |
| `DATABASE_DSN` | PostgreSQL。`postgres://`、`postgresql://` 或 `host=` 形式。SQLite 与无法识别的 DSN 会在打开数据库时失败 |
| `CACHE_ENABLED` | `memory` 或 `redis`。写成 Redis 但连不上时启动失败 |
| `MQ_URL` | `memory` 或 `amqp://...`。写成 RabbitMQ 但在 `MQ_CONNECT_TIMEOUT` 内连不上时启动失败 |
| `SERVER_MODE=release` | 替换示例数据库口令；禁止 `DATABASE_DEBUG_SQL_ENABLED=true` |

缓存：`CACHE_ENABLED=memory` 或 `redis`。`CACHE_DB` 选择 Redis 库编号，默认 0。消息队列：`MQ_URL=memory` 或 `amqp://...`。

`DATABASE_DRIVER` 会读入配置，真正选库看 DSN 前缀。

## 命令行

服务进程是 `cmd/app`。它加载配置后启动 HTTP 和后台任务。独立迁移入口是 `cmd/migrate`，读取 `DATABASE_DSN`，只执行正向迁移。

```bash
# 仓库根目录，本地
go run ./cmd/app ./config/data

# 已编译二进制。工作目录为项目根下的 opt/server
./hxgoai ../../config/data

# 覆盖端口
./hxgoai ../../config/data --port 16888

# 独立迁移
DATABASE_DSN='postgres://...' go run ./cmd/migrate
```

### 进程控制

| 信号 | 效果 |
| --- | --- |
| Ctrl+C / SIGTERM | 停止整个应用 |

关停顺序：先停 HTTP，再停调度器、事件总线和消息队列，最后关缓存和数据库连接。启动超时与关停超时默认都是 30 秒。

## 启动顺序

进程按下面顺序起来。任一步失败则启动失败，不会进入可服务状态。

1. 读配置并校验最小结构（server / database / cache / mq / eventbus / logger）。
2. 打开 PostgreSQL。连不上则退出。
3. 迁移：启动时执行嵌入的 `migrations/*.up.sql`。设置 `MIGRATIONS_DIR` 时改为从该目录读取。
4. 注册调度方法，并加载已启用的定时任务。
5. 注册 HTTP 路由。`/healthz` 与 `/readyz` 始终注册。`DOCS_ENABLED=true` 时再挂 `/swagger`。
6. 连接消息队列，启动事件总线并注册处理器。
7. 加载已启用的定时任务，启动调度器。
8. 监听 `SERVER_HOST:SERVER_PORT`。`SERVER_HOST` 为空时监听所有地址。
9. 全部组件就绪后，向标准输出打印启动画面。终端里播放动画，非终端只打印最终画面。

健康检查：

- 存活：`GET /healthz`
- 就绪：`GET /readyz`
- 事件中心：`GET /api/v1/events/health`

根路径没有 `/health`。

## 构建入口

本机有 Go 1.27+ 时，宿主机静态二进制：

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w" -o hxgoai ./cmd/app
```

本机没有 Go 时：

```bash
bash deploy/docker/build-host.sh
```

容器镜像从仓库根目录构建，见 [docker-compose/README.md](./docker-compose/README.md)。`deploy/docker/Dockerfile` 打出的是 Alpine 容器镜像，不要把里面的二进制拷到 Debian 宿主机。
