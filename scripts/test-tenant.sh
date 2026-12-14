#!/usr/bin/env bash
# 多租户回归测试脚本（G-06 / UPG-A3-02 加固）
#
# 用法：
#   scripts/test-tenant.sh --list-packages     # 打印自动发现的测试包/排除项（不连数据库、无副作用）
#   scripts/test-tenant.sh --fresh             # 从种子新建独立验证库并复制服务端树后运行（推荐，CI 用）
#   scripts/test-tenant.sh --fresh --keep      # 保留验证库与副本，便于排查
#   scripts/test-tenant.sh --allow-dev-db      # 显式确认写入现有开发库并运行（会改动开发库数据）
#
# 测试包自动发现：扫描 server/ 下包含 *_test.go 的目录（排除 .temp/vendor/storage/node_modules 等），
# 再减去显式 EXCLUDED_TEST_PACKAGES（每项必须写原因）。
#
# --fresh 不触碰开发库、不改开发配置、不影响正在运行的实例：
#   1) 校验 VERIFY_DB 名称安全（必须含 verify 或 test，大小写不敏感）
#   2) preflight 检查 PostgreSQL 与 Redis 可达
#   3) 由 storage/data/hotgo-pg.sql 新建独立数据库
#   4) 复制 server 树到临时仓库层级，仅把副本的数据库连接指向验证库（仓库级文档以只读链接复用同源上下文）
#   5) 在副本内运行测试（测试用相对路径定位 server 根，故天然隔离）
#
# 环境变量（默认对应 docker-compose.pgsql.yaml）：
#   PGHOST=127.0.0.1 PGPORT=5432 PGUSER=postgres PGPASSWORD=hg123456
#   PG_CONTAINER=hotgo-postgres   # 无本地 psql 时回退到 docker exec
#   VERIFY_DB=hotgo_ci_verify     # 必须包含 verify 或 test（大小写不敏感）
#   REDIS_HOST=127.0.0.1 REDIS_PORT=6379 REDIS_CONTAINER=
#
# 结构化报告：仓库根目录 .temp/test-tenant-report.json（.temp/ 已忽略）
#
# 退出码：
#   0 全部通过（断言全过且 FAIL=0、SKIP=0、go test exit=0）
#   1 存在失败断言/SKIP 或 go test 非 0
#   2 参数/安全护栏/preflight/前置环境错误（未写库）

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PGUSER_EXPLICIT="${PGUSER+x}"
PGPASSWORD_EXPLICIT="${PGPASSWORD+x}"
PGHOST="${PGHOST:-127.0.0.1}"
PGPORT="${PGPORT:-5432}"
PGUSER="${PGUSER:-postgres}"
PGPASSWORD="${PGPASSWORD:-hg123456}"
PG_CONTAINER="${PG_CONTAINER:-hotgo-postgres}"
VERIFY_DB="${VERIFY_DB:-hotgo_ci_verify}"
REDIS_HOST="${REDIS_HOST:-127.0.0.1}"
REDIS_PORT="${REDIS_PORT:-6379}"
REDIS_CONTAINER="${REDIS_CONTAINER:-}"

FRESH=0
KEEP=0
ALLOW_DEV_DB=0
LIST_PACKAGES=0

usage() {
  sed -n '2,31p' "${BASH_SOURCE[0]}"
}

for arg in "$@"; do
  case "$arg" in
    --fresh) FRESH=1 ;;
    --keep)  KEEP=1 ;;
    --allow-dev-db) ALLOW_DEV_DB=1 ;;
    --list-packages) LIST_PACKAGES=1 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "未知参数: ${arg}（使用 --help 查看用法）" >&2; exit 2 ;;
  esac
done

# 显式排除的测试包：格式 "<相对 server 的包路径>|<原因>"，每项必须写明排除原因。
# internal/library/location：测试直接访问第三方公网地理编码/IP 归属 API（restapi.amap.com /
# whois.pconline.com.cn）且默认读取本地 ip 库文件，离线或限流环境不稳定，属特殊网络环境依赖；
# 本地需要时请单独进入 server 目录执行 go test ./internal/library/location/。
EXCLUDED_TEST_PACKAGES=(
  "internal/library/location|依赖第三方公网地理编码 API 与本地 ip 库文件，离线/限流环境不稳定，显式排除出离线回归门禁"
  "internal/library/network/tcp|测试固定监听 :8002 且仅 sleep 1s 等待服务启动、用例结束不关闭监听，实测偶发 connection refused/端口竞态，属特殊端口与时序环境依赖"
)

# discover_test_packages：确定性扫描 server/ 下包含 *_test.go 的包目录（相对 server 根，不含 ./ 前缀）。
discover_test_packages() {
  (
    cd "$ROOT/server" || exit 1
    find . -type f -name '*_test.go' \
      -not -path './.temp/*' \
      -not -path './vendor/*' \
      -not -path './storage/*' \
      -not -path './node_modules/*' \
      -not -path './.git/*' \
      -print | while IFS= read -r file; do
        dir="$(dirname "$file")"
        dir="${dir#./}"
        [[ -z "$dir" ]] && dir="."
        printf '%s\n' "$dir"
      done | LC_ALL=C sort -u
  )
}

ALL_PACKAGES=()
while IFS= read -r pkg; do
  [[ -n "$pkg" ]] && ALL_PACKAGES+=("$pkg")
done < <(discover_test_packages)

PACKAGES=()
EXCLUDED_PATHS=()
EXCLUDED_REASONS=()
for pkg in "${ALL_PACKAGES[@]}"; do
  excluded=0
  for entry in "${EXCLUDED_TEST_PACKAGES[@]}"; do
    epath="${entry%%|*}"
    ereason="${entry#*|}"
    if [[ "$pkg" == "$epath" || "$pkg" == "$epath/"* ]]; then
      excluded=1
      EXCLUDED_PATHS+=("$pkg")
      EXCLUDED_REASONS+=("$ereason")
      break
    fi
  done
  if [[ "$excluded" -eq 0 ]]; then
    PACKAGES+=("$pkg")
  fi
done

if [[ "$LIST_PACKAGES" -eq 1 ]]; then
  echo "将执行测试包（${#PACKAGES[@]}）："
  for pkg in "${PACKAGES[@]}"; do
    if [[ "$pkg" == "." ]]; then
      echo "  ./"
    else
      echo "  ./$pkg/"
    fi
  done
  echo "显式排除测试包（excluded，${#EXCLUDED_PATHS[@]}）："
  if [[ "${#EXCLUDED_PATHS[@]}" -eq 0 ]]; then
    echo "  （无）"
  else
    for i in "${!EXCLUDED_PATHS[@]}"; do
      echo "  [excluded] ${EXCLUDED_PATHS[$i]} — 原因：${EXCLUDED_REASONS[$i]}"
    done
  fi
  exit 0
fi

# 安全护栏 1：VERIFY_DB 名称必须包含 verify 或 test（大小写不敏感），且为合法标识符。
VERIFY_DB_LOWER="$(printf '%s' "$VERIFY_DB" | tr '[:upper:]' '[:lower:]')"
if [[ ! "$VERIFY_DB_LOWER" =~ (verify|test) ]]; then
  echo "拒绝执行：VERIFY_DB=$VERIFY_DB 名称不安全，必须包含 verify 或 test（大小写不敏感），例如 hotgo_ci_verify" >&2
  exit 2
fi
if [[ ! "$VERIFY_DB" =~ ^[A-Za-z_][A-Za-z0-9_]*$ ]]; then
  echo "拒绝执行：VERIFY_DB=$VERIFY_DB 含非法字符（仅允许字母/数字/下划线，且不以数字开头）" >&2
  exit 2
fi

# 安全护栏 2：非 --fresh 模式必须显式 --allow-dev-db，避免误写开发库。
if [[ "$FRESH" -eq 0 && "$ALLOW_DEV_DB" -eq 0 ]]; then
  echo "拒绝执行：未指定 --fresh 会直接使用当前配置的开发库并写入/清理测试夹具。" >&2
  echo "如确认在现有开发库运行，请显式追加 --allow-dev-db；推荐改用：bash scripts/test-tenant.sh --fresh" >&2
  exit 2
fi
if [[ "$FRESH" -eq 0 ]]; then
  echo "[WARN] 使用现有开发库运行（--allow-dev-db 已确认，将写入并清理测试数据，请先确认库可丢弃）"
fi

command -v go >/dev/null || { echo "缺少 go" >&2; exit 2; }

# psql_exec：优先本地 psql，否则回退 docker exec（本机开发环境常只在容器内有 psql）。
resolve_pg_container() {
  command -v docker >/dev/null 2>&1 || return 1
  if [[ -n "$PG_CONTAINER" ]] && docker exec "$PG_CONTAINER" true >/dev/null 2>&1; then
    printf '%s\n' "$PG_CONTAINER"
    return 0
  fi
  local name
  name="$(docker ps --format '{{.Names}}' 2>/dev/null | grep -i 'postgres' | head -n 1 || true)"
  if [[ -n "$name" ]]; then
    printf '%s\n' "$name"
    return 0
  fi
  return 1
}

# 未显式传入 PGUSER/PGPASSWORD 时，从运行中的 PostgreSQL 容器自动发现本机凭据；
# 显式环境变量始终优先，避免写死任何本地凭据。
if command -v docker >/dev/null 2>&1; then
  if resolved_pg="$(resolve_pg_container)"; then
    if [[ -z "${PGUSER_EXPLICIT:-}" ]]; then
      detected_user="$(docker exec "$resolved_pg" printenv POSTGRES_USER 2>/dev/null | tr -d '\r' || true)"
      [[ -n "$detected_user" ]] && PGUSER="$detected_user"
    fi
    if [[ -z "${PGPASSWORD_EXPLICIT:-}" ]]; then
      detected_pass="$(docker exec "$resolved_pg" printenv POSTGRES_PASSWORD 2>/dev/null | tr -d '\r' || true)"
      [[ -n "$detected_pass" ]] && PGPASSWORD="$detected_pass"
    fi
  fi
fi

# 导出给 go test 内的 PostgreSQL 集成用例（migrate/boot 等按 PG* 环境变量构建连接）。
export PGHOST PGPORT PGUSER PGPASSWORD

# preflight：在任何写库/建库前检查 PostgreSQL 与 Redis 可达，失败输出修复命令并退出 2。
if [[ ! -f "$ROOT/scripts/preflight.sh" ]]; then
  echo "缺少 scripts/preflight.sh，无法确认 PostgreSQL/Redis 前置" >&2
  exit 2
fi
if ! env \
  PGHOST="$PGHOST" PGPORT="$PGPORT" PGUSER="$PGUSER" PGPASSWORD="$PGPASSWORD" PG_CONTAINER="$PG_CONTAINER" \
  REDIS_HOST="$REDIS_HOST" REDIS_PORT="$REDIS_PORT" REDIS_CONTAINER="$REDIS_CONTAINER" \
  bash "$ROOT/scripts/preflight.sh"; then
  echo "前置检查失败（PostgreSQL/Redis 不可达），已中止，未执行任何数据库写入" >&2
  exit 2
fi

psql_exec() {
  local db="$1"; shift
  if command -v psql >/dev/null; then
    PGPASSWORD="$PGPASSWORD" psql -h "$PGHOST" -p "$PGPORT" -U "$PGUSER" -d "$db" "$@"
  else
    command -v docker >/dev/null || { echo "既无 psql 也无 docker，无法访问数据库" >&2; exit 2; }
    local container
    container="$(resolve_pg_container)" || {
      echo "既无本地 psql，也未找到运行中的 PostgreSQL 容器（PG_CONTAINER=${PG_CONTAINER}）" >&2
      exit 2
    }
    docker exec -i "$container" psql -U "$PGUSER" -d "$db" "$@"
  fi
}

# now_ms：毫秒时间戳，兼容 Linux/BSD。
now_ms() {
  local ns
  ns="$(date +%s%N 2>/dev/null || true)"
  if [[ "$ns" =~ ^[0-9]+$ ]] && [[ "${#ns}" -ge 16 ]]; then
    echo $((10#$ns / 1000000))
    return
  fi
  if command -v perl >/dev/null 2>&1; then
    perl -MTime::HiRes=time -e 'printf "%d\n", time()*1000'
    return
  fi
  echo $(( $(date +%s) * 1000 ))
}

WORK="$ROOT/server"
TMPDIR_COPY=""
FRESH_CREATED=0
cleanup() {
  local rc=$?
  trap - EXIT
  set +e
  if [[ "$KEEP" -eq 1 ]]; then
    echo "保留验证库 $VERIFY_DB 与副本 ${TMPDIR_COPY:-无}"
  else
    [[ -n "$TMPDIR_COPY" ]] && rm -rf "$TMPDIR_COPY"
    if [[ "$FRESH" -eq 1 && "$FRESH_CREATED" -eq 1 ]]; then
      psql_exec postgres -c "DROP DATABASE IF EXISTS $VERIFY_DB;" >/dev/null 2>&1
    fi
  fi
  exit "$rc"
}
trap cleanup EXIT

# BSD（macOS）mktemp 只识别以 X 结尾的模板，带 .log 后缀会退化为字面量文件名，
# 首次创建后二次执行报 "File exists"。模板统一以 X 结尾，扩展名由脚本自身维护。
LOG="$(mktemp "${TMPDIR:-/tmp}/tenant-reg-XXXXXX")"
START_MS="$(now_ms)"

if [[ "$FRESH" -eq 1 ]]; then
  echo "==> 从种子新建验证库 $VERIFY_DB"
  psql_exec postgres -c "DROP DATABASE IF EXISTS $VERIFY_DB;" >/dev/null
  psql_exec postgres -c "CREATE DATABASE $VERIFY_DB;" >/dev/null
  FRESH_CREATED=1
  psql_exec "$VERIFY_DB" -v ON_ERROR_STOP=1 < "$ROOT/server/storage/data/hotgo-pg.sql" >/dev/null
  echo "    种子导入完成"

  TMPDIR_COPY="$(mktemp -d "${TMPDIR:-/tmp}/tenant-ci-repo-XXXXXX")"
  mkdir -p "$TMPDIR_COPY/server"
  cp -a "$ROOT/server/." "$TMPDIR_COPY/server/"
  # 保持仓库层级：复制 server 树，并以只读符号链接复用仓库级文档/skills/脚本，
  # 使 doctor DOC-01 与 inspect projectMap 的真实仓库基线在隔离副本中看到同源上下文。
  for rel in AGENTS.md CLAUDE.md README.md .agents docs web .github scripts; do
    if [[ -e "$ROOT/$rel" && ! -e "$TMPDIR_COPY/$rel" ]]; then
      ln -s "$ROOT/$rel" "$TMPDIR_COPY/$rel"
    fi
  done

  # config.yaml 被 gitignore，CI 检出时不存在，需由示例初始化
  CFG="$TMPDIR_COPY/server/manifest/config/config.yaml"
  if [[ ! -f "$CFG" ]]; then
    cp "$TMPDIR_COPY/server/manifest/config/config.example.yaml" "$CFG"
    echo "    由 config.example.yaml 初始化副本配置"
  fi

  # 示例配置默认 MySQL，故显式改写活动 link 行为 PG 验证库（不动注释行）。
  # 仅改副本，开发配置与运行实例不受影响。
  # -i.bak 同时兼容 GNU/BSD sed；改写成功后立即删除备份。
  sed -i.bak -E "s#^([[:space:]]*)link: \"(mysql|pgsql):[^\"]*\"#\1link: \"pgsql:$PGUSER:$PGPASSWORD@tcp($PGHOST:$PGPORT)/$VERIFY_DB\"#" "$CFG"
  rm -f "$CFG.bak"
  grep -qE "^[[:space:]]*link: \"pgsql:.*/$VERIFY_DB\"" "$CFG" \
    || { echo "副本数据库连接改写失败" >&2; exit 2; }
  WORK="$TMPDIR_COPY/server"
  echo "    服务端副本: $WORK"
else
  echo "==> 使用现有开发库运行（不新建数据库）"
fi

GO_PKGS=()
for pkg in "${PACKAGES[@]}"; do
  if [[ "$pkg" == "." ]]; then
    GO_PKGS+=("./")
  else
    GO_PKGS+=("./$pkg/")
  fi
done

echo "==> 运行回归测试（${#GO_PKGS[@]} 个包，已排除 ${#EXCLUDED_PATHS[@]} 个包）"
set +e
# -p 1：所有包共用同一个验证库，包间并行会互相插入/清理租户夹具，
# 让按「全局租户总数」断言的用例（如 tenantconf ST28）随机失败。串行执行保证结果可复现。
( cd "$WORK" && go test "${GO_PKGS[@]}" -p 1 -count=1 -v ) > "$LOG" 2>&1
GO_EXIT=$?
set -e

END_MS="$(now_ms)"
DURATION_MS=$((END_MS - START_MS))
[[ "$DURATION_MS" -lt 0 ]] && DURATION_MS=0

# 统计断言：排除含 "fail-closed" 的行被 [FAIL] 误命中；SKIP 任何形式都视为失败。
PASS=$(grep -c '\[PASS\]' "$LOG" || true)
FAIL=$(grep '\[FAIL\]' "$LOG" | grep -vc 'fail-closed' || true)
SKIP=$(grep -cE '^[[:space:]]*--- SKIP:|\[SKIP\]' "$LOG" || true)

FAILED_FILE="$(mktemp "${TMPDIR:-/tmp}/tenant-failed-XXXXXX")"
{
  grep -E '^[[:space:]]*--- FAIL: ' "$LOG" | sed -E 's/^[[:space:]]*--- FAIL: ([^ ]+).*/\1/' || true
  grep '\[FAIL\]' "$LOG" | grep -v 'fail-closed' || true
} | LC_ALL=C sort -u > "$FAILED_FILE"

REPORT_PATH="$ROOT/.temp/test-tenant-report.json"
mkdir -p "$ROOT/.temp"

write_report() {
  local packages_json excluded_json failed_json
  packages_json="$(printf '%s\n' "${PACKAGES[@]}" | jq -R -s 'split("\n") | map(select(length > 0))' 2>/dev/null || echo '[]')"
  local excluded_lines=""
  if [[ "${#EXCLUDED_PATHS[@]}" -gt 0 ]]; then
    for i in "${!EXCLUDED_PATHS[@]}"; do
      excluded_lines+="$(jq -n --arg package "${EXCLUDED_PATHS[$i]}" --arg reason "${EXCLUDED_REASONS[$i]}" '{package:$package, reason:$reason}')"$'\n'
    done
  fi
  excluded_json="$(printf '%s' "$excluded_lines" | jq -s '.' 2>/dev/null || echo '[]')"
  failed_json="$(jq -R -s 'split("\n") | map(select(length > 0))' "$FAILED_FILE" 2>/dev/null || echo '[]')"
  if command -v jq >/dev/null 2>&1; then
    jq -n \
      --arg schemaVersion "1" \
      --argjson pass "$PASS" \
      --argjson fail "$FAIL" \
      --argjson skip "$SKIP" \
      --argjson failedTests "$failed_json" \
      --argjson durationMs "$DURATION_MS" \
      --arg logPath "$LOG" \
      --argjson packages "$packages_json" \
      --argjson excludedPackages "$excluded_json" \
      '{
        schemaVersion: $schemaVersion,
        pass: $pass,
        fail: $fail,
        skip: $skip,
        failedTests: $failedTests,
        durationMs: $durationMs,
        logPath: $logPath,
        packages: $packages,
        excludedPackages: $excludedPackages
      }' > "$REPORT_PATH"
  else
    echo "[WARN] 未找到 jq，跳过机器可读报告写入" >&2
  fi
}

write_report
rm -f "$FAILED_FILE"

echo
echo "================ 结果 ================"
echo "断言 PASS=$PASS  FAIL=$FAIL  SKIP=$SKIP  (go test exit=$GO_EXIT)"
grep -E '^(ok|FAIL|--- FAIL|--- SKIP)' "$LOG" || true
echo "机器可读报告: $REPORT_PATH"

if [[ "$FAIL" != "0" || "$SKIP" != "0" || "$GO_EXIT" != "0" ]]; then
  echo
  echo "---------------- 失败断言 / SKIP ----------------"
  grep '\[FAIL\]' "$LOG" | grep -v 'fail-closed' || true
  grep -E '^[[:space:]]*--- (FAIL|SKIP): |\[SKIP\]' "$LOG" || true
  echo
  echo "完整日志: $LOG"
  exit 1
fi

echo "全部通过。完整日志: $LOG"
exit 0
