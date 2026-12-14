#!/usr/bin/env bash
# FireGo 本地/CI 前置依赖检查（PostgreSQL + Redis）
#
# 用法：
#   bash scripts/preflight.sh
#
# 环境变量（默认值对应 docker-compose.pgsql.yaml）：
#   PGHOST=127.0.0.1 PGPORT=5432 PGUSER=postgres PGPASSWORD=
#   PG_CONTAINER=hotgo-postgres（无本地 psql 时的 docker exec 回退容器）
#   REDIS_HOST=127.0.0.1 REDIS_PORT=6379 REDIS_CONTAINER=（可选）
#
# 退出码：0 PostgreSQL/Redis 均可达；2 任一依赖不可达（输出可执行修复命令）。
# 本脚本只读探活，不创建/修改任何数据库数据。

set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PGUSER_EXPLICIT="${PGUSER+x}"
PGPASSWORD_EXPLICIT="${PGPASSWORD+x}"
PGHOST="${PGHOST:-127.0.0.1}"
PGPORT="${PGPORT:-5432}"
PGUSER="${PGUSER:-postgres}"
PGPASSWORD="${PGPASSWORD:-}"
PG_CONTAINER="${PG_CONTAINER:-hotgo-postgres}"
REDIS_HOST="${REDIS_HOST:-127.0.0.1}"
REDIS_PORT="${REDIS_PORT:-6379}"
REDIS_CONTAINER="${REDIS_CONTAINER:-}"

if [[ "${1:-}" == "-h" || "${1:-}" == "--help" ]]; then
  sed -n '2,15p' "${BASH_SOURCE[0]}"
  exit 0
fi

FAILURES=0

# tcp_open host port：用 bash 内建 /dev/tcp 做短连接探活。
tcp_open() {
  local host="$1" port="$2"
  if ! { exec 3<>"/dev/tcp/$host/$port"; } 2>/dev/null; then
    return 1
  fi
  exec 3>&- 3<&-
  return 0
}

# redis_ping host port：通过 RESP PING 确认端口确实提供 Redis 协议。
redis_ping() {
  local host="$1" port="$2" reply=""
  if ! { exec 3<>"/dev/tcp/$host/$port"; } 2>/dev/null; then
    return 1
  fi
  if ! printf 'PING\r\n' >&3 2>/dev/null; then
    exec 3>&- 3<&-
    return 1
  fi
  IFS= read -r -t 2 reply <&3 || reply=""
  exec 3>&- 3<&-
  reply="${reply%$'\r'}"
  [[ "$reply" == "+PONG" ]]
}

# resolve_pg_container：优先使用仍处于运行态的 PG_CONTAINER，否则在运行容器中回退查找 postgres 容器。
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

# 未显式传入 PGUSER/PGPASSWORD 时，从运行中的 PostgreSQL 容器环境变量自动发现本机凭据；
# 显式环境变量始终优先，避免写死任何本地凭据。
PG_EFFECTIVE_USER="$PGUSER"
PG_EFFECTIVE_PASSWORD="$PGPASSWORD"
PG_RESOLVED_CONTAINER=""
if command -v docker >/dev/null 2>&1; then
  if container="$(resolve_pg_container)"; then
    PG_RESOLVED_CONTAINER="$container"
    if [[ -z "${PGUSER_EXPLICIT:-}" ]]; then
      detected_user="$(docker exec "$container" printenv POSTGRES_USER 2>/dev/null | tr -d '\r' || true)"
      [[ -n "$detected_user" ]] && PG_EFFECTIVE_USER="$detected_user"
    fi
    if [[ -z "${PGPASSWORD_EXPLICIT:-}" ]]; then
      detected_pass="$(docker exec "$container" printenv POSTGRES_PASSWORD 2>/dev/null | tr -d '\r' || true)"
      [[ -n "$detected_pass" ]] && PG_EFFECTIVE_PASSWORD="$detected_pass"
    fi
  fi
fi

check_postgres() {
  if ! tcp_open "$PGHOST" "$PGPORT"; then
    echo "[FAIL] PostgreSQL 不可达：$PGHOST:${PGPORT}（连接被拒绝或超时）"
    FAILURES=$((FAILURES + 1))
    return
  fi
  if command -v psql >/dev/null 2>&1; then
    if PGPASSWORD="$PG_EFFECTIVE_PASSWORD" PGCONNECT_TIMEOUT=3 psql -h "$PGHOST" -p "$PGPORT" -U "$PG_EFFECTIVE_USER" -d postgres -tAc 'SELECT 1' >/dev/null 2>&1; then
      echo "[OK] PostgreSQL 可达：$PGHOST:${PGPORT}（user=${PG_EFFECTIVE_USER}）"
    else
      echo "[FAIL] PostgreSQL 端口已监听但认证/查询失败：$PGHOST:${PGPORT}（user=${PG_EFFECTIVE_USER}）"
      FAILURES=$((FAILURES + 1))
    fi
    return
  fi
  if command -v docker >/dev/null 2>&1; then
    local container="${PG_RESOLVED_CONTAINER:-}"
    if [[ -z "$container" ]]; then
      container="$(resolve_pg_container || true)"
    fi
    if [[ -n "$container" ]]; then
      if docker exec "$container" psql -U "$PG_EFFECTIVE_USER" -d postgres -tAc 'SELECT 1' >/dev/null 2>&1; then
        echo "[OK] PostgreSQL 可达：$PGHOST:${PGPORT}（container=$container, user=${PG_EFFECTIVE_USER}）"
      else
        echo "[FAIL] PostgreSQL 可达但容器 $container 内认证失败（user=${PG_EFFECTIVE_USER}）"
        FAILURES=$((FAILURES + 1))
      fi
    else
      echo "[OK] PostgreSQL 端口可达：$PGHOST:${PGPORT}（未找到 psql 或 docker 容器，仅 TCP 探活）"
    fi
    return
  fi
  echo "[OK] PostgreSQL 端口可达：$PGHOST:${PGPORT}（仅 TCP 探活）"
}

check_redis() {
  if redis_ping "$REDIS_HOST" "$REDIS_PORT"; then
    echo "[OK] Redis 可达：$REDIS_HOST:${REDIS_PORT}（PONG）"
    return
  fi
  echo "[FAIL] Redis 不可达：$REDIS_HOST:${REDIS_PORT}（未返回 +PONG）"
  FAILURES=$((FAILURES + 1))
  if [[ -n "$REDIS_CONTAINER" ]]; then
    echo "       当前 REDIS_CONTAINER=${REDIS_CONTAINER}（可检查容器是否运行）"
  fi
}

check_postgres
check_redis

if [[ "$FAILURES" -gt 0 ]]; then
  echo
  echo "修复建议（在仓库根目录执行）："
  echo "  cd \"$ROOT\" && docker compose -f docker-compose.pgsql.yaml up -d"
  echo "  # 或按本机环境设置：PGHOST/PGPORT/PGUSER/PGPASSWORD/PG_CONTAINER REDIS_HOST/REDIS_PORT"
  echo "  # 也可直接用测试脚本同款参数：bash scripts/preflight.sh"
  exit 2
fi
exit 0
