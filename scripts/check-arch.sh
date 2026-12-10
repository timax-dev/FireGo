#!/usr/bin/env bash
# 架构体检门禁（UPG-A1 / ARCH-01 ~ ARCH-07）
#
# 用法：
#   bash scripts/check-arch.sh           # 人类可读报告；存在 ERROR 时退出码 1
#   bash scripts/check-arch.sh --json    # 纯净 JSON 到 stdout，供 CI/AI 解析
#
# 底层实现：cd server && go run main.go doctor "$@"
# 兼容 macOS（BSD）与 Linux（GNU）。

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT/server"

exec go run main.go doctor "$@"
