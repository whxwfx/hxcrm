# M16、M17 后端测试记录

2026-12-30 · Go 1.27.5 · PostgreSQL 18.6 · [通信中心与规则自动化](../controller/phase7.md)

通过 Gin 路由、Fx 装配、用例及实际 PostgreSQL 仓储验证。测试在一次性容器内使用独立 schema、合成业务数据、模拟 IAM 和可计数的模拟渠道。另用本机 TLS 服务验证网关 HTTP 协议。没有拨打真实电话、外发消息或上传实际录音。

## 业务验收

| 专项测试 | 通过的场景 |
| --- | --- |
| TestPilotS06Postgres | 按许可识别来电，跨区无候选，重复流水返回同一记录。录音默认关闭，授权开启后转写失败可手填。回放不含转写，越权导出失败。抽取联系人承诺，模糊日期不能直接审批，补齐日期仅创建一次任务，拒绝另一份草稿后任务数不变 |
| TestPilotDeliveryPostgres | 四个并发派发请求只调用渠道一次。未知结果不能重试，对账获得回执。电话许可不允许发短信，独立短信许可和审批通过后，账户停用期间不会发送，恢复后仅发送一次 |
| TestPilotRevocationPostgres | 拒联、离任和人工接管均取消队列，后台扫描与原请求重试均未外发 |
| TestPilotFailedDispatchPostgres | 未核验账号拒绝预约，未来预约不提前发送。明确失败只能手工重试，含首次最多三次 |
| TestPilotRetentionPostgres | 越区回放、导出均不可用。到期立即拒读，下一轮清除文件并保留会话 |
| TestPilotS05Postgres | 政策发布前不执行。人工确认影响后连续两轮只生成一个核实任务，撤回后不再命中 |
| TestPilotS08Postgres | 不完整数据及未达阈值的修订不触发。新修订达到下降阈值后，重复事件、四路并发和后台重放只创建一个任务。补偿后不重复创建，禁止任务作为触发源 |
| TestPilotPausePostgres | 暂停规则同步取消积压，停用不可继续执行。新指标修订使旧队列失效，后续有效修订只发送一次 |
| TestPilotWindow | 延迟到点命中，时间窗结束即失效 |
| TestPilotExtractPromise | 识别明确说话人和日期，拒绝无标记及多条歧义 |
| TestPilotChannel | HTTPS 方法与路径、凭据和幂等键、查回执、超时、重定向、错误 ID、缺失回执和明确失败 |
| TestPilotConfig | 网关地址、密钥、渠道名单、账号及留存上限校验 |

## 工程验证

- 常规后端测试、带数据库全量竞态检测各有 34 个测试包通过。12 组专项测试在竞态检测下连续 3 轮，共 36 次通过。
- Go list、用例依赖边界、Go vet、编译、Fx 启停及 Swagger 重新生成通过。核对 27 个操作的方法、URL、Bearer、路径参数、请求体及引用定义。
- 独立迁移程序从空库执行至 000013，重复执行无待升级版本。空表可回滚，插入合成规则后回滚脚本拒绝删除业务数据。
- 实际启动服务，healthz、readyz、swagger/doc.json 返回 200。27 个接口未带令牌返回 401，未配置 IAM 时模拟令牌返回 503。进程正常退出。

## 复现

将 IAM_TEST_DSN 指向允许创建 schema 的一次性测试库。默认脚本跳过数据库测试。

```sh
./scripts/test-backend.sh
./scripts/test-backend.sh --with-db --race
go test -mod=readonly -race -count=3 -v -run '^TestPilot' ./internal/app ./internal/usecase/service ./internal/repo/webapi ./config
go vet ./cmd/... ./config/... ./internal/... ./pkg/... ./test/... ./migrations/...
make swagger
make check-doc-paths
```

实地试点还需验证 IAM 数据范围和停用时效、真实渠道的幂等与回执语义、转写来源和录音授权、计费限额及备份清除。测试未验证实际接通率、渠道投递率或语音识别精度。
