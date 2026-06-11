#!/usr/bin/env bash
# SDK盾 全链路验证脚本
set -e

API="${API_URL:-http://localhost:3001}"
GW="${GW_URL:-http://localhost:3002}"
EDGE="${EDGE_URL:-http://localhost:8080}"
ORIGIN="${ORIGIN_URL:-http://localhost:4000}"

pass=0
fail=0

check() {
  local name="$1"
  local cmd="$2"
  if eval "$cmd" > /dev/null 2>&1; then
    echo "✓ $name"
    pass=$((pass + 1))
  else
    echo "✗ $name"
    fail=$((fail + 1))
  fi
}

echo "=== SDK盾 全链路验证 ==="
echo ""

check "控制面 API" "curl -sf $API/api/health | grep -q ok"
check "API 网关" "curl -sf $GW/health | grep -q api-gateway"
check "CDN 边缘" "curl -sf $EDGE/health | grep -q cdn-edge"
check "源站" "curl -sf $ORIGIN/api/health | grep -q origin"

TOKEN=$(curl -sf -X POST "$API/api/auth/login" \
  -H 'Content-Type: application/json' \
  -d '{"email":"demo@sdkshield.com","password":"demo123456"}' | python3 -c "import sys,json; print(json.load(sys.stdin)['token'])")

check "客户登录" "test -n '$TOKEN'"

APP_KEY=$(curl -sf "$API/api/apps" -H "Authorization: Bearer $TOKEN" | python3 -c "import sys,json; print(json.load(sys.stdin)[0]['app_key'])")
SECRET=$(curl -sf "$API/api/config/secret/$APP_KEY" -H 'X-Internal-Key: sdk-shield-internal' | python3 -c "import sys,json; print(json.load(sys.stdin)['secret_key'])")

check "获取 appKey/secret" "test -n '$APP_KEY' && test -n '$SECRET'"

CDN_ENABLED=$(curl -sf "$API/api/config/$APP_KEY" | python3 -c "import sys,json; print(json.load(sys.stdin).get('enableCDN', False))")
if [ "$CDN_ENABLED" = "True" ]; then
  echo "✓ CDN 远程配置已启用"
  pass=$((pass + 1))
else
  echo "✗ CDN 远程配置未启用"
  fail=$((fail + 1))
fi

check "CDN 边缘静态资源" "curl -sfI $EDGE/static/app.js | grep -q '200'"

# 网关验签请求
RESULT=$(APP_KEY="$APP_KEY" SECRET="$SECRET" GW="$GW" python3 << 'PY'
import os, json, time, hmac, hashlib, urllib.request

app_key = os.environ["APP_KEY"]
secret = os.environ["SECRET"]
url = os.environ["GW"] + "/api/user"
ts = str(int(time.time()))
nonce = "abc123"
payload = "\n".join(["GET", url, ts, nonce, ""])
sig = hmac.new(secret.encode(), payload.encode(), hashlib.sha256).hexdigest()

req = urllib.request.Request(url, headers={
    "X-SDK-Shield-App-Key": app_key,
    "X-SDK-Shield-Timestamp": ts,
    "X-SDK-Shield-Nonce": nonce,
    "X-SDK-Shield-Signature": sig,
})
try:
    with urllib.request.urlopen(req) as r:
        body = json.loads(r.read())
        print("ok" if body.get("name") else "fail")
except Exception as e:
    print("fail")
PY
)

if [ "$RESULT" = "ok" ]; then
  echo "✓ 网关验签 + API 转发全链路"
  pass=$((pass + 1))
else
  echo "✗ 网关验签 + API 转发全链路"
  fail=$((fail + 1))
fi

# 无签名应被拒绝
STATUS=$(curl -s -o /dev/null -w "%{http_code}" "$GW/api/user")
if [ "$STATUS" = "401" ]; then
  echo "✓ 网关拦截未签名请求"
  pass=$((pass + 1))
else
  echo "✗ 网关拦截未签名请求 (got $STATUS)"
  fail=$((fail + 1))
fi

echo ""
echo "结果: $pass 通过, $fail 失败"
[ "$fail" -eq 0 ]
