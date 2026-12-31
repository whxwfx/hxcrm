# Kubernetes 参考清单

这是参考清单，没有在真实集群里验证过（只检查了 YAML 语法）。按集群调整命名空间、域名、镜像、网段和资源。

```bash
kubectl apply -f namespace.yaml
# 用密钥管理系统创建 Secret hxgoai-secrets（字段见 secret.example.yaml）和 hxgoai-metrics-token
kubectl apply -f migrate-job.yaml && kubectl -n hxgoai wait --for=condition=complete job/hxgoai-migrate --timeout=120s
kubectl apply -k .                      # configmap、deployment、service、hpa、pdb、networkpolicy、ingress
kubectl apply -f servicemonitor.yaml    # 需要 Prometheus Operator
```

要点：

- 迁移 Job 使用 `./migrate`，读取 `DATABASE_DSN`。应用进程启动时仍会再跑一遍幂等迁移。迁移角色和应用角色可以分开。
- Pod 安全：非 root、只读根文件系统、丢弃全部能力、`RuntimeDefault` seccomp；命名空间启用 `restricted` 策略。日志和临时目录挂 `emptyDir`。
- `SERVER_TRUSTED_PROXIES` 必须只包含 Ingress 控制器的地址。ingress-nginx 保持默认的 `use-forwarded-headers: "false"`。
- `/metrics` 在单独的端口（9090）上，只允许 `monitoring` 命名空间访问。`release` 模式监听非回环地址时必须配置 `METRICS_TOKEN`。
- 滚动升级：`maxUnavailable: 0`，就绪探针是 `/readyz`，存活探针是 `/healthz`，终止宽限期 45 秒，覆盖 30 秒优雅停机。
- 服务进程只跑 HTTP 和后台任务。
