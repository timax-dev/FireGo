# P7 上线门禁检查表（需预发/生产环境执行）

> 状态：**DEFERRED**（当前无预发/生产环境）。取得环境后按本表逐项执行并回填证据。
> 本文件与 `scripts/` 下的脚本、`p7-alert-rules.yaml` 已预置，环境就绪即可直接执行。

## 前置

- [ ] 确认目标环境（预发/生产）与访问方式
- [ ] 确认 `system.isCluster` 与 `cache.adapter=redis` 配置正确
- [ ] 确认 `multiTenant.enable=true`、`authMembership.model=account`

## P7-01 数据库完整备份

```bash
PG_CONTAINER=hotgo-postgres DB=<库名> OUT=/backup bash scripts/backup-db.sh
```

- [ ] 备份文件 + `.sha256` 生成
- [ ] `pg_restore --list` 校验通过
- [ ] 记录：时间、文件路径、大小、校验和 → `evidence/<date>_P7-01_backup.log`

## P7-02 预发迁移演练与数据核对

- [ ] 在预发副本库执行 `migrate`（启动或手工）
- [ ] 逐租户抽样核对（成员/订单/附件/日志归属）
- [ ] 记录演练报告 → `evidence/<date>_P7-02_migration-drill.log`

## P7-03 监控告警配置

- [ ] 接入 `docs/multi-tenant/p7-alert-rules.yaml` 到 Alertmanager/Loki ruler
- [ ] 验证：制造一次登录失败突增，观察告警触发
- [ ] 记录告警配置/截图 → `evidence/<date>_P7-03_alerts.log`

## P7-04 smoke（真实 HTTP）

```bash
BASE=http://<host> ADMIN_USER=admin ADMIN_PASS=<加密密码> \
  TENANT_USER=<租户用户> TENANT_PASS=<加密密码> bash scripts/smoke-tenant.sh
```

- [ ] 平台登录、租户登录、我的租户、选择/切换、列表、详情、导出、附件、登出均 code=0
- [ ] 记录 → `evidence/<date>_P7-04_smoke.log`

## P7-05 回滚演练

```bash
BASE=http://<host> ADMIN_PASS=<加密密码> bash scripts/rollback-drill.sh
```

- [ ] 应用回滚上一版本，核心功能可用
- [ ] 缓存/订阅恢复（重启 Redis，观察重连+全量兜底日志）
- [ ] P3 后把 `authMembership.model=member` 启动 → 被守卫拒绝（Fatal）
- [ ] 记录 → `evidence/<date>_P7-05_rollback.log`

## P7-06 24 小时观察

- [ ] 观察错误日志、慢查询、审计告警、登录失败、订阅重连
- [ ] 记录抽查结果 → `evidence/<date>_P7-06_observe.log`

## 收口条件

全部勾选且证据归档后，将 `docs/multi-tenant/05-goal-plan.md` §8 P7 六项与 §14 P7 行改为
`DONE`，§15 最后两项勾选，Goal 方可标记完成。
