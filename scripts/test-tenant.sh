#!/usr/bin/env bash
# 多租户回归测试脚本（G-06）
#
# 用法：
#   scripts/test-tenant.sh            #  against 现有开发库（需已导入种子）
#   scripts/test-tenant.sh --fresh    #  从种子新建独立验证库并复制服务端树后运行（推荐，CI 用）
#   scripts/test-tenant.sh --fresh --keep   #  保留验证库与副本，便于排查
#
# --fresh 不触碰开发库、不改开发配置、不影响正在运行的实例：
#   1) 由 storage/data/hotgo-pg.sql 新建独立数据库
#   2) 复制 server 树到临时目录，仅把副本的数据库连接指向验证库
#   3) 在副本内运行测试（测试用相对路径定位 server 根，故天然隔离）
#
# 环境变量（默认对应 docker-compose.pgsql.yaml）：
#   PGHOST=127.0.0.1 PGPORT=5432 PGUSER=postgres PGPASSWORD=hg123456
#   PG_CONTAINER=hotgo-postgres   # 无本地 psql 时回退到 docker exec
#   VERIFY_DB=hotgo_ci_verify
#
# 退出码：0 全部通过；非 0 表示存在失败断言或执行错误。

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PGHOST="${PGHOST:-127.0.0.1}"
PGPORT="${PGPORT:-5432}"
PGUSER="${PGUSER:-postgres}"
PGPASSWORD="${PGPASSWORD:-hg123456}"
PG_CONTAINER="${PG_CONTAINER:-hotgo-postgres}"
VERIFY_DB="${VERIFY_DB:-hotgo_ci_verify}"

FRESH=0
KEEP=0
for arg in "$@"; do
  case "$arg" in
    --fresh) FRESH=1 ;;
    --keep)  KEEP=1 ;;
    -h|--help) sed -n '2,22p' "${BASH_SOURCE[0]}"; exit 0 ;;
    *) echo "未知参数: $arg" >&2; exit 2 ;;
  esac
done

# 测试包清单：多租户隔离、鉴权、租户配置、代码生成、迁移、缓存/集群前置校验、成员逻辑、附件、中间件链路
PKGS=(
  ./internal/consts/
  ./internal/library/addons/...
  ./internal/library/token/
  ./internal/router/
  ./internal/library/hgorm/...
  ./internal/library/casbin/...
  ./internal/library/tenantconf/...
  ./internal/library/hggen/views/
  ./internal/library/migrate/
  ./internal/library/cache/
  ./internal/library/hgrds/pubsub/
  ./internal/websocket/
  ./internal/logic/admin/
  ./internal/logic/sys/
  ./internal/logic/middleware/
  ./internal/global/
  ./internal/library/storager/
  ./internal/cmd/
  ./internal/controller/admin/common/
  ./internal/controller/home/base/
  ./utility/simple/
  ./utility/aikit/...
)

command -v go >/dev/null || { echo "缺少 go" >&2; exit 2; }

# psql_exec：优先本地 psql，否则回退 docker exec（本机开发环境常只在容器内有 psql）
psql_exec() {
  local db="$1"; shift
  if command -v psql >/dev/null; then
    PGPASSWORD="$PGPASSWORD" psql -h "$PGHOST" -p "$PGPORT" -U "$PGUSER" -d "$db" "$@"
  else
    command -v docker >/dev/null || { echo "既无 psql 也无 docker，无法访问数据库" >&2; exit 2; }
    docker exec -i "$PG_CONTAINER" psql -U "$PGUSER" -d "$db" "$@"
  fi
}

WORK="$ROOT/server"
TMPDIR_COPY=""
cleanup() {
  if [[ $KEEP -eq 1 ]]; then
    echo "保留验证库 $VERIFY_DB 与副本 ${TMPDIR_COPY:-无}"
    return
  fi
  [[ -n "$TMPDIR_COPY" ]] && rm -rf "$TMPDIR_COPY"
  if [[ $FRESH -eq 1 ]]; then
    psql_exec postgres -c "DROP DATABASE IF EXISTS $VERIFY_DB;" >/dev/null 2>&1 || true
  fi
}
trap cleanup EXIT

# BSD（macOS）mktemp 只识别以 X 结尾的模板，带 .log 后缀会退化为字面量文件名，
# 首次创建后二次执行报 "File exists"。模板统一以 X 结尾，扩展名由脚本自身维护。
LOG="$(mktemp "${TMPDIR:-/tmp}/tenant-reg-XXXXXX")"

if [[ $FRESH -eq 1 ]]; then
  echo "==> 从种子新建验证库 $VERIFY_DB"
  psql_exec postgres -c "DROP DATABASE IF EXISTS $VERIFY_DB;" >/dev/null
  psql_exec postgres -c "CREATE DATABASE $VERIFY_DB;" >/dev/null
  psql_exec "$VERIFY_DB" -v ON_ERROR_STOP=1 < "$ROOT/server/storage/data/hotgo-pg.sql" >/dev/null
  echo "    种子导入完成"

  TMPDIR_COPY="$(mktemp -d "${TMPDIR:-/tmp}/tenant-ci-server-XXXXXX")"
  cp -a "$ROOT/server/." "$TMPDIR_COPY/"

  # config.yaml 被 gitignore，CI 检出时不存在，需由示例初始化
  CFG="$TMPDIR_COPY/manifest/config/config.yaml"
  if [[ ! -f "$CFG" ]]; then
    cp "$TMPDIR_COPY/manifest/config/config.example.yaml" "$CFG"
    echo "    由 config.example.yaml 初始化副本配置"
  fi

  # 示例配置默认 MySQL，故显式改写活动 link 行为 PG 验证库（不动注释行）。
  # 仅改副本，开发配置与运行实例不受影响。
  # -i.bak 同时兼容 GNU/BSD sed；改写成功后立即删除备份。
  sed -i.bak -E "s#^([[:space:]]*)link: \"(mysql|pgsql):[^\"]*\"#\1link: \"pgsql:$PGUSER:$PGPASSWORD@tcp($PGHOST:$PGPORT)/$VERIFY_DB\"#" "$CFG"
  rm -f "$CFG.bak"
  grep -qE "^[[:space:]]*link: \"pgsql:.*/$VERIFY_DB\"" "$CFG" \
    || { echo "副本数据库连接改写失败" >&2; exit 2; }
  WORK="$TMPDIR_COPY"
  echo "    服务端副本: $WORK"
else
  echo "==> 使用现有开发库运行（不新建数据库）"
fi

echo "==> 运行回归测试"
set +e
# -p 1：所有包共用同一个验证库，包间并行会互相插入/清理租户夹具，
# 让按「全局租户总数」断言的用例（如 tenantconf ST28）随机失败。串行执行保证结果可复现。
( cd "$WORK" && go test "${PKGS[@]}" -p 1 -count=1 -v ) > "$LOG" 2>&1
GO_EXIT=$?
set -e

# 统计断言：排除含 "fail-closed" 的行被 [FAIL] 误命中
PASS=$(grep -c '\[PASS\]' "$LOG" || true)
FAIL=$(grep '\[FAIL\]' "$LOG" | grep -vc 'fail-closed' || true)

echo
echo "================ 结果 ================"
echo "断言 PASS=$PASS  FAIL=$FAIL  (go test exit=$GO_EXIT)"
grep -E '^(ok|FAIL|--- FAIL)' "$LOG" || true

if [[ "$FAIL" != "0" || "$GO_EXIT" != "0" ]]; then
  echo
  echo "---------------- 失败断言 ----------------"
  grep '\[FAIL\]' "$LOG" | grep -v 'fail-closed' || true
  echo
  echo "完整日志: $LOG"
  exit 1
fi

echo "全部通过。完整日志: $LOG"