#!/usr/bin/env bash
# 单入口启动脚本
#
# 背景：此前本地同时存在两种启动方式，导致「大家测试维度不一样」：
#   - 8000 端口：Go 后端 + 内嵌打包的前端（internal/packed/packed.go）
#   - 8001 端口：vite 开发服务器（读 web/src 源码，热更新）
# 两个入口看到的前端来源不同，页面表现可能不一致。
#
# 本脚本统一为**一个进程、一个端口**：
#   1. 若 web/src 有改动 → 重新构建前端
#   2. 把 web/dist 拷到 server/resource/public/admin
#   3. 重新生成 gres 打包文件 server/internal/packed/packed.go
#   4. 编译 Go 二进制并**后台常驻**启动
#
# 用法：
#   bash scripts/start.sh                # 完整构建 + 后台常驻（默认）
#   bash scripts/start.sh --no-web       # 跳过前端构建（只改了 Go 代码）
#   bash scripts/start.sh --fg           # 前台运行（仅调试用，Ctrl+C 停止）
#   bash scripts/start.sh --stop         # 停止
#   bash scripts/start.sh --status       # 查看状态
#   bash scripts/start.sh --install-service  # 生成 systemd unit（需 sudo 安装）
#
# 为什么默认后台：
#   前台模式下进程与调用它的终端/脚本同属一个进程组，终端关闭、
#   timeout 到期、脚本退出时都会给整个进程组发 SIGHUP/SIGTERM，
#   服务随之停止——表现就是「服务又挂了」。默认用 setsid（或 macOS 的
#   nohup + disown）脱离会话，服务生命周期与任何 shell 无关。
#
# 需要长期稳定运行（跨机器重启）请用 systemd：
#   sudo cp scripts/hotgo.service /etc/systemd/system/
#   sudo systemctl daemon-reload && sudo systemctl enable --now hotgo

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SERVER="$ROOT/server"
WEB="$ROOT/web"
BIN="$SERVER/.temp/hotgo-dev"
PORT="${PORT:-8000}"
LOG="$SERVER/.temp/hotgo-run.log"

BUILD_WEB=1
DAEMON=1
ACTION=start

for arg in "$@"; do
  case "$arg" in
    --no-web) BUILD_WEB=0 ;;
    --fg|--foreground) DAEMON=0 ;;
    --install-service) ACTION=install-service ;;
    --daemon) DAEMON=1 ;;
    --stop)   ACTION=stop ;;
    --status) ACTION=status ;;
    -h|--help) sed -n '2,26p' "${BASH_SOURCE[0]}"; exit 0 ;;
    *) echo "未知参数: $arg" >&2; exit 2 ;;
  esac
done

# 找出监听目标端口的 pid：macOS / Linux 优先使用 lsof，Linux 无 lsof 时回退 ss。
port_pids() {
  if command -v lsof >/dev/null 2>&1; then
    lsof -nP -tiTCP:"$PORT" -sTCP:LISTEN 2>/dev/null | sort -u || true
    return
  fi
  if command -v ss >/dev/null 2>&1; then
    ss -ltnp 2>/dev/null | awk -v port="$PORT" '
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

case "$ACTION" in
  install-service)
    # 生成 systemd unit：替换占位路径后输出到 stdout，并给出安装步骤。
    TEMPLATE="$ROOT/scripts/hotgo.service"
    [[ -f "$TEMPLATE" ]] || { echo "缺少模板：$TEMPLATE" >&2; exit 2; }
    OUT="/tmp/hotgo.service"
    sed "s|__WORKDIR__|$ROOT|g" "$TEMPLATE" > "$OUT"
    echo "已生成：$OUT"
    echo
    echo "安装步骤（需 root）："
    echo "  sudo cp $OUT /etc/systemd/system/hotgo.service"
    echo "  sudo systemctl daemon-reload"
    echo "  sudo systemctl enable --now hotgo"
    echo
    echo "常用命令："
    echo "  systemctl status hotgo      查看状态"
    echo "  journalctl -u hotgo -f      跟踪日志"
    echo "  sudo systemctl restart hotgo  重启"
    echo
    echo "注意：systemd 直接运行已编译好的二进制。"
    echo "      改代码后请先执行 bash scripts/start.sh 完成构建，再 restart。"
    exit 0
    ;;
  status)
    PIDS=$(port_pids)
    if [[ -z "$PIDS" ]]; then
      echo "未运行（端口 $PORT 空闲）"
      exit 0
    fi
    echo "运行中：端口 $PORT pid=$(printf '%s' "$PIDS" | tr '\n' ' ')"
    while IFS= read -r pid; do
      [[ -n "$pid" ]] || continue
      ps -p "$pid" -o pid=,etime=,command= 2>/dev/null || true
    done <<< "$PIDS"
    exit 0
    ;;
  stop)
    PIDS=$(port_pids)
    if [[ -z "$PIDS" ]]; then
      echo "未运行（端口 $PORT 空闲）"
      exit 0
    fi
    echo "停止端口 $PORT 上的进程（支持 hotgo-dev / firego-dev）："
    while IFS= read -r pid; do
      [[ -n "$pid" ]] || continue
      ps -p "$pid" -o pid=,etime=,command= 2>/dev/null || true
    done <<< "$PIDS"
    # shellcheck disable=SC2086
    kill $PIDS 2>/dev/null || true
    for _ in $(seq 1 10); do
      [[ -z "$(port_pids)" ]] && { echo "已停止 pid=$(printf '%s' "$PIDS" | tr '\n' ' ')"; exit 0; }
      sleep 1
    done
    echo "停止超时，请手工检查：pid=$PIDS" >&2
    exit 1
    ;;
esac

# ---------------- 启动前检查 ----------------

command -v go >/dev/null || { echo "缺少 go" >&2; exit 2; }

EXISTING=$(port_pids)
if [[ -n "$EXISTING" ]]; then
  echo "端口 $PORT 已被占用（pid=${EXISTING}），请先执行：bash scripts/start.sh --stop" >&2
  exit 2
fi

# ---------------- 前端构建 ----------------

if [[ $BUILD_WEB -eq 1 ]]; then
  command -v pnpm >/dev/null || { echo "缺少 pnpm（构建前端需要）" >&2; exit 2; }
  [[ -d "$WEB/node_modules" ]] || { echo "web/node_modules 不存在，请先 cd web && pnpm install" >&2; exit 2; }

  echo "==> [1/4] 构建前端"
  ( cd "$WEB" && pnpm build >/dev/null )
  echo "    前端构建完成"

  echo "==> [2/4] 同步到 server/resource/public/admin"
  rm -rf "$SERVER/resource/public/admin"
  mkdir -p "$SERVER/resource/public/admin"
  cp -rf "$WEB/dist/." "$SERVER/resource/public/admin/"

  echo "==> [3/4] 重新生成 gres 打包文件"
  # 用临时程序调用官方 gres.PackToGoFile，走与 gf build 相同的机制
  TMPGEN="$SERVER/internal/tmpgenpack"
  mkdir -p "$TMPGEN"
  cat > "$TMPGEN/main.go" <<'GOEOF'
package main

import (
	"fmt"
	"os"

	"github.com/gogf/gf/v2/os/gres"
)

func main() {
	if err := gres.PackToGoFile(os.Args[1], os.Args[2], "packed"); err != nil {
		panic(err)
	}
	fmt.Println("packed ok")
}
GOEOF
  ( cd "$SERVER" && go run ./internal/tmpgenpack resource/public,resource/template internal/packed/packed.go >/dev/null )
  rm -rf "$TMPGEN"
  echo "    打包完成"
else
  echo "==> 跳过前端构建（--no-web）"
fi

# ---------------- 编译并启动 ----------------

echo "==> [4/4] 编译并启动"
( cd "$SERVER" && go build -o "$BIN" . )

echo
echo "启动中，端口 $PORT ..."
echo "  地址：http://127.0.0.1:$PORT/   （根路径自动跳转管理后台登录页）"
echo "  命令路径：${BIN}（兼容旧二进制名 firego-dev）"
echo "  日志：$LOG"
echo "  停止：bash scripts/start.sh --stop"
echo

cd "$SERVER"
if [[ $DAEMON -eq 1 ]]; then
  # Linux 优先 setsid；macOS 无 setsid 时使用 nohup 并 disown，避免依赖 Linux 专命令。
  if command -v setsid >/dev/null 2>&1; then
    setsid "$BIN" > "$LOG" 2>&1 < /dev/null &
  else
    nohup "$BIN" > "$LOG" 2>&1 < /dev/null &
    disown 2>/dev/null || true
  fi
  sleep 3
  if [[ -n "$(port_pids)" ]]; then
    echo "已后台启动：pid=$(port_pids | tr '\n' ' ')"
    echo "查看状态：bash scripts/start.sh --status"
    exit 0
  fi
  echo "后台启动失败，请查看日志：$LOG" >&2
  exit 1
fi
exec "$BIN"
