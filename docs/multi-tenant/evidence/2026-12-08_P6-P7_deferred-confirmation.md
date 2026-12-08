# P6-01 / P7 DEFERRED 用户书面确认记录

> 记录日期：2026-12-08
> 关联 Goal：`HG-MT-2026Q4-R2`

## 确认内容

用户于 2026-12-08 通过交互确认选择：**「书面确认两者 DEFERRED」**，即：

1. **P6-01 停止双写**（物理删除 `hg_admin_member` 冗余凭据列 username/mobile/password_hash/
   salt/password_reset_token）：因属**破坏性、不可逆**变更且需稳定一个发布周期与完整备份，
   确认为 **DEFERRED**。已备迁移 `storage/data/migrate/p11_drop_member_credentials_{pgsql,mysql}.sql.disabled`
   （默认不加载，含启用前置确认清单与 RAISE 守卫），待条件就绪由 DBA 明确启用。

2. **P7 上线门禁**（备份、预发迁移演练、监控告警、smoke、回滚演练、24h 观察）：
   因当前**缺少预发/生产环境**，确认为 **DEFERRED**。已预置可执行产物：
   - `docs/multi-tenant/p7-checklist.md`（六项检查表 + 命令 + 证据路径）
   - `docs/multi-tenant/p7-alert-rules.yaml`（监控告警规则模板）
   - `scripts/backup-db.sh` / `scripts/smoke-tenant.sh` / `scripts/rollback-drill.sh`

## 对 Goal 状态的影响（按计划 §4 / §13）

计划 §4 DoD-8 与 §13 明确：**P7 因无环境只能由用户书面确认 DEFERRED；此时 Goal 状态保持
`IN_PROGRESS`，不得标记完成。** 因此本次确认的作用是：

- 允许将 P6-01、P7 在 §8 与 §14 标记为 `DEFERRED`（而非 `TODO`/未决）；
- 允许 §15 中「P7…（或书面 DEFERRED）」「§14 全部 DONE 或明确 DEFERRED」两项据实勾选；
- **不改变 Goal 的 `IN_PROGRESS` 状态**：取得预发/生产环境后仍需补做 P7 六项门禁方可收口。

## 复现与补做入口

```bash
# 环境就绪后：
# 1) 备份
PG_CONTAINER=hotgo-postgres DB=<库名> OUT=/backup bash scripts/backup-db.sh
# 2) smoke
BASE=http://<host> ADMIN_USER=admin ADMIN_PASS=<加密密码> bash scripts/smoke-tenant.sh
# 3) 回滚演练
BASE=http://<host> ADMIN_PASS=<加密密码> bash scripts/rollback-drill.sh
# 4) 迁移演练 / 监控 / 24h 观察：见 p7-checklist.md
```
