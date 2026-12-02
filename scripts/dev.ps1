# 本地一键启动（Windows）：依赖容器 → 等待就绪 → 迁移 → server
#
# 用法：
#   powershell -ExecutionPolicy Bypass -File scripts/dev.ps1
#   或在 IntelliJ 里直接运行本文件 / 使用 “dev-up” 运行配置
#
# 与 make up 的区别：只起 mysql + redis，backend 在本机跑，方便打断点和改完即生效。

[CmdletBinding()]
param(
    # 跳过 migrate（AUTO_MIGRATE=true 时 server 启动时也会自动迁移）
    [switch]$SkipMigrate
)

$ErrorActionPreference = 'Stop'

# 中文输出在 IntelliJ / Windows Terminal 里统一走 UTF-8，避免乱码
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$OutputEncoding = [System.Text.Encoding]::UTF8

$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

$composeFile = 'deploy/docker-compose.yml'
$composeArgs = @('compose', '-f', $composeFile)

function Write-Step($text) { Write-Host "==> $text" -ForegroundColor Cyan }

# ---- 0. 前置检查 ----
docker info *> $null
if ($LASTEXITCODE -ne 0) {
    throw 'Docker 未运行：请先启动 Docker Desktop'
}
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    throw '未找到 go 命令：请确认 Go SDK 已安装并加入 PATH'
}

if (-not (Test-Path '.env')) {
    Copy-Item '.env.example' '.env'
    Write-Host '已从 .env.example 生成 .env，可按需修改后重跑' -ForegroundColor Yellow
}

# ---- 1. 依赖容器 ----
Write-Step '启动依赖容器 mysql + redis'
docker @composeArgs up -d mysql redis
if ($LASTEXITCODE -ne 0) { throw 'docker compose 启动失败' }

# 本地进程要用 8080，先让 compose 里的 backend 让位
$backendId = docker @composeArgs ps -q backend
if ($backendId) {
    Write-Host '检测到 compose 的 backend 容器在运行，停止它以免占用 8080' -ForegroundColor Yellow
    docker @composeArgs stop backend *> $null
}

# ---- 2. 等 mysql 健康 ----
Write-Step '等待 mysql 就绪（首次初始化约 30s）'
$mysqlId = docker @composeArgs ps -q mysql | Select-Object -First 1
if (-not $mysqlId) { throw '未找到 mysql 容器' }

$status = ''
$deadline = (Get-Date).AddMinutes(3)
while ((Get-Date) -lt $deadline) {
    $status = docker inspect -f '{{.State.Health.Status}}' $mysqlId
    if ($status -eq 'healthy') { break }
    if ($status -eq 'unhealthy') {
        throw "mysql 容器 unhealthy，查看日志：docker compose -f $composeFile logs mysql"
    }
    Start-Sleep -Seconds 2
}
if ($status -ne 'healthy') { throw '等待 mysql 就绪超时（3 分钟）' }

# ---- 3. 迁移 ----
if (-not $SkipMigrate) {
    Write-Step '执行数据库迁移'
    go run ./cmd/migrate up
    if ($LASTEXITCODE -ne 0) { throw '数据库迁移失败' }
}

# ---- 4. 启动 server ----
Write-Step '启动 server：http://localhost:8080/health（Ctrl+C 停止）'
go run ./cmd/server
