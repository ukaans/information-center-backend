# Information Center — 本机落地脚本（Windows / PowerShell）

把 W1 代码落到 `C:\project\Information Center`，初始化 `main` + `dev` 两个分支，并推送到你的 GitHub 仓库。

## 前置检查

```powershell
go version          # 需要 1.21+
git --version
docker version      # Docker Desktop 已启动
gh auth status      # 可选，用 gh 建仓库时需要
```

没有 Go 的话：`winget install GoLang.Go`；没有 gh：`winget install GitHub.cli`。

## 一步到位

```powershell
cd "C:\project\Information Center"
powershell -ExecutionPolicy Bypass -File .\setup.ps1 `
  -GitHubUser <你的用户名> `
  -RepoUrl https://github.com/<你的用户名>/information-center.git
```

脚本会依次做：

1. 校验目录可写、检查 go/git 是否可用
2. 把 `github.com/REPLACE_ME/information-center` 全量替换成 `github.com/<你的用户名>/information-center`
3. `go mod tidy` + `go build ./...`（编译不过就停下，不乱推）
4. `git init -b main` → 首次提交 → 建 `dev` 分支并切过去
5. `git remote add origin <RepoUrl>`
6. **停下来问你**，确认后推 `main` 和 `dev`

## 如果仓库还没建

```powershell
gh repo create information-center --public --source=. --remote=origin
```

先跑一次不带 push 的模式建好远程，再回来跑脚本；或者直接：

```powershell
powershell -ExecutionPolicy Bypass -File .\setup.ps1 -GitHubUser <you> -RepoUrl ... -SkipPush
gh repo create information-center --public --source=. --remote=origin --push
git push -u origin dev
```

## 推完之后验证

```powershell
git branch -a                     # 应有 main / dev / remotes/origin/main、dev
git log --oneline                 # 首条提交：chore(w1): ...
```

然后本地起服务：

```powershell
copy .env.example .env
docker compose -f deploy/docker-compose.yml up -d --build mysql redis backend
make migrate          # 或：docker compose -f deploy/docker-compose.yml --profile tools run --rm migrate
```

Windows 没装 make 的话，用 `docker compose` 那行替代。验收：

```powershell
# PowerShell 没有 bash，逐条跑或用 WSL / Git Bash
curl http://localhost:8080/health
curl http://localhost:8080/readyz
```

## 常见问题

**镜像拉不下来（TLS handshake timeout）**
国内网络访问 docker.io 常超时，用镜像站先拉再打 tag：

```powershell
docker pull docker.m.daocloud.io/library/mysql:8.0.36
docker tag  docker.m.daocloud.io/library/mysql:8.0.36 mysql:8.0.36
# redis / golang / alpine / nginx 同理
```

**`go mod download` 在容器里超时**
`deploy/Dockerfile` 已内置 `GOPROXY=https://goproxy.cn`，若仍失败可换成你本地可用的代理。

**`make` 不存在**
用 `docker compose -f deploy/docker-compose.yml ...` 直接替代，Makefile 只是快捷方式。

**端口被占用**
MySQL 3306 / Redis 6379 / 后端 8080 / nginx 80。改 `deploy/docker-compose.yml` 的 `ports` 左侧即可。
