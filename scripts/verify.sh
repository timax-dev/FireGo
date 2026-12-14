#!/usr/bin/env bash
# FireGo 统一验证入口（UPG-A3-01）
#
# 用法：
#   bash scripts/verify.sh                 # 默认 --fast
#   bash scripts/verify.sh --fast          # arch-doctor / go-build / go-vet / web-build / frontend-typecheck / frontend-unit-test
#   bash scripts/verify.sh --full          # fast + tenant-regression + git-diff-check
#   bash scripts/verify.sh --fast --json   # stdout 仅输出合法 JSON，报告写入 server/.temp/verify-report.json
#   bash scripts/verify.sh --full --json
#
# 可从仓库任意当前目录调用；所有检查都会执行（失败不提前中断），任一失败退出码 1。
# 环境变量（供单测注入）：
#   VERIFY_REPO_ROOT     覆盖仓库根目录
#   VERIFY_REPORT_PATH   覆盖 JSON 报告路径（默认 <repo>/server/.temp/verify-report.json）
#
# 退出码：0 全部通过；1 存在失败检查；2 参数/环境错误。

set -uo pipefail

SELF_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEFAULT_ROOT="$(cd "$SELF_DIR/.." && pwd)"
ROOT="${VERIFY_REPO_ROOT:-$DEFAULT_ROOT}"
if [[ ! -d "$ROOT" ]]; then
  echo "仓库根目录不存在：$ROOT" >&2
  exit 2
fi
ROOT="$(cd "$ROOT" && pwd)"

MODE="fast"
JSON_MODE=0

usage() {
  sed -n '2,18p' "${BASH_SOURCE[0]}"
}

for arg in "$@"; do
  case "$arg" in
    --fast) MODE="fast" ;;
    --full) MODE="full" ;;
    --json) JSON_MODE=1 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "未知参数: $arg（使用 --help 查看用法）" >&2; exit 2 ;;
  esac
done

REPORT_PATH="${VERIFY_REPORT_PATH:-$ROOT/server/.temp/verify-report.json}"
REPORT_DIR="$(dirname "$REPORT_PATH")"
LOG_DIR="$REPORT_DIR/verify-logs"
mkdir -p "$REPORT_DIR" "$LOG_DIR"

CHECK_IDS=()
CHECK_NAMES=()
CHECK_CMDS=()
CHECK_DIRS=()
CHECK_HINTS=()

# register_check：以声明式注册表登记检查项（ID/名称/命令/工作目录/fixHint）。
register_check() {
  local id="$1" name="$2" cmd="$3" dir="$4" hint="$5"
  CHECK_IDS+=("$id")
  CHECK_NAMES+=("$name")
  CHECK_CMDS+=("$cmd")
  CHECK_DIRS+=("$dir")
  CHECK_HINTS+=("$hint")
}

register_fast_checks() {
  register_check \
    "arch-doctor" \
    "架构体检 (doctor)" \
    "bash scripts/check-arch.sh --json" \
    "$ROOT" \
    "查看架构违规并修复：cd server && go run main.go doctor --json"
  register_check \
    "go-build" \
    "Go 编译" \
    "go build -o /dev/null ." \
    "$ROOT/server" \
    "修复编译错误：cd server && go build ./..."
  register_check \
    "go-vet" \
    "Go 静态检查" \
    "go vet ./..." \
    "$ROOT/server" \
    "修复静态检查问题：cd server && go vet ./..."
  register_check \
    "web-build" \
    "前端构建" \
    "pnpm build" \
    "$ROOT/web" \
    "修复前端构建错误：cd web && pnpm install && pnpm build"
  register_check \
    "frontend-typecheck" \
    "前端类型检查 (渐进收口范围)" \
    "pnpm typecheck" \
    "$ROOT/web" \
    "修复黄金样板/生成模板类型错误：cd web && pnpm typecheck"
  register_check \
    "frontend-unit-test" \
    "前端纯单测" \
    "pnpm test:unit" \
    "$ROOT/web" \
    "修复前端纯单测：cd web && pnpm test:unit"
}

register_full_extra_checks() {
  register_check \
    "tenant-regression" \
    "多租户回归测试 (--fresh)" \
    "bash scripts/test-tenant.sh --fresh" \
    "$ROOT" \
    "查看回归失败日志并修复断言/实现（先确认 PG/Redis：bash scripts/preflight.sh）：bash scripts/test-tenant.sh --fresh"
  register_check \
    "git-diff-check" \
    "Git diff 空白检查" \
    "git diff --check" \
    "$ROOT" \
    "修复行尾空白/冲突标记：git diff --check"
}

register_fast_checks
if [[ "$MODE" == "full" ]]; then
  register_full_extra_checks
fi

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

if [[ "$JSON_MODE" -eq 0 ]]; then
  echo "==> verify ($MODE)"
fi

STARTED_AT="$(date -u +"%Y-%m-%dT%H:%M:%SZ")"
START_MS="$(now_ms)"
PASSED_COUNT=0
FAILED_COUNT=0
CHECK_STATUS=()
CHECK_EXIT=()
CHECK_DURATION=()
CHECK_LOG=()

for i in "${!CHECK_IDS[@]}"; do
  id="${CHECK_IDS[$i]}"
  cmd="${CHECK_CMDS[$i]}"
  dir="${CHECK_DIRS[$i]}"
  log="$LOG_DIR/$id.log"
  : > "$log"
  c_start="$(now_ms)"
  if [[ -d "$dir" ]]; then
    ( cd "$dir" && bash -c "$cmd" ) > "$log" 2>&1
    rc=$?
  else
    echo "工作目录不存在：$dir" >> "$log"
    rc=127
  fi
  c_end="$(now_ms)"
  dur=$((c_end - c_start))
  [[ "$dur" -lt 0 ]] && dur=0
  CHECK_EXIT+=("$rc")
  CHECK_DURATION+=("$dur")
  CHECK_LOG+=("$log")
  if [[ "$rc" -eq 0 ]]; then
    CHECK_STATUS+=("PASS")
    PASSED_COUNT=$((PASSED_COUNT + 1))
  else
    CHECK_STATUS+=("FAIL")
    FAILED_COUNT=$((FAILED_COUNT + 1))
  fi
done

END_MS="$(now_ms)"
TOTAL_DURATION=$((END_MS - START_MS))
[[ "$TOTAL_DURATION" -lt 0 ]] && TOTAL_DURATION=0

if [[ "$PASSED_COUNT" -lt "${#CHECK_IDS[@]}" ]]; then
  OVERALL_PASSED=false
else
  OVERALL_PASSED=true
fi

CHECKS_JSON='[]'
if command -v jq >/dev/null 2>&1; then
  for i in "${!CHECK_IDS[@]}"; do
    CHECKS_JSON="$(printf '%s' "$CHECKS_JSON" | jq \
      --arg id "${CHECK_IDS[$i]}" \
      --arg name "${CHECK_NAMES[$i]}" \
      --arg status "${CHECK_STATUS[$i]}" \
      --argjson exitCode "${CHECK_EXIT[$i]}" \
      --argjson durationMs "${CHECK_DURATION[$i]}" \
      --arg fixHint "${CHECK_HINTS[$i]}" \
      --arg logPath "${CHECK_LOG[$i]}" \
      '. + [{
        id: $id,
        name: $name,
        status: $status,
        exitCode: $exitCode,
        durationMs: $durationMs,
        fixHint: $fixHint,
        logPath: $logPath
      }]')"
  done
  SUMMARY_JSON="$(jq -n \
    --argjson passed "$PASSED_COUNT" \
    --argjson failed "$FAILED_COUNT" \
    --argjson total "${#CHECK_IDS[@]}" \
    '{passed: $passed, failed: $failed, total: $total}')"
  REPORT_JSON="$(jq -n \
    --arg schemaVersion "1" \
    --arg mode "$MODE" \
    --argjson passed "$OVERALL_PASSED" \
    --arg startedAt "$STARTED_AT" \
    --argjson durationMs "$TOTAL_DURATION" \
    --argjson checks "$CHECKS_JSON" \
    --argjson summary "$SUMMARY_JSON" \
    '{
      schemaVersion: $schemaVersion,
      mode: $mode,
      passed: $passed,
      startedAt: $startedAt,
      durationMs: $durationMs,
      checks: $checks,
      summary: $summary
    }')"
  printf '%s\n' "$REPORT_JSON" > "$REPORT_PATH"
else
  # 无 jq 的降级路径：保证基本 JSON 可解析（字段与 jq 路径一致）。
  {
    printf '{"schemaVersion":"1","mode":"%s","passed":%s,"startedAt":"%s","durationMs":%d,"checks":[' \
      "$MODE" "$OVERALL_PASSED" "$STARTED_AT" "$TOTAL_DURATION"
    for i in "${!CHECK_IDS[@]}"; do
      [[ "$i" -gt 0 ]] && printf ','
      printf '{"id":"%s","name":"%s","status":"%s","exitCode":%d,"durationMs":%d,"fixHint":"%s","logPath":"%s"}' \
        "${CHECK_IDS[$i]}" "${CHECK_NAMES[$i]}" "${CHECK_STATUS[$i]}" "${CHECK_EXIT[$i]}" \
        "${CHECK_DURATION[$i]}" "${CHECK_HINTS[$i]}" "${CHECK_LOG[$i]}"
    done
    printf '],"summary":{"passed":%d,"failed":%d,"total":%d}}\n' \
      "$PASSED_COUNT" "$FAILED_COUNT" "${#CHECK_IDS[@]}"
  } > "$REPORT_PATH"
  REPORT_JSON="$(cat "$REPORT_PATH")"
fi

if [[ "$JSON_MODE" -eq 1 ]]; then
  printf '%s\n' "$REPORT_JSON"
else
  echo "结果：PASS=$PASSED_COUNT FAIL=$FAILED_COUNT total=${#CHECK_IDS[@]} duration=${TOTAL_DURATION}ms"
  for i in "${!CHECK_IDS[@]}"; do
    echo "  [${CHECK_STATUS[$i]}] ${CHECK_IDS[$i]} ${CHECK_NAMES[$i]} (${CHECK_DURATION[$i]}ms)"
    if [[ "${CHECK_STATUS[$i]}" == "FAIL" ]]; then
      echo "      fixHint: ${CHECK_HINTS[$i]}"
      echo "      logPath: ${CHECK_LOG[$i]}"
    fi
  done
  echo "报告：$REPORT_PATH"
fi

if [[ "$OVERALL_PASSED" == "true" ]]; then
  exit 0
fi
exit 1
