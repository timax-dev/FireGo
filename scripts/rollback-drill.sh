#!/usr/bin/env bash
# 多租户上线门禁 P7-05：回滚演练
#
# 演练目标（在预发环境执行，非生产）：
#   1. 应用回滚到上一发布版本（镜像/二进制），验证登录、列表、详情、导出可用；
#   2. 缓存/订阅恢复（重启 Redis 观察自动重连与全量兜底日志）；
#   3. P3 后回滚守卫：`authMembership.model=member` 启动应被拒（邀请表存在）。
#
# 用法：
#   BASE=<URL> ADMIN_USER=... ADMIN_PASS=... bash scripts/rollback-drill.sh
#
# 本脚本在无环境时只打印演练清单，不执行危险操作（安全默认）。
set -uo pipefail

BASE="${BASE:-}"
ADMIN_USER="${ADMIN_USER:-admin}"
ADMIN_PASS="${ADMIN_PASS:-}"

if [[ -z "$BASE" || -z "$ADMIN_PASS" ]]; then
  cat >&2 <<'EOF'
用法: BASE=<URL> ADMIN_USER=admin ADMIN_PASS=... bash scripts/rollback-drill.sh

演练清单（在预发执行）：
  A. 备份当前库（scripts/backup-db.sh）
  B. 部署上一版本（镜像 tag / 二进制），启动
  C. 验证：GET /admin/site/accountLogin 登录 → /member/info → /member/list → /tenant/export（导出）均 code=0
  D. 重启 Redis，观察应用日志出现「pubsub 订阅中断，将重连」「重连兜底」且功能恢复
  E. 把 authMembership.model 改为 member 启动，应被启动守卫拒绝（P3 不可逆边界）并记 Fatal
  F. 记录：时间、版本、每步结果、日志片段
EOF
  exit 2
fi

echo "==> 回滚演练（预发）：$BASE"
echo "请按清单 A–F 逐步执行并记录；脚本提供关键只读校验："

curl -s -X POST "$BASE/admin/site/accountLogin" -H 'Content-Type: application/json' \
  -d "{\"username\":\"$ADMIN_USER\",\"password\":\"$ADMIN_PASS\",\"isLock\":true}" \
  | head -c 400
echo
echo "（完整演练需人工按清单 A–F 执行并记录证据）"
