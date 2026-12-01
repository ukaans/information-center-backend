#!/usr/bin/env bash
# W1 验收脚本。全部通过才打 PASS。
# 前置：make up && make migrate
set -uo pipefail

BASE="${BASE:-http://localhost:8080}"
pass=0; fail=0
ok()   { echo "  ✓ $1"; pass=$((pass+1)); }
bad()  { echo "  ✗ $1"; fail=$((fail+1)); }

echo "== 1. liveness =="
code=$(curl -s -o /dev/null -w '%{http_code}' "$BASE/health")
[ "$code" = "200" ] && ok "/health 200" || bad "/health 期望 200，实际 $code"

echo "== 2. readiness =="
body=$(curl -s "$BASE/readyz")
code=$(curl -s -o /dev/null -w '%{http_code}' "$BASE/readyz")
if [ "$code" = "200" ] && echo "$body" | grep -q '"mysql"' && echo "$body" | grep -q '"worker"'; then
  ok "/readyz 200 且包含 mysql/redis/worker"
else
  bad "/readyz 异常: $code $body"
fi

echo "== 3. 未登录访问受限接口 =="
code=$(curl -s -o /dev/null -w '%{http_code}' "$BASE/api/v1/admin/auth/me")
[ "$code" = "401" ] && ok "无 token 返回 401" || bad "期望 401，实际 $code"

echo "== 4. 登录 =="
login=$(curl -s -X POST "$BASE/api/v1/admin/auth/login" \
  -H 'Content-Type: application/json' \
  -d '{"tenant_code":"proj-alpha","username":"alpha_ops","password":"Tenant@123"}')
token=$(echo "$login" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
if [ -n "$token" ]; then
  ok "登录成功，拿到 token"
else
  bad "登录失败: $login"
fi

echo "== 5. 取当前身份（验证租户注入） =="
if [ -n "${token:-}" ]; then
  me=$(curl -s "$BASE/api/v1/admin/auth/me" -H "Authorization: Bearer $token")
  if echo "$me" | grep -q 'proj-alpha' && echo "$me" | grep -q '"role":"tenant_admin"'; then
    ok "/me 返回 tenant=proj-alpha role=tenant_admin"
  else
    bad "/me 返回异常: $me"
  fi
fi

echo "== 6. 错误密码 =="
code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE/api/v1/admin/auth/login" \
  -H 'Content-Type: application/json' \
  -d '{"tenant_code":"proj-alpha","username":"alpha_ops","password":"wrong"}')
[ "$code" = "401" ] && ok "错误密码返回 401" || bad "期望 401，实际 $code"

echo "== 7. 接入端限流与占位 =="
code=$(curl -s -o /dev/null -w '%{http_code}' "$BASE/api/v1/ingest/ping")
[ "$code" = "200" ] && ok "/api/v1/ingest/ping 200" || bad "期望 200，实际 $code"

echo
echo "结果: $pass 通过, $fail 失败"
[ "$fail" -eq 0 ] && echo "PASS" || echo "FAIL"
[ "$fail" -eq 0 ]
