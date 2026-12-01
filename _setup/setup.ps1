#Requires -Version 5.1
<#
.SYNOPSIS
    Information Center — W1 落地脚本：替换模块路径、初始化 git（main + dev）、推送到 GitHub。

.DESCRIPTION
    默认行为：只做本地准备（改模块路径、编译校验、git init、加 remote），
    推送前会交互确认。加 -Yes 可跳过确认。

.PARAMETER GitHubUser
    你的 GitHub 用户名，用于替换模块路径 github.com/REPLACE_ME/information-center。

.PARAMETER RepoUrl
    远程仓库地址，默认 https://github.com/<GitHubUser>/information-center.git

.PARAMETER SkipPush
    只做本地准备，不推送。

.PARAMETER Yes
    所有确认自动通过（CI / 脚本场景）。

.EXAMPLE
    .\setup.ps1 -GitHubUser alice
    .\setup.ps1 -GitHubUser alice -RepoUrl https://github.com/alice/information-center.git -Yes
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [string]$GitHubUser,
    [string]$RepoUrl,
    [switch]$SkipPush,
    [switch]$Yes
)

$ErrorActionPreference = 'Stop'
$OldModule = 'github.com/REPLACE_ME/information-center'
$NewModule = "github.com/$GitHubUser/information-center"

if (-not $RepoUrl) { $RepoUrl = "https://github.com/$GitHubUser/information-center.git" }

function Step($msg) { Write-Host "`n==> $msg" -ForegroundColor Cyan }
function Ok($msg)   { Write-Host "    OK  $msg" -ForegroundColor Green }
function Warn($msg) { Write-Host "    !!  $msg" -ForegroundColor Yellow }
function Die($msg)  { Write-Host "`n失败: $msg" -ForegroundColor Red; exit 1 }

function Confirm-Action($msg) {
    if ($Yes) { return $true }
    $a = Read-Host "$msg [y/N]"
    return ($a -eq 'y' -or $a -eq 'Y')
}

# ---------------- 0. 环境检查 ----------------
Step '检查环境'
if (-not (Get-Command go -ErrorAction SilentlyContinue)) { Die '未找到 go，请先安装 Go 1.21+（winget install GoLang.Go）' }
if (-not (Get-Command git -ErrorAction SilentlyContinue)) { Die '未找到 git，请先安装 Git' }
Ok ("go " + (& go version))
Ok ("git " + ((& git --version) -replace 'git version ', ''))

$root = (Get-Location).Path
if (-not (Test-Path (Join-Path $root 'go.mod'))) {
    Die "当前目录不是项目根（找不到 go.mod）：$root`n请先把 W1 代码解压到 C:\project\Information Center 后再运行。"
}
Ok "项目根: $root"

# ---------------- 1. 替换模块路径 ----------------
Step "替换模块路径 $OldModule -> $NewModule"
$targets = Get-ChildItem -Path $root -Recurse -File -Include *.go, go.mod, Makefile, Dockerfile, *.yml, *.yaml, *.md, *.sh, *.ps1 |
    Where-Object { $_.FullName -notmatch '\\\.git\\' -and $_.FullName -notmatch '\\node_modules\\' }

$changed = 0
foreach ($f in $targets) {
    $content = Get-Content -LiteralPath $f.FullName -Raw -Encoding UTF8
    if ($content -and $content.Contains($OldModule)) {
        $content = $content.Replace($OldModule, $NewModule)
        Set-Content -LiteralPath $f.FullName -Value $content -Encoding UTF8 -NoNewline
        $changed++
    }
}
Ok "已修改 $changed 个文件"

if (-not $Yes) {
    if (-not (Confirm-Action "模块路径已替换，继续编译校验？")) { Die '用户取消' }
}

# ---------------- 2. 编译校验 ----------------
Step '编译校验'
& go mod tidy
if ($LASTEXITCODE -ne 0) { Die 'go mod tidy 失败' }
& go build ./...
if ($LASTEXITCODE -ne 0) { Die 'go build 失败，先修好再推，不要推半成品' }
& go vet ./...
if ($LASTEXITCODE -ne 0) { Warn 'go vet 有告警（不阻断）' }
Ok '编译通过'

# ---------------- 3. git 初始化 ----------------
Step '初始化 git'
if (Test-Path (Join-Path $root '.git')) {
    Warn '.git 已存在，跳过 init（不会覆盖你的历史）'
} else {
    & git init -q -b main
    & git add -A
    & git -c user.name="$(git config user.name)" -c user.email="$(git config user.email)" commit -q -m "chore(w1): skeleton, migrations, compose, bootstrap, auth slice"
    if ($LASTEXITCODE -ne 0) { Die '首次提交失败（检查 git user.name / user.email 是否配置）' }
    & git branch dev
    & git checkout -q dev
    Ok 'main 已有首条提交；已创建并切到 dev 分支'
}

$existingRemote = (& git remote) | Where-Object { $_ -eq 'origin' }
if ($existingRemote) { & git remote remove origin }
& git remote add origin $RepoUrl
Ok "remote origin -> $RepoUrl"

# ---------------- 4. 安全自查 ----------------
Step '安全自查'
$tracked = & git status --porcelain -uall
if (Test-Path (Join-Path $root '.env')) {
    $ignored = & git check-ignore .env
    if ($ignored) { Ok '.env 已被忽略，不会被提交' } else { Warn '.env 未被忽略！请检查 .gitignore' }
}
$status = & git status --short
if ($status) { Warn "有未提交改动:$([Environment]::NewLine)$status" } else { Ok '工作区干净' }

# ---------------- 5. 推送 ----------------
if ($SkipPush) {
    Step '已跳过推送（-SkipPush）'
    Write-Host "`n接下来手动执行：`n  git push -u origin main`n  git push -u origin dev`n"
    exit 0
}

Write-Host "`n即将推送：" -ForegroundColor Yellow
Write-Host "  main <- 首条提交"
Write-Host "  dev  <- 与 main 相同起点"
if (-not (Confirm-Action "确认推送到 $RepoUrl ？")) { Die '用户取消推送' }

Step '推送 main'
& git push -u origin main
if ($LASTEXITCODE -ne 0) { Die '推送 main 失败（仓库是否已创建？是否有权限？）' }

Step '推送 dev'
& git push -u origin dev
if ($LASTEXITCODE -ne 0) { Die '推送 dev 失败' }

Step '完成'
& git branch -a
Write-Host "`n本地起服务：`n  copy .env.example .env`n  docker compose -f deploy/docker-compose.yml up -d --build mysql redis backend`n  docker compose -f deploy/docker-compose.yml --profile tools run --rm migrate`n" -ForegroundColor Cyan
