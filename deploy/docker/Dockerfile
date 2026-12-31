# ##############################################
# HXGOAI 后端镜像（容器内运行，Alpine / musl）
# 构建上下文为仓库根目录:
#   docker build -f deploy/docker/Dockerfile -t hxgoai-app .
# 或直接使用 docker-compose (见 deploy/docker-compose/)
#
# 不要把这里打出的二进制拷到 Debian / 宝塔宿主机上跑。
# 它动态链接 musl，Debian 13 只有 glibc，启动会报 not found。
# 宿主机部署用 deploy/docker/Dockerfile.host。
# ##############################################

# ---------- 构建阶段 ----------
FROM golang:1.27.5-alpine AS builder

WORKDIR /src

# 先复制依赖清单，利用 Docker 层缓存
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN mkdir -p /src/static && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/hxgoai ./cmd/app && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

# ---------- 运行阶段 ----------
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata wget && \
    addgroup -S app && adduser -S app -G app

# 目录布局: 默认配置目录是 ../../config/data，
# 工作目录放在 /app/opt/server，相对路径解析到 /app。
# /static 映射进程工作目录下的 static/。
WORKDIR /app/opt/server

COPY --from=builder /out/hxgoai ./hxgoai
COPY --from=builder /out/migrate ./migrate
COPY --from=builder /src/static ./static

RUN mkdir -p /app/config/data /app/logs /app/uploads ./static && chown -R app:app /app
USER app

EXPOSE 8080

# /healthz 始终注册。启动迁移需要一段时间。
HEALTHCHECK --interval=30s --timeout=3s --start-period=40s --retries=5 \
  CMD wget -qO- "http://127.0.0.1:${SERVER_PORT:-8080}/healthz" || exit 1

ENTRYPOINT ["./hxgoai"]
CMD ["../../config/data"]
