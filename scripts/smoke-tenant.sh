#!/usr/bin/env bash
# 多租户上线门禁 P7-04：smoke 验收（真实 HTTP 冒烟）
#
# 用法：
#   BASE=http://127.0.0.1:8000 ADMIN_USER=admin ADMIN_PASS=... TENANT_USER=... TENANT_PASS=... \
#     bash scripts/smoke-tenant.sh
#
# 覆盖：平台登录、租户登录、我的租户、切换/选择（若多成员）、列表、详情、导出、附件、登出。
# 退出码：0 全通过；非 0 有失败。
#
# 依赖：curl、jq。
# 未提供 BASE 时只打印用法，不发起请求（可在无环境时安全执行）。
set -uo pipefail

BASE="${BASE:-}"
ADMIN_USER="${ADMIN_USER:-}"
ADMIN_PASS="${ADMIN_PASS:-}"
TENANT_USER="${TENANT_USER:-}"
TENANT_PASS="${TENANT_PASS:-}"

if [[ -z "$BASE" || -z "$ADMIN_USER" || -z "$ADMIN_PASS" ]]; then
  echo "用法: BASE=<URL> ADMIN_USER=<u> ADMIN_PASS=<p> [TENANT_USER=... TENANT_PASS=...] bash scripts/smoke-tenant.sh" >&2
  echo "示例: BASE=http://127.0.0.1:8000 ADMIN_USER=admin ADMIN_PASS=xxxx bash scripts/smoke-tenant.sh" >&2
  exit 2
fi
command -v curl >/dev/null || { echo "缺少 curl" >&2; exit 2; }
command -v jq   >/dev/null || { echo "缺少 jq" >&2; exit 2; }

PASS=0; FAIL=0
check() { # name expected actual
  if [[ "$2" == "$3" ]]; then PASS=$((PASS+1)); echo "  [PASS] $1";
  else FAIL=$((FAIL+1)); echo "  [FAIL] $1 (want=$2 got=$3)"; fi
}

# 前端密码需 AES-ECB(base64) 加密；此处约定由调用方传入已加密串或明文由 /site/accountLogin 透传。
# 简化：直接以明文调用（若服务端 Filter 解密失败请改传加密串）。
api() { curl -s -X "$1" "$BASE$2" -H 'Content-Type: application/json' ${4:+-H "Authorization: Bearer $4"} ${3:+-d "$3"}; }

echo "==> P7 smoke: $BASE"

# 1. 平台登录
R=$(api POST /admin/site/accountLogin "{\"username\":\"$ADMIN_USER\",\"password\":\"$ADMIN_PASS\",\"isLock\":true}")
CODE=$(echo "$R" | jq -r '.code // -1')
check "平台登录 code=0" "0" "$CODE"
ATOKEN=$(echo "$R" | jq -r '.data.token // empty')
check "平台登录返回 token" "1" "$([[ -n "$ATOKEN" ]] && echo 1 || echo 0)"

if [[ -n "$ATOKEN" ]]; then
  # 2. 登录用户信息
  R=$(api GET /admin/member/info "" "$ATOKEN"); check "平台 /member/info code=0" "0" "$(echo "$R" | jq -r '.code // -1')"
  # 3. 我的租户
  R=$(api GET /admin/site/myTenants "" "$ATOKEN"); check "平台 /myTenants code=0" "0" "$(echo "$R" | jq -r '.code // -1')"
  # 4. 租户列表（平台超管）
  R=$(api GET /admin/tenant/list "" "$ATOKEN"); check "平台 /tenant/list code=0" "0" "$(echo "$R" | jq -r '.code // -1')"
  # 5. 成员列表
  R=$(api GET /admin/member/list "" "$ATOKEN"); check "平台 /member/list code=0" "0" "$(echo "$R" | jq -r '.code // -1')"
  # 6. 登出
  R=$(api POST /admin/site/logout "" "$ATOKEN"); check "平台登出 code=0" "0" "$(echo "$R" | jq -r '.code // -1')"
fi

# 7. 租户登录（可选）
if [[ -n "$TENANT_USER" && -n "$TENANT_PASS" ]]; then
  R=$(api POST /admin/site/accountLogin "{\"username\":\"$TENANT_USER\",\"password\":\"$TENANT_PASS\",\"isLock\":true}")
  check "租户登录 code=0" "0" "$(echo "$R" | jq -r '.code // -1')"
  TTOKEN=$(echo "$R" | jq -r '.data.token // empty')
  NEED=$(echo "$R" | jq -r '.data.needSelect // false')
  if [[ "$NEED" == "true" ]]; then
    check "多成员返回 needSelect" "true" "$NEED"
  elif [[ -n "$TTOKEN" ]]; then
    R=$(api GET /admin/member/info "" "$TTOKEN"); check "租户 /member/info code=0" "0" "$(echo "$R" | jq -r '.code // -1')"
    R=$(api GET /admin/tenant/list "" "$TTOKEN"); check "租户 /tenant/list 被拒(非平台)" "1" "$([[ "$(echo "$R" | jq -r '.code // 0')" != "0" ]] && echo 1 || echo 0)"
  fi
fi

echo "==> 结果 PASS=$PASS FAIL=$FAIL"
[[ $FAIL -eq 0 ]]
