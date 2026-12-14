#!/usr/bin/env bash
# FireGo 本地双热更新开发入口
#   bash scripts/dev.sh                 # 后端热编译 @8000 + 前端 Vite HMR @8001
#   bash scripts/dev.sh --backend-only  # 仅后端
#   bash scripts/dev.sh --web-only      # 仅前端
#   bash scripts/dev.sh --no-watch      # 明确禁用热编译，后端使用 go run .
#   bash scripts/dev.sh --check         # 环境自检
#   bash scripts/dev.sh --status        # 端口与进程状态
#   bash scripts/dev.sh --stop          # 安全停止本项目开发进程
#   bash scripts/dev.sh --install-gf    # 安装 GoFrame 官方 CLI

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SERVER="$ROOT/server"
WEB="$ROOT/web"
STATE_DIR="$SERVER/.temp"
BACKEND_PORT=8000
WEB_PORT="${VITE_PORT:-8001}"
BACKEND_LOG="$STATE_DIR/dev-backend.log"
WEB_LOG="$WEB/vite-dev.log"
GF_IGNORE='node_modules,vendor,.*,_*,.temp,temp,logs,public,packed'
WATCH_TRIGGER="$SERVER/hack/dev-watch-trigger.go"

if command -v go >/dev/null 2>&1; then
  GOPATH_BIN="$(go env GOPATH)/bin"
  PATH="$GOPATH_BIN:$PATH"
  export PATH
fi

RUN_BACKEND=1
RUN_WEB=1
NO_WATCH=0
ACTION=start
BACKEND_PID=""
WEB_PID=""
CONFIG_WATCHER_PID=""
SESSION_ACTIVE=0
ENGINE=""

usage() {
  sed -n '2,11p' "${BASH_SOURCE[0]}"
  cat <<'EOF'

选项：
  --backend-only   仅启动后端热编译（8000）
  --web-only       仅启动前端 Vite HMR（8001）
  --no-watch       后端使用 go run .，明确关闭自动重编译
  --check          检查依赖、配置与端口，不启动服务
  --status         显示端口、PID、命令行与开发入口
  --stop           校验进程归属后停止本项目开发进程
  --install-gf     go install GoFrame 官方 CLI 并校验可用性
  -h, --help       显示帮助

环境变量：
  VITE_PORT        覆盖前端端口（默认 8001），用于临时冒烟测试
EOF
}

for arg in "$@"; do
  case "$arg" in
    --backend-only) RUN_WEB=0 ;;
    --web-only) RUN_BACKEND=0 ;;
    --no-watch) NO_WATCH=1 ;;
    --check) ACTION=check ;;
    --status) ACTION=status ;;
    --stop) ACTION=stop ;;
    --install-gf) ACTION=install-gf ;;
    -h|--help) ACTION=help ;;
    *) echo "未知参数: ${arg}（使用 --help 查看用法）" >&2; exit 2 ;;
  esac
done

# macOS / Linux 优先 lsof；Linux 无 lsof 时以 ss + POSIX awk 回退。
port_pids() {
  local port="$1"
  if command -v lsof >/dev/null 2>&1; then
    lsof -nP -tiTCP:"$port" -sTCP:LISTEN 2>/dev/null | sort -u || true
    return
  fi
  if command -v ss >/dev/null 2>&1; then
    ss -ltnp 2>/dev/null | awk -v port="$port" '
      $4 ~ (":" port "$") {
        line = $0
        while (match(line, /pid=[0-9]+/)) {
          print substr(line, RSTART + 4, RLENGTH - 4)
          line = substr(line, RSTART + RLENGTH)
        }
      }
    ' | sort -u || true
  fi
}

pid_command() {
  ps -p "$1" -o command= 2>/dev/null || true
}

pid_cwd() {
  if command -v lsof >/dev/null 2>&1; then
    lsof -a -p "$1" -d cwd -Fn 2>/dev/null | sed -n 's/^n//p' || true
  fi
}

# 仅匹配确定的项目可执行文件/命令，不匹配任意参数中的 FireGo 等文本，避免误杀。
process_belongs_to_project() {
  local pid="$1" cmd cwd
  [[ "$pid" =~ ^[0-9]+$ ]] || return 1
  cmd="$(pid_command "$pid")"
  [[ -n "$cmd" ]] || return 1
  case "$cmd" in
    "$SERVER/.temp/"*|"$WEB/node_modules/"*) return 0 ;;
    *node\ *"$WEB/node_modules/"*vite*) return 0 ;;
  esac
  cwd="$(pid_cwd "$pid")"
  if [[ "$cwd" == "$ROOT" || "$cwd" == "$ROOT/"* ]]; then
    case "$cmd" in
      '.temp/main'*|'./.temp/main'*|'./.temp/hotgo-dev'*|'./.temp/firego-dev'*|\
      'go run .'*|*'/go run .'*|'gf run main.go'*|*'/gf run main.go'*|\
      'air'|*'/air '*|'pnpm dev'*|*'pnpm.cjs dev'*|\
      'bash scripts/dev.sh'*|"bash $ROOT/scripts/dev.sh"*|*'/bash scripts/dev.sh'*|\
      *'/exe/hotgo'|*'/exe/firego') return 0 ;;
    esac
  fi
  return 1
}

show_port_status() {
  local port="$1" label="$2" pids pid
  pids="$(port_pids "$port")"
  if [[ -z "$pids" ]]; then
    echo "[OK] $label 端口 $port 空闲"
    return
  fi
  echo "[WARN] $label 端口 $port 正在监听，pid=$(printf '%s' "$pids" | tr '\n' ' ')"
  while IFS= read -r pid; do
    [[ -n "$pid" ]] || continue
    ps -p "$pid" -o pid=,etime=,command= 2>/dev/null || true
  done <<< "$pids"
}

show_status() {
  show_port_status "$BACKEND_PORT" "后端"
  show_port_status "$WEB_PORT" "前端"
  echo
  echo "开发访问入口（推荐）：http://127.0.0.1:$WEB_PORT/"
  echo "后端 API / Swagger：http://127.0.0.1:$BACKEND_PORT/"
}

check_environment() {
  local failures=0 pids
  if command -v go >/dev/null 2>&1; then
    echo "[OK] go：$(go version)"
  else
    echo "[MISSING] go：请安装 Go 1.24+，并确保 go 在 PATH 中"
    failures=$((failures + 1))
  fi
  if command -v pnpm >/dev/null 2>&1; then
    echo "[OK] pnpm：$(pnpm --version)"
  else
    echo "[MISSING] pnpm：执行 npm install -g pnpm"
    failures=$((failures + 1))
  fi
  if [[ -d "$WEB/node_modules" ]]; then
    echo "[OK] web/node_modules 已存在"
  else
    echo "[MISSING] web/node_modules：执行 cd web && pnpm install"
    failures=$((failures + 1))
  fi
  if [[ -f "$SERVER/manifest/config/config.yaml" ]]; then
    echo "[OK] server/manifest/config/config.yaml 已存在"
  else
    echo "[MISSING] 后端配置：执行 cp server/manifest/config/config.example.yaml server/manifest/config/config.yaml 并按本机环境修改"
    failures=$((failures + 1))
  fi
  if command -v gf >/dev/null 2>&1; then
    echo "[OK] gf CLI：$(command -v gf)（$(gf -v 2>/dev/null | sed -n '1p')）"
  elif command -v air >/dev/null 2>&1; then
    echo "[WARN] gf 未安装，将使用 air：$(command -v air)；推荐执行 bash scripts/dev.sh --install-gf"
  else
    echo "[MISSING] gf/air：执行 bash scripts/dev.sh --install-gf；或使用 bash scripts/dev.sh --no-watch 明确关闭热编译"
  fi
  for port in "$BACKEND_PORT" "$WEB_PORT"; do
    pids="$(port_pids "$port")"
    if [[ -z "$pids" ]]; then
      echo "[OK] 端口 $port 空闲"
    else
      echo "[WARN] 端口 $port 已占用，pid=$(printf '%s' "$pids" | tr '\n' ' ')；本项目进程可执行 bash scripts/dev.sh --stop"
      while IFS= read -r pid; do
        [[ -n "$pid" ]] && ps -p "$pid" -o pid=,etime=,command= 2>/dev/null || true
      done <<< "$pids"
    fi
  done
  if [[ -f "$ROOT/scripts/preflight.sh" ]]; then
    if bash "$ROOT/scripts/preflight.sh"; then
      echo "[OK] PostgreSQL/Redis 前置检查通过"
    else
      echo "[MISSING] PostgreSQL/Redis 前置检查失败：请在仓库根目录执行 docker compose -f docker-compose.pgsql.yaml up -d（或按 preflight 提示设置 PG*/REDIS_* 环境变量）"
      failures=$((failures + 1))
    fi
  else
    echo "[MISSING] 缺少 scripts/preflight.sh：无法检查 PostgreSQL/Redis 前置"
    failures=$((failures + 1))
  fi
  if [[ "$failures" -gt 0 ]]; then
    echo "[MISSING] 自检发现 $failures 项必需依赖/配置缺失，请按上方命令修复"
    return 1
  fi
  echo "[OK] 必需依赖与配置自检完成（WARN 不阻止 --no-watch 或仅单端启动）"
}

install_gf() {
  command -v go >/dev/null 2>&1 || { echo "[MISSING] go：请先安装 Go" >&2; exit 2; }
  echo "==> 安装 GoFrame 官方 CLI"
  go install github.com/gogf/gf/cmd/gf/v2@latest
  GF_BIN="$(go env GOPATH)/bin/gf"
  [[ -x "$GF_BIN" ]] || { echo "[MISSING] 安装后未找到 $GF_BIN" >&2; exit 1; }
  "$GF_BIN" -v
  echo "[OK] gf 已安装：${GF_BIN}（dev.sh 会自动加入 GOPATH/bin）"
}

select_backend_engine() {
  if [[ "$NO_WATCH" -eq 1 ]]; then
    ENGINE=go
    echo "[WARN] 后端使用 go run .（--no-watch，不会自动重编译）"
  elif command -v gf >/dev/null 2>&1; then
    ENGINE=gf
    GF_BIN="$(command -v gf)"
    echo "[OK] 后端热编译引擎：gf run main.go（.go 原生监听，.yaml/.sql 补充监听）"
  elif command -v air >/dev/null 2>&1; then
    ENGINE=air
    echo "[WARN] 未找到 gf，后端热编译引擎回退为 air"
  else
    echo "[MISSING] 未找到 gf/air，无法开启后端自动热编译" >&2
    echo "      安装：bash scripts/dev.sh --install-gf" >&2
    echo "      或明确关闭热编译：bash scripts/dev.sh --no-watch" >&2
    exit 2
  fi
}

ensure_start_dependencies() {
  if [[ "$RUN_BACKEND" -eq 1 ]]; then
    command -v go >/dev/null 2>&1 || { echo "[MISSING] go：请先安装 Go" >&2; exit 2; }
    [[ -f "$SERVER/manifest/config/config.yaml" ]] || {
      echo "[MISSING] 后端配置：cp server/manifest/config/config.example.yaml server/manifest/config/config.yaml" >&2
      exit 2
    }
    select_backend_engine
  fi
  if [[ "$RUN_WEB" -eq 1 ]]; then
    command -v pnpm >/dev/null 2>&1 || { echo "[MISSING] pnpm：npm install -g pnpm" >&2; exit 2; }
    [[ -d "$WEB/node_modules" ]] || { echo "[MISSING] web/node_modules：cd web && pnpm install" >&2; exit 2; }
  fi
}

stop_hint() {
  if [[ "$WEB_PORT" != "8001" ]]; then
    echo "VITE_PORT=$WEB_PORT bash scripts/dev.sh --stop"
  else
    echo "bash scripts/dev.sh --stop"
  fi
}

assert_port_free() {
  local port="$1" label="$2" pids
  pids="$(port_pids "$port")"
  [[ -z "$pids" ]] && return
  echo "[WARN] $label 端口 $port 已被占用，未启动任何新进程：" >&2
  while IFS= read -r pid; do
    [[ -n "$pid" ]] && ps -p "$pid" -o pid=,etime=,command= 2>/dev/null || true
  done <<< "$pids"
  echo "      若确认是本项目进程，请执行：$(stop_hint)" >&2
  exit 2
}

prefix_output() {
  local label="$1" log="$2" line
  while IFS= read -r line; do
    printf '[%s] %s\n' "$label" "$line"
    printf '[%s] %s\n' "$label" "$line" >> "$log"
  done
}

start_backend() {
  case "$ENGINE" in
    gf)
      (cd "$SERVER" && exec "$GF_BIN" run main.go --path .temp --ignorePatterns "$GF_IGNORE") > >(prefix_output backend "$BACKEND_LOG") 2>&1 &
      ;;
    air)
      (cd "$SERVER" && exec air) > >(prefix_output backend "$BACKEND_LOG") 2>&1 &
      ;;
    go)
      (cd "$SERVER" && exec go run .) > >(prefix_output backend "$BACKEND_LOG") 2>&1 &
      ;;
  esac
  BACKEND_PID=$!
  printf '%s\n' "$BACKEND_PID" > "$STATE_DIR/dev-backend.pid"
  if [[ "$ENGINE" != "go" ]]; then
    watch_config_changes "$BACKEND_PID" > >(prefix_output backend "$BACKEND_LOG") 2>&1 &
    CONFIG_WATCHER_PID=$!
  fi
}

start_web() {
  (cd "$WEB" && exec pnpm dev --port "$WEB_PORT" --strictPort) > >(prefix_output web "$WEB_LOG") 2>&1 &
  WEB_PID=$!
  printf '%s\n' "$WEB_PID" > "$STATE_DIR/dev-web.pid"
}

# gf v2.10.7 仅监听 .go；写入被 git 忽略且不参与业务的 hack/dev-watch-trigger.go 触发官方重编。
config_snapshot() {
  (cd "$SERVER" && find . \
    \( -type d \( -name .git -o -name node_modules -o -name vendor -o -name .temp -o -name temp \
       -o -name logs -o -name public -o -name packed \) -prune \) \
    -o -type f \( -name '*.yaml' -o -name '*.sql' \) -print \
    | LC_ALL=C sort \
    | while IFS= read -r file; do cksum "$file"; done)
}

watch_config_changes() {
  local backend_pid="$1" previous current
  previous="$(config_snapshot)"
  while kill -0 "$backend_pid" 2>/dev/null; do
    sleep 2
    current="$(config_snapshot)"
    if [[ "$current" != "$previous" ]]; then
      previous="$current"
      echo "检测到 .yaml/.sql 变更，写入临时 .go 触发器让 $ENGINE 重编译"
      printf '// Code generated by scripts/dev.sh for config watching; DO NOT EDIT.\npackage hack\n' > "$WATCH_TRIGGER"
    fi
  done
}

wait_for_listener() {
  local port="$1" pid="$2" label="$3"
  local i
  for ((i = 0; i < 90; i++)); do
    [[ -n "$(port_pids "$port")" ]] && return 0
    if ! kill -0 "$pid" 2>/dev/null; then
      echo "[MISSING] $label 进程已退出，请查看上方日志" >&2
      return 1
    fi
    sleep 1
  done
  echo "[MISSING] 等待 $label 端口 $port 超时（90 秒）" >&2
  return 1
}

print_banner() {
  echo
  echo "============================================================"
  if [[ "$RUN_WEB" -eq 1 ]]; then
    echo "开发访问入口（推荐）：http://127.0.0.1:$WEB_PORT/"
    echo "  Vite HMR，自动代理 /admin /upload /socket /api /home /addons"
  fi
  if [[ "$RUN_BACKEND" -eq 1 ]]; then
    echo "后端 API / Swagger：http://127.0.0.1:$BACKEND_PORT/"
    if [[ "$ENGINE" == "go" ]]; then
      echo "  go run . 单次运行（--no-watch，不自动重启）"
    else
      echo "  $ENGINE 自动热编译，修改 .go/.yaml/.sql 自动重启"
    fi
  fi
  echo "说明：开发模式不依赖 packed.go；发版打包才执行 bash scripts/start.sh"
  echo "停止：Ctrl+C，或另开终端执行 $(stop_hint)"
  echo "============================================================"
}

terminate_process() {
  local pid="$1" label="$2" pgid i
  [[ "$pid" =~ ^[0-9]+$ ]] || return 0
  kill -0 "$pid" 2>/dev/null || return 0
  echo "==> 停止 $label pid=${pid}：$(pid_command "$pid")"
  pgid="$(ps -p "$pid" -o pgid= 2>/dev/null | tr -d ' ' || true)"
  if [[ "$pgid" == "$pid" && "$pid" != "$$" ]]; then
    kill -TERM -- "-$pid" 2>/dev/null || true
  else
    kill -TERM "$pid" 2>/dev/null || true
  fi
  for ((i = 0; i < 10; i++)); do
    kill -0 "$pid" 2>/dev/null || break
    sleep 1
  done
  if kill -0 "$pid" 2>/dev/null; then
    echo "[WARN] $label 未在 10 秒内退出，发送 SIGKILL" >&2
    if [[ "$pgid" == "$pid" && "$pid" != "$$" ]]; then
      kill -KILL -- "-$pid" 2>/dev/null || true
    else
      kill -KILL "$pid" 2>/dev/null || true
    fi
  fi
  [[ "$pid" == "$$" ]] || wait "$pid" 2>/dev/null || true
}

cleanup() {
  local rc=$?
  trap - EXIT INT TERM
  set +e
  if [[ "$SESSION_ACTIVE" -eq 1 ]]; then
    [[ -z "$CONFIG_WATCHER_PID" ]] || terminate_process "$CONFIG_WATCHER_PID" "配置监听器"
    [[ -z "$WEB_PID" ]] || terminate_process "$WEB_PID" "前端进程组"
    [[ -z "$BACKEND_PID" ]] || terminate_process "$BACKEND_PID" "后端进程组"
    rm -f "$WATCH_TRIGGER"
    rm -f "$STATE_DIR/dev.pid" "$STATE_DIR/dev-backend.pid" "$STATE_DIR/dev-web.pid"
  fi
  exit "$rc"
}

start_services() {
  ensure_start_dependencies
  [[ "$RUN_BACKEND" -eq 0 ]] || assert_port_free "$BACKEND_PORT" "后端"
  [[ "$RUN_WEB" -eq 0 ]] || assert_port_free "$WEB_PORT" "前端"

  mkdir -p "$STATE_DIR"
  rm -f "$WATCH_TRIGGER"
  : > "$BACKEND_LOG"
  : > "$WEB_LOG"
  printf '%s\n' "$$" > "$STATE_DIR/dev.pid"
  SESSION_ACTIVE=1
  trap cleanup EXIT
  trap 'exit 130' INT
  trap 'exit 143' TERM

  # Bash monitor mode 让每个后台作业成为独立进程组，macOS 无需 setsid。
  set -m
  [[ "$RUN_BACKEND" -eq 0 ]] || start_backend
  [[ "$RUN_WEB" -eq 0 ]] || start_web
  set +m

  [[ "$RUN_BACKEND" -eq 0 ]] || wait_for_listener "$BACKEND_PORT" "$BACKEND_PID" "后端"
  [[ "$RUN_WEB" -eq 0 ]] || wait_for_listener "$WEB_PORT" "$WEB_PID" "前端"
  print_banner

  while true; do
    if [[ "$RUN_BACKEND" -eq 1 ]] && ! kill -0 "$BACKEND_PID" 2>/dev/null; then
      echo "[WARN] 后端进程已退出" >&2
      exit 1
    fi
    if [[ "$RUN_WEB" -eq 1 ]] && ! kill -0 "$WEB_PID" 2>/dev/null; then
      echo "[WARN] 前端进程已退出" >&2
      exit 1
    fi
    sleep 2
  done
}

read_pid_file() {
  local file="$1" pid=""
  if [[ -f "$file" ]]; then
    pid="$(<"$file")"
  fi
  if [[ "$pid" =~ ^[0-9]+$ ]]; then
    printf '%s\n' "$pid"
  fi
  return 0
}

STOP_FAILED=0
stop_tracked_pid() {
  local file="$1" label="$2" pid
  pid="$(read_pid_file "$file")"
  [[ -n "$pid" ]] || return 0
  [[ "$pid" != "$$" ]] || return 0
  if ! kill -0 "$pid" 2>/dev/null; then
    return 0
  fi
  if ! process_belongs_to_project "$pid"; then
    echo "[WARN] 拒绝停止非本项目 $label pid=${pid}：$(pid_command "$pid")" >&2
    STOP_FAILED=1
    return 0
  fi
  terminate_process "$pid" "$label"
}

stop_listeners() {
  local port="$1" label="$2" pids pid
  pids="$(port_pids "$port")"
  while IFS= read -r pid; do
    [[ -n "$pid" ]] || continue
    if ! process_belongs_to_project "$pid"; then
      echo "[WARN] 拒绝停止非本项目进程：端口 $port pid=$pid" >&2
      echo "      命令：$(pid_command "$pid")" >&2
      echo "      目录：$(pid_cwd "$pid")" >&2
      STOP_FAILED=1
      continue
    fi
    terminate_process "$pid" "$label 监听进程"
  done <<< "$pids"
}

stop_services() {
  local main_pid i pids
  main_pid="$(read_pid_file "$STATE_DIR/dev.pid")"
  if [[ -n "$main_pid" && "$main_pid" != "$$" ]] && kill -0 "$main_pid" 2>/dev/null; then
    if process_belongs_to_project "$main_pid"; then
      echo "==> 通知 dev.sh 主进程 pid=$main_pid 优雅回收子进程"
      kill -TERM "$main_pid" 2>/dev/null || true
      for ((i = 0; i < 20; i++)); do
        kill -0 "$main_pid" 2>/dev/null || break
        sleep 1
      done
    else
      echo "[WARN] 拒绝停止非本项目 dev.sh pid=${main_pid}：$(pid_command "$main_pid")" >&2
      STOP_FAILED=1
    fi
  fi
  stop_tracked_pid "$STATE_DIR/dev-backend.pid" "后端进程组"
  stop_tracked_pid "$STATE_DIR/dev-web.pid" "前端进程组"
  stop_listeners "$BACKEND_PORT" "后端"
  stop_listeners "$WEB_PORT" "前端"
  rm -f "$WATCH_TRIGGER" "$STATE_DIR/dev.pid" "$STATE_DIR/dev-backend.pid" "$STATE_DIR/dev-web.pid"

  for BACKEND_OR_WEB_PORT in "$BACKEND_PORT" "$WEB_PORT"; do
    pids="$(port_pids "$BACKEND_OR_WEB_PORT")"
    if [[ -n "$pids" ]]; then
      echo "[WARN] 端口 $BACKEND_OR_WEB_PORT 仍有监听：$(printf '%s' "$pids" | tr '\n' ' ')" >&2
      STOP_FAILED=1
    fi
  done
  if [[ "$STOP_FAILED" -eq 1 ]]; then
    echo "停止未完全成功；未知进程已保护，请按上方 PID 与命令行手工处理" >&2
    return 1
  fi
  echo "[OK] 本项目开发进程已停止，端口 $BACKEND_PORT / $WEB_PORT 已释放"
}

case "$ACTION" in
  help) usage ;;
  check) check_environment ;;
  status) show_status ;;
  install-gf) install_gf ;;
  stop) stop_services ;;
  start) start_services ;;
esac
