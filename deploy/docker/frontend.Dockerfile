# ##############################################
# Web 前端镜像（静态资源 + Nginx 反向代理）
# 构建上下文为仓库根目录:
#   docker build -f deploy/docker/frontend.Dockerfile -t hxgoai-web .
# 或直接使用 docker-compose (见 deploy/docker-compose/)
# ##############################################

# ---------- 前端构建阶段 ----------
# Node 22 与本地开发环境一致（npm 10.9+）；node:20 自带的 npm 10.8.x
# 处理新版 lockfile 时存在 arborist 已知 bug（edgesOut 空指针）
FROM node:22-alpine AS builder

WORKDIR /src

# .npmrc (legacy-peer-deps=true) 必须在 npm ci 前就位，否则严格的
# peer 依赖校验会因 umi 的版本声明冲突而失败
COPY frontend/web/.npmrc frontend/web/package.json frontend/web/package-lock.json ./
RUN npm ci --no-audit --no-fund

COPY frontend/web/ .
RUN npm run build

# ---------- Nginx 运行阶段 ----------
FROM nginx:1.27-alpine

COPY --from=builder /src/dist /usr/share/nginx/html

EXPOSE 80

# nginx 配置由 docker-compose 挂载覆盖:
#   ./nginx/nginx.conf:/etc/nginx/nginx.conf:ro
