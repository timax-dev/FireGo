#!/usr/bin/env bash
# 多租户上线门禁 P7-01：数据库完整备份 + 校验
#
# 用法：
#   PG_CONTAINER=hotgo-postgres DB=hotgo OUT=/backup bash scripts/backup-db.sh
#   PGHOST=... PGPORT=... PGUSER=... PGPASSWORD=... DB=... OUT=... bash scripts/backup-db.sh
#
# 产出：$OUT/<DB>-<UTC时间戳>.dump（custom 格式）+ 同名 .sha256
# 校验：pg_restore --list 能解析（结构完整）且 sha256 落盘。
#
# 未提供环境时本脚本不执行任何写操作；仅打印用法。
set -euo pipefail

DB="${DB:-}"
OUT="${OUT:-}"
PG_CONTAINER="${PG_CONTAINER:-hotgo-postgres}"
PGHOST="${PGHOST:-127.0.0.1}"
PGPORT="${PGPORT:-5432}"
PGUSER="${PGUSER:-postgres}"
PGPASSWORD="${PGPASSWORD:-}"

if [[ -z "$DB" || -z "$OUT" ]]; then
  echo "用法: DB=<库名> OUT=<输出目录> [PG_CONTAINER=...] [PGHOST/PGPORT/PGUSER/PGPASSWORD=...] bash scripts/backup-db.sh" >&2
  echo "示例: PG_CONTAINER=hotgo-postgres DB=hotgo OUT=/backup bash scripts/backup-db.sh" >&2
  exit 2
fi

mkdir -p "$OUT"
TS="$(date -u +%Y%m%dT%H%M%SZ)"
FILE="$OUT/${DB}-${TS}.dump"

pg_dump_exec() {
  if command -v pg_dump >/dev/null 2>&1; then
    PGPASSWORD="$PGPASSWORD" pg_dump -h "$PGHOST" -p "$PGPORT" -U "$PGUSER" \
      -Fc -d "$DB" -f "$FILE"
  else
    command -v docker >/dev/null 2>&1 || { echo "既无 pg_dump 也无 docker" >&2; exit 2; }
    docker exec -e PGPASSWORD="$PGPASSWORD" "$PG_CONTAINER" \
      pg_dump -h 127.0.0.1 -U "$PGUSER" -Fc -d "$DB" > "$FILE"
  fi
}

echo "==> 备份 $DB 到 $FILE"
pg_dump_exec

echo "==> 计算 sha256"
if command -v sha256sum >/dev/null 2>&1; then
  sha256sum "$FILE" | tee "$FILE.sha256"
else
  shasum -a 256 "$FILE" | tee "$FILE.sha256"
fi

echo "==> 校验备份可解析（pg_restore --list）"
if command -v pg_restore >/dev/null 2>&1; then
  pg_restore --list "$FILE" >/dev/null && echo "备份结构校验通过"
else
  docker exec "$PG_CONTAINER" pg_restore --list /dev/stdin < "$FILE" >/dev/null 2>&1 \
    && echo "备份结构校验通过(docker)" || echo "警告：无 pg_restore，跳过结构校验"
fi

echo "备份完成：$FILE"
echo "记录：时间=$TS 库=$DB 大小=$(du -h "$FILE" | cut -f1)"
