# Information Center

一个从零实现的内容舆情监测平台：模拟数据源持续上报玩家发言 → 清洗去重 → LLM 语义打标与情感判断 → 规则引擎匹配 → 命中推送告警 → 后台看板。

> 所有数据由模拟器生成，不含任何真实业务内容；项目为通用架构演示，与任何公司、产品的实现无关。

## 技术栈

| 层 | 选型 |
|---|---|
| 后端 | Go + Gin + GORM |
| 数据库 | MySQL 8（golang-migrate 管理表结构） |
| 缓存 / 状态 | Redis 7 |
| 模型 | OpenAI 兼容 HTTP 直连（无 Agent 框架） |
| 前端 | Vue3 + Vite + Element Plus + ECharts + Pinia |
| 部署 | docker-compose（mysql + redis + backend + nginx） |
| 可观测 | zap 结构化日志 + request_id |

## 快速开始

```bash
cp .env.example .env          # 本地开发用，已被 .gitignore 忽略
make up                       # 起 mysql/redis/backend/nginx
make migrate                  # 建表 + 种子数据
bash scripts/smoke.sh         # 验收：7 项全绿
```

打开 http://localhost:8080/health 与 http://localhost:8080/readyz 查看探针。

### Windows + IntelliJ 一键启动（backend 在本机跑，方便调试）

`cmd/server` 启动时会自动读取项目根目录的 `.env`（找不到就用系统环境变量），
`.env` 里的 `AUTO_MIGRATE=true` 会让首次启动自动建表，所以只需一个动作：

1. IntelliJ 安装 Go 插件（Ultimate 自带；Community 不支持 Go 调试），
   `File → Project Structure → Project SDK` 选择本机 Go SDK。
2. 运行配置下拉框选 **`dev-up (deps + migrate + server)`**，点绿色运行。
   它执行 `scripts/dev.ps1`：生成 `.env` → `docker compose up -d mysql redis` → 等 mysql 健康 → 迁移 → `go run ./cmd/server`。
3. 只想打断点调代码时用 **`server (local)`** 配置；前提是依赖容器已经在跑。

等价的手工命令：

```powershell
Copy-Item .env.example .env
docker compose -f deploy/docker-compose.yml up -d mysql redis
go run ./cmd/server            # AUTO_MIGRATE=true 自动建表
```

> compose 的 backend 容器同样会占用 8080，`dev.ps1` 会自动把它停掉；
> 想跑完整容器栈仍用 `make up`。`make` 需要 bash，Windows 下用 `scripts/dev.ps1` 代替。

演示账号（仅本地种子数据）：

| 租户 | 账号 | 密码 | 角色 |
|---|---|---|---|
| platform | admin | Admin@123 | super_admin |
| proj-alpha | alpha_ops | Tenant@123 | tenant_admin |
| proj-beta | beta_ops | Tenant@123 | tenant_admin |
| proj-gamma | gamma_ops | Tenant@123 | tenant_admin |

## 架构：四段流水线

```
ingest(WS/HTTP)         只做鉴权、校验、投递，不做业务
   ↓ 队列①（有界）
pipeline                清洗 → 去重 → analyzer(LLM)
   ↓ 落库
rule                    扫描新内容 → 条件树匹配（优先级短路）
   ↓ 命中
队列②（有界）→ dispatch → notify（重试 / 退避 / 独立超时）
   ↓
admin API + 看板
```

三个关键取舍：

1. **接入只做投递** —— 慢任务（LLM）不能占接口线程。
2. **告警独立队列 + outbox** —— 告警先落 `alerts` 表成 `pending` 再入队，发送失败不反压分析链路，进程重启也能补发。
3. **提示词外置到配置** —— 调效果不发版。

## 目录

```
cmd/            server（常驻进程）/ migrate（迁移 CLI）
internal/
  bootstrap/    依赖装配 + 启动顺序 + 优雅关闭（唯一知道所有模块的地方）
  config/       env 加载与校验，缺必填项直接退出
  platform/     logger / tenantctx / response / apperr / idgen（横切设施）
  middleware/   requestid / recover / accesslog / cors / auth / tenant / ratelimit
  model/        5 张表的 GORM 模型
  repository/   唯一允许出现 SQL 的地方
  service/      跨模块编排
  api/          router + health + admin 各功能域 handler
  queue/        有界队列抽象 + 进程内实现（可换 Redis Stream）
migrations/     golang-migrate SQL（up/down 成对）
deploy/         docker-compose / Dockerfile / nginx
scripts/        smoke.sh（验收）/ check-deps.sh（依赖方向）/ init.sh（替换模块路径）
docs/           设计文档
```

依赖方向只向内：`api → service → repository → model`，`platform`/`queue` 谁都能用但不反向依赖。`make test` 会跑 `scripts/check-deps.sh` 检查违规。

## 文档

- [开发日记](DEVLOG.md)：**接手先看这份** —— 当前进度、每次改动记录、下一步待办
- [W1 落地设计](docs/W1-design.md)：表结构、启动顺序、路由分组、技术取舍
- [W1 目录与分层](docs/W1-structure.md)：文件级目录树、import 规则、演化路径

## 开发

```bash
make test     # go vet + go test + 依赖方向检查
make fmt      # gofmt + go mod tidy
make logs     # 跟 backend 日志
make down     # 停止（保留数据卷）
```

本地直跑所需的 `MYSQL_DSN` / `REDIS_ADDR` / `JWT_SECRET` 已写进 `.env.example`；
程序会自己加载 `.env`，IDE 里不用再手填环境变量。

## License

MIT
