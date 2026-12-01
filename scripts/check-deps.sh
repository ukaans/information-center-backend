#!/usr/bin/env bash
# 依赖方向检查：internal/model 不得依赖任何 internal 包；
# 业务模块不得横向依赖（repository 不 import service/api 等）。
set -uo pipefail

MODULE="github.com/ukaans/information-center-backend"
fail=0

check() { # $1=包路径后缀  $2=禁止出现的 import 片段...
  local pkg="$1"; shift
  local imports
  imports=$(go list -f '{{join .Imports "\n"}}' "${MODULE}/internal/$pkg" 2>/dev/null) || return 0
  for bad in "$@"; do
    if echo "$imports" | grep -q "${MODULE}/internal/${bad}\$"; then
      echo "✗ internal/$pkg 不允许依赖 internal/$bad"
      fail=1
    fi
  done
}

check model            platform repository service api middleware bootstrap queue redisx config
check platform/logger  repository service api bootstrap
check platform/response repository service api bootstrap
check repository       service api bootstrap
check queue            repository service api bootstrap
check redisx           repository service api bootstrap
check middleware       bootstrap

if [ "$fail" -eq 0 ]; then
  echo "✓ 依赖方向检查通过"
else
  echo "依赖方向存在违规，见上方输出"
fi
exit $fail
