#!/usr/bin/env bash
# 一键替换占位信息。
# 用法：
#   ./scripts/init.sh <github-user> [remote-url]
# 例：
#   ./scripts/init.sh yourname https://github.com/yourname/information-center-backend.git
set -euo pipefail

if [ $# -lt 1 ]; then
  echo "用法: $0 <github-user> [remote-url]"
  exit 1
fi

GITHUB_USER="$1"
REMOTE_URL="${2:-https://github.com/${GITHUB_USER}/information-center-backend.git}"
OLD="github.com/ukaans/information-center-backend"
NEW="github.com/${GITHUB_USER}/information-center-backend"

echo "==> 模块路径: ${OLD} -> ${NEW}"
# 只替换 .go / go.mod / Makefile / Dockerfile / yml 里的模块路径
grep -rl --exclude-dir=.git "$OLD" . 2>/dev/null | while read -r f; do
  sed -i.bak "s|${OLD}|${NEW}|g" "$f" && rm -f "${f}.bak"
  echo "    patched $f"
done

echo "==> 校验编译"
go mod tidy
go build ./...
go vet ./...

if [ ! -d .git ]; then
  echo "==> 初始化 git 仓库（main + dev）"
  git init -q -b main
  git add -A
  git commit -q -m "chore(w1): project skeleton, migrations, docker-compose, bootstrap"
  git branch dev
  git checkout -q dev
else
  echo "==> 已存在 .git，跳过初始化"
fi

echo "==> 配置远程: ${REMOTE_URL}"
git remote remove origin 2>/dev/null || true
git remote add origin "$REMOTE_URL"

cat <<EOF

完成。接下来手动执行（确认无误后再推）：
  git push -u origin main
  git push -u origin dev
  gh repo edit --default-branch dev   # 可选：把 dev 设为默认分支

当前分支: $(git branch --show-current)
EOF
