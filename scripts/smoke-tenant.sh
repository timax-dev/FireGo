#!/usr/bin/env bash
# 双面真实 HTTP 冒烟（UPG-A3-08）：/platform 平台控制面 + /tenant 租户业务面
#
# 用法：
#   BASE=http://127.0.0.1:8000 \
#     PLATFORM_USER=<平台账号> PLATFORM_PASS=<平台密码> \
#     TENANT_USER=<租户账号> TENANT_PASS=<租户密码> \
#     bash scripts/smoke-tenant.sh [--json]
#   （兼容旧变量名 ADMIN_USER/ADMIN_PASS 作为平台账号密码别名）
#
# 可选环境变量：
#   PLATFORM_MEMBER_ID / TENANT_MEMBER_ID   多成员账号指定选择的 memberId
#   PLATFORM_CAPTCHA_CID / PLATFORM_CAPTCHA_CODE  平台登录验证码（服务开启验证码时）
#   TENANT_CAPTCHA_CID / TENANT_CAPTCHA_CODE      租户登录验证码（服务开启验证码时）
#   PASSWORD_ENCRYPTED=1   口令已按前端 AES-ECB(base64) 加密，脚本不再自动加密（默认自动加密明文口令）
#
# 覆盖：平台 /platform 登录、我的租户、账号信息、租户列表（平台专属）、登出；
#       租户 /tenant 登录、本租户信息读取、成员信息、跨面负向断言（租户 token 访问
#       平台接口被拒 / 平台 token 访问租户面被拒 / 租户面不存在平台治理路由）、登出。
# 不依赖旧 Admin 兼容入口与 legacyCompat 配置。
# 退出码：0 全通过；1 存在失败断言；2 参数/依赖错误。
# 依赖：curl、jq。

set -uo pipefail

JSON_MODE=0
usage() {
  sed -n '2,22p' "${BASH_SOURCE[0]}"
}

for arg in "$@"; do
  case "$arg" in
    --json) JSON_MODE=1 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "未知参数: $arg（使用 --help 查看用法）" >&2; exit 2 ;;
  esac
done

BASE="${BASE:-}"
ADMIN_USER="${ADMIN_USER:-}"
ADMIN_PASS="${ADMIN_PASS:-}"
PLATFORM_USER="${PLATFORM_USER:-$ADMIN_USER}"
PLATFORM_PASS="${PLATFORM_PASS:-$ADMIN_PASS}"
TENANT_USER="${TENANT_USER:-}"
TENANT_PASS="${TENANT_PASS:-}"
PLATFORM_MEMBER_ID="${PLATFORM_MEMBER_ID:-}"
TENANT_MEMBER_ID="${TENANT_MEMBER_ID:-}"
PLATFORM_CAPTCHA_CID="${PLATFORM_CAPTCHA_CID:-}"
PLATFORM_CAPTCHA_CODE="${PLATFORM_CAPTCHA_CODE:-}"
TENANT_CAPTCHA_CID="${TENANT_CAPTCHA_CID:-}"
TENANT_CAPTCHA_CODE="${TENANT_CAPTCHA_CODE:-}"

if [[ -z "$BASE" || -z "$PLATFORM_USER" || -z "$PLATFORM_PASS" || -z "$TENANT_USER" || -z "$TENANT_PASS" ]]; then
  echo "用法: BASE=<URL> PLATFORM_USER=<u> PLATFORM_PASS=<p> TENANT_USER=<u> TENANT_PASS=<p> bash scripts/smoke-tenant.sh [--json]" >&2
  echo "示例: BASE=http://127.0.0.1:8000 PLATFORM_USER=admin PLATFORM_PASS=<平台密码> TENANT_USER=user123 TENANT_PASS=<租户密码> bash scripts/smoke-tenant.sh" >&2
  exit 2
fi
command -v curl >/dev/null || { echo "缺少 curl" >&2; exit 2; }
command -v jq >/dev/null || { echo "缺少 jq" >&2; exit 2; }
PASSWORD_ENCRYPTED="${PASSWORD_ENCRYPTED:-0}"
if [[ "$PASSWORD_ENCRYPTED" != "1" ]]; then
  command -v openssl >/dev/null || { echo "缺少 openssl（或传入 PASSWORD_ENCRYPTED=1 与已加密口令）" >&2; exit 2; }
fi

# encrypt_password：按前端约定 AES-ECB/PKCS7 + base64 加密登录口令（与 consts.RequestEncryptKey 一致）。
encrypt_password() {
  local raw="$1"
  if [[ "$PASSWORD_ENCRYPTED" == "1" ]]; then
    printf '%s' "$raw"
    return 0
  fi
  local key_hex encrypted
  key_hex="$(printf '%s' 'f080a463654b2279' | od -An -tx1 | tr -d ' \n')"
  encrypted="$(printf '%s' "$raw" | openssl enc -aes-128-ecb -nosalt -K "$key_hex" -base64 -A 2>/dev/null || true)"
  if [[ -z "$encrypted" ]]; then
    echo "登录口令 AES 加密失败" >&2
    exit 2
  fi
  printf '%s' "$encrypted"
}

BASE="${BASE%/}"
PASS=0
FAIL=0
CHECK_NAMES=()
CHECK_STATUS=()
CHECK_DETAILS=()

record_check() {
  local name="$1" ok="$2" detail="${3:-}"
  CHECK_NAMES+=("$name")
  CHECK_DETAILS+=("$detail")
  if [[ "$ok" == "true" ]]; then
    PASS=$((PASS + 1))
    CHECK_STATUS+=("PASS")
    if [[ "$JSON_MODE" -eq 0 ]]; then
      echo "  [PASS] $name"
    fi
  else
    FAIL=$((FAIL + 1))
    CHECK_STATUS+=("FAIL")
    if [[ "$JSON_MODE" -eq 0 ]]; then
      echo "  [FAIL] $name ($detail)"
    fi
  fi
}

check_eq() {
  local name="$1" want="$2" got="$3"
  if [[ "$want" == "$got" ]]; then
    record_check "$name" true "want=$want got=$got"
  else
    record_check "$name" false "want=$want got=$got"
  fi
}

check_code_nonzero() {
  local name="$1" code="$2"
  if [[ "$code" =~ ^-?[0-9]+$ && "$code" != "0" ]]; then
    record_check "$name" true "code=$code"
  else
    record_check "$name" false "期望非 0 code，实际 code=$code"
  fi
}

# api_call method path data token -> 设置全局 STATUS / BODY
api_call() {
  local method="$1" path="$2" data="${3:-}" token="${4:-}"
  local tmp
  tmp="$(mktemp "${TMPDIR:-/tmp}/smoke-body-XXXXXX")"
  STATUS="$(curl -sS --max-time 20 -o "$tmp" -w '%{http_code}' -X "$method" "$BASE$path" \
    -H 'Content-Type: application/json' \
    ${token:+-H "Authorization: Bearer $token"} \
    ${data:+-d "$data"} 2>/dev/null)" || STATUS="000"
  BODY="$(cat "$tmp" 2>/dev/null || true)"
  rm -f "$tmp"
}

jget() {
  printf '%s' "$1" | jq -r "$2" 2>/dev/null || true
}

LOGIN_TOKEN=""
# login_plane plane user pass captchaCid captchaCode prefer memberIdOverride label
login_plane() {
  local plane="$1" user="$2" pass="$3" cid="$4" code="$5" prefer="$6" member_override="$7" label="$8"
  local payload response token need sel mid enc_pass
  enc_pass="$(encrypt_password "$pass")"
  payload="$(jq -nc --arg u "$user" --arg p "$enc_pass" --arg cid "$cid" --arg code "$code" \
    '{username: $u, password: $p, isLock: true} + (if ($cid | length) > 0 then {cid: $cid, code: $code} else {} end)')"
  api_call POST "/$plane/site/accountLogin" "$payload" ""
  response="$BODY"
  local login_code
  login_code="$(jget "$response" '.code // -1')"
  check_eq "$label 登录 /$plane/site/accountLogin code=0" "0" "$login_code"

  token="$(jget "$response" '.data.token // empty')"
  need="$(jget "$response" '.data.needSelect // false')"
  if [[ "$need" == "true" ]]; then
    sel="$(jget "$response" '.data.selectionToken // empty')"
    if [[ -n "$member_override" ]]; then
      mid="$(printf '%s' "$response" | jq -r --argjson id "$member_override" '.data.tenants[]? | select(.memberId == $id) | .memberId' 2>/dev/null | head -n 1)"
    fi
    if [[ -z "${mid:-}" && "$prefer" == "tenant" ]]; then
      mid="$(printf '%s' "$response" | jq -r '[.data.tenants[]? | select(.tenantId > 0)][0].memberId // empty' 2>/dev/null || true)"
    fi
    if [[ -z "${mid:-}" ]]; then
      mid="$(jget "$response" '.data.tenants[0].memberId // empty')"
    fi
    if [[ -n "$sel" && -n "${mid:-}" ]]; then
      local sel_payload sel_code
      sel_payload="$(jq -nc --arg st "$sel" --argjson mid "$mid" '{selectionToken: $st, memberId: $mid}')"
      api_call POST "/$plane/site/selectTenant" "$sel_payload" ""
      sel_code="$(jget "$BODY" '.code // -1')"
      check_eq "$label 选择租户 /$plane/site/selectTenant code=0" "0" "$sel_code"
      token="$(jget "$BODY" '.data.token // empty')"
    fi
  fi
  check_eq "$label 登录返回 token" "1" "$([[ -n "$token" ]] && echo 1 || echo 0)"
  LOGIN_TOKEN="$token"
}

if [[ "$JSON_MODE" -eq 0 ]]; then
  echo "==> 双面 smoke: $BASE"
fi

# ---------------- 平台面 /platform ----------------
login_plane "platform" "$PLATFORM_USER" "$PLATFORM_PASS" \
  "$PLATFORM_CAPTCHA_CID" "$PLATFORM_CAPTCHA_CODE" "any" "$PLATFORM_MEMBER_ID" "平台"
ATOKEN="$LOGIN_TOKEN"
if [[ -n "$ATOKEN" ]]; then
  api_call GET "/platform/site/myTenants" "" "$ATOKEN"
  check_eq "平台 /platform/site/myTenants code=0" "0" "$(jget "$BODY" '.code // -1')"

  api_call GET "/platform/member/info" "" "$ATOKEN"
  check_eq "平台 /platform/member/info code=0" "0" "$(jget "$BODY" '.code // -1')"

  api_call GET "/platform/tenant/list" "" "$ATOKEN"
  check_eq "平台 /platform/tenant/list code=0" "0" "$(jget "$BODY" '.code // -1')"

  api_call GET "/platform/member/list" "" "$ATOKEN"
  check_eq "平台 /platform/member/list code=0" "0" "$(jget "$BODY" '.code // -1')"

  # 跨面负向：平台身份访问租户面必须被 TenantAuth 拒绝
  api_call GET "/tenant/tenant/info" "" "$ATOKEN"
  check_code_nonzero "跨面负向：平台 token 访问 /tenant/tenant/info 被拒" "$(jget "$BODY" '.code // -1')"

  api_call POST "/platform/site/logout" "" "$ATOKEN"
  check_eq "平台登出 /platform/site/logout code=0" "0" "$(jget "$BODY" '.code // -1')"
else
  record_check "平台面后续断言" false "未获得平台 token"
fi

# ---------------- 租户面 /tenant ----------------
login_plane "tenant" "$TENANT_USER" "$TENANT_PASS" \
  "$TENANT_CAPTCHA_CID" "$TENANT_CAPTCHA_CODE" "tenant" "$TENANT_MEMBER_ID" "租户"
TTOKEN="$LOGIN_TOKEN"
if [[ -n "$TTOKEN" ]]; then
  api_call GET "/tenant/tenant/info" "" "$TTOKEN"
  TINFO_CODE="$(jget "$BODY" '.code // -1')"
  check_eq "租户 /tenant/tenant/info 自身信息读取 code=0" "0" "$TINFO_CODE"
  TINFO_TENANT="$(jget "$BODY" '.data.id // .data.tenantId // empty')"
  check_eq "租户 /tenant/tenant/info 返回真实租户身份(tenant_id>0)" "1" "$([[ -n "$TINFO_TENANT" && "$TINFO_TENANT" != "0" ]] && echo 1 || echo 0)"

  api_call GET "/tenant/member/info" "" "$TTOKEN"
  check_eq "租户 /tenant/member/info code=0" "0" "$(jget "$BODY" '.code // -1')"

  # 跨面负向：租户 token 访问平台专属接口必须被 PlatformAuth 拒绝
  api_call GET "/platform/tenant/list" "" "$TTOKEN"
  check_code_nonzero "跨面负向：租户 token 访问 /platform/tenant/list 被拒" "$(jget "$BODY" '.code // -1')"

  # 跨面负向：平台治理路由不得出现在租户面
  api_call GET "/tenant/tenant/list" "" "$TTOKEN"
  check_eq "跨面负向：租户面不存在 /tenant/tenant/list (HTTP 404)" "404" "$STATUS"

  api_call POST "/tenant/site/logout" "" "$TTOKEN"
  check_eq "租户登出 /tenant/site/logout code=0" "0" "$(jget "$BODY" '.code // -1')"
else
  record_check "租户面后续断言" false "未获得租户 token（检查账号 tenant_id>0 或先按 preflight 准备环境）"
fi

if [[ "$JSON_MODE" -eq 1 ]]; then
  CHECKS_JSON='[]'
  for i in "${!CHECK_NAMES[@]}"; do
    CHECKS_JSON="$(printf '%s' "$CHECKS_JSON" | jq \
      --arg name "${CHECK_NAMES[$i]}" \
      --arg status "${CHECK_STATUS[$i]}" \
      --arg detail "${CHECK_DETAILS[$i]}" \
      '. + [{name: $name, status: $status, detail: $detail}]')"
  done
  PASSED_JSON=false
  [[ "$FAIL" -eq 0 ]] && PASSED_JSON=true
  jq -n \
    --arg schemaVersion "1" \
    --arg base "$BASE" \
    --argjson passed "$PASSED_JSON" \
    --argjson pass "$PASS" \
    --argjson fail "$FAIL" \
    --argjson checks "$CHECKS_JSON" \
    '{schemaVersion: $schemaVersion, base: $base, passed: $passed, pass: $pass, fail: $fail, checks: $checks}'
else
  echo "==> 结果 PASS=$PASS FAIL=$FAIL"
fi

if [[ "$FAIL" -ne 0 ]]; then
  exit 1
fi
exit 0
