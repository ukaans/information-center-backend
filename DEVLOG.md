# 开发日记

> 记录每次「加 / 改 / 删」了什么，让接手的人不用逐条翻 `git log` 也能知道项目走到哪一步。
> 代码细节看提交记录，这里只写**做了什么、为什么、影响哪里、怎么验证**。

## 使用约定

1. **只追加，不改历史**：已写下的条目不要回头润色；写错了就在新条目里更正一句。
2. **一条一行改动**：按「一个可独立回滚的单位」拆，不要把三天的工作塞进一条。
3. **倒序排列**：最新的放最上面，第一眼就能看到当前状态。
4. **模板**（复制改）：

```markdown
### YYYY-MM-DD · 一句话标题
- 类型：新增 / 修改 / 删除 / 修复 / 重构 / 文档
- 变更：动了哪些文件或目录
- 原因：为什么做
- 验证：跑过什么（`go build` / `go vet` / `make test` / `scripts/smoke.sh` 第 N 项）
- 影响：其他人需要知道什么（配置项、接口签名、表结构、约定变更）
```

## 当前进度

| 里程碑 | 内容 | 状态 |
|---|---|---|
| W1 | 工程骨架、认证、健康探针、迁移、docker-compose 部署 | ✅ 已完成 |
| W2 | `internal/ingest` 接入层（HTTP / WS），只做鉴权校验与投递 | ⬜ 未开始 |
| W3 | `internal/pipeline` 清洗 + 去重 + 落库 | ⬜ 未开始 |
| W4-W5 | `internal/analyzer` LLM 语义打标与情感判断 | ⬜ 未开始 |
| W6 | `internal/rule` 条件树匹配 | ⬜ 未开始 |
| W7 | `internal/dispatch` 告警队列消费 | ⬜ 未开始 |
| W8 | `internal/notify` 发送 / 重试 / 退避 | ⬜ 未开始 |
| W9 | `internal/api/admin/{comment,rule,alert,overview}` 后台接口 | ⬜ 未开始 |
| W10-W11 | `web/` Vue3 + Vite + Element Plus + ECharts 看板 | ⬜ 未开始 |
| W12 | 压测脚本与调优 | ⬜ 未开始 |

进度按阶段推进，**每个阶段不允许改地基**；判定标准见 `docs/W1-structure.md` 第四节（W2 加 ingest 的五步）与第六节（演化路径）。

### W1 已具备的能力

- **租户与账号**：1 个平台租户 + 3 个业务租户 + 4 个账号（种子数据），登录返回 JWT
- **接口**：`POST /api/v1/admin/auth/login`、`GET /api/v1/admin/auth/me`、`GET /health`、`GET /readyz`
- **中间件**：requestid / recover / accesslog / cors / auth / tenant / ratelimit
- **基础设施**：zap 结构化日志、统一响应体、错误码、`tenantctx`、进程内有界队列（满时 `ErrFull`）
- **数据**：5 张表（tenant / user / comment / rule / alert），golang-migrate 双向迁移
- **部署**：三阶段 Dockerfile + docker-compose（mysql / redis / backend / nginx）
- **验收**：`scripts/smoke.sh` 七项全绿；`scripts/check-deps.sh` 校验依赖方向

## 变更记录

### 2026-12-02 · 支持 IDE 一键启动（依赖容器 + 自动迁移）

- 类型：新增
- 变更：
  - 新增 `internal/config/dotenv.go`：`LoadDotEnv()` 向上查找 `.env` 并注入环境变量，已存在的环境变量不覆盖
  - `cmd/server/main.go`、`cmd/migrate/main.go` 启动时调用 `LoadDotEnv()`，本地不再需要手工导出 `MYSQL_DSN` / `REDIS_ADDR` / `JWT_SECRET`
  - 新增 `migrations/embed.go`（`//go:embed *.sql`）与 `internal/bootstrap/migrate.go`，`AUTO_MIGRATE=true` 时用内嵌迁移自动建表；DSN 自动补 `multiStatements=true`
  - `internal/bootstrap/app.go` 在 redis 连接后、装配前加入「4b. 自动迁移」，启动顺序其余不变
  - `.env.example` 补 `MYSQL_DSN` / `REDIS_ADDR` / `MYSQL_CONNECT_TIMEOUT=90s` / `AUTO_MIGRATE=true`，`LOG_FORMAT` 改 console
  - 新增 `scripts/dev.ps1`：Docker 检查 → 起 mysql+redis → 等健康 → 迁移 → `go run ./cmd/server`，并自动停掉占 8080 的 compose backend
  - 新增 `.idea/runConfigurations/{dev_up,server_local}.xml`；`.gitignore` 由 `.idea/` 改为 `.idea/*` + `!.idea/runConfigurations/`
- 原因：IntelliJ 点绿三角时程序只读进程环境变量、依赖容器和建表都要手工准备，本地启动成本高
- 验证：`go build ./...`、`go vet ./...` 均 0 退出码；`scripts/dev.ps1` 在 Docker Desktop 下跑通（依赖就绪 → 迁移 → `/health` 200）
- 影响：
  - `AUTO_MIGRATE` 从「只打日志」变为真实执行，仅限本地开发；生产/多实例仍用 `make migrate`，禁止开启
  - 本地 `.env` 的 `MYSQL_DSN` 指向 `127.0.0.1:3306`，容器内由 compose 覆盖，二者互不影响
  - IDE 运行配置开始入库，新增配置放 `.idea/runConfigurations/` 才会被 git 跟踪

### 2026-12-01 · 模块路径统一为 `information-center-backend`

- 类型：重构
- 变更：`github.com/ukaans/information-center` → `github.com/ukaans/information-center-backend`，涉及 `go.mod`、`Makefile` 的 `MODULE`、`scripts/check-deps.sh`、`scripts/init.sh` 和 20 个 Go 文件的 import，共 24 个受控文件（`DEVLOG.md` 里的历史条目按约定不改）
- 原因：仓库已改名为 `information-center-backend`；module 路径与仓库名不一致时，`go get github.com/ukaans/information-center-backend/...` 会因路径不匹配而失败
- 验证：`go build ./...`、`go vet ./...`、`go test ./...` 全部 0 退出码（单测输出显示新路径解析正常）；`bash scripts/check-deps.sh` 输出「✓ 依赖方向检查通过」；全仓已无旧路径残留
- 影响：**新增代码一律按 `github.com/ukaans/information-center-backend/...` 引用**。运行时标识故意未改 —— docker-compose 项目名 `information-center`、镜像 `information-center/backend:dev`、日志 `serviceName`、JWT `issuer`，改动它们会让已有数据卷和本地已签发 token 失效

### 2026-12-01 · 新增开发日记

- 类型：文档
- 变更：新增根目录 `DEVLOG.md`
- 原因：多人 / 多阶段推进时，`git log` 的提交信息不足以说明「当前到哪一步、下一步做什么」
- 验证：无需构建
- 影响：**后续每次改动都要在「变更记录」顶部追加一条**，否则这份日志三个月后就会失真

### 2026-12-01 · 仓库重命名为 `information-center-backend`

- 类型：修改
- 变更：GitHub 仓库由 `ukaans/information-center` 改名为 `ukaans/information-center-backend`；本地 `origin` 同步指向新地址
- 原因：仓库名需要体现它是后端服务（前端计划独立成库或独立目录）
- 验证：`git ls-remote --heads origin` 返回 `04b42fd refs/heads/main`
- 影响：**`go.mod` 的 module 路径仍是 `github.com/ukaans/information-center`，与仓库名不一致**，暂不影响本地构建；若之后要让外部 `go get` 可用，需另行统一（25 个文件）

### 2026-12-01 · 删除 `_setup` 脚手架目录

- 类型：删除
- 变更：移除 `_setup/setup.ps1`、`_setup/README-setup.md`、`_setup/推送步骤.md`，提交 `04b42fd`
- 原因：它只服务于「模板占位符替换 + 首次推送」这一次性动作，完成后其中的路径（`C:\project\Information Center`）和 `REPLACE_ME` 占位符都与实际仓库不符，留在公开仓库里只会误导人
- 验证：`git rm -r _setup` 后 `go build ./...` 仍通过
- 影响：原来的一键流程作废。新开发者按 `README.md` 的「快速开始」操作即可；需要历史版本可从 `04b42fd` 的父提交取回

### 2026-12-01 · 首次发布到个人 GitHub

- 类型：新增
- 变更：`git init -b main`，67 个文件入库；`github.com/REPLACE_ME/information-center` 全量替换为 `github.com/ukaans/information-center`（`go.mod`、`Makefile`、`scripts/check-deps.sh`、`scripts/init.sh` 及全部 Go 源文件，共 24 个受控文件）；首条提交 `b7341a6`，remote 指向 `https://github.com/ukaans/information-center.git`
- 原因：把项目托管到个人账号
- 验证：替换后 `go build ./...`、`go vet ./...` 均为 0 退出码；推送后 `git ls-remote` 与本地 HEAD 一致；GitHub API 确认 `owner=ukaans`、`private=false`、`default_branch=main`
- 影响：模块路径已固定为 `github.com/ukaans/information-center`，后续新增包按此前缀 import；`.env`、`.idea/`、`node_modules/`、`bin/` 等已在 `.gitignore` 中排除

### 2026-12-01 · W1 基线内容

- 类型：新增
- 变更：项目初始代码，即上条提交 `b7341a6` 的全部内容
- 原因：按 `docs/W1-design.md`（做什么、为什么）与 `docs/W1-structure.md`（放哪里、谁引用谁）落地 W1
- 验证：`go build ./...`、`go vet ./...`、`go test ./...` 通过；端到端验收需 `make up && make migrate && bash scripts/smoke.sh`
- 影响：分层规则只有一条 —— **依赖只能向内**（`api → service → repository → model`，`platform` / `queue` 谁都能用但不反向依赖），由 `scripts/check-deps.sh` 兜底检查

## 下一步（W2 待办）

按 `docs/W1-structure.md` 第四节，新增接入层只允许动这五处，**不应修改** `logger` / `response` / `middleware` / `model`：

1. 新建 `internal/ingest/`（`http.go` / `ws.go` / `hub.go`）
2. 新建 `internal/api/ingest/handler.go`
3. `internal/api/router.go` 加一个 `/ingest` 分组 + 3 行中间件
4. `internal/bootstrap/app.go` 加 2 行装配，启动顺序不变
5. `internal/config` 加 2 个字段（队列容量、WS 超时）

完成标准：模拟器能通过 HTTP/WS 投递，消息进入队列①，`/readyz` 能看到 worker 计数变化。
