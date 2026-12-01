# W1 目录与分层（施工图）

> 这份文档是写代码时对照用的。上一份 `W1-design.md` 讲"做什么、为什么"，这份讲"放哪里、谁可以引用谁"。
> 原则：**目录结构是给未来的自己看的，不是给面试官看的。** 所以只建 W1 真会写文件的目录，不建空壳。

---

## 一、W1 结束时的真实目录树

标注说明：`[W1]` 本次落地；`[W2+]` 之后才建，现在一个都不建。

```
opinion-monitor/
├── cmd/
│   └── server/
│       └── main.go                  [W1] 30 行以内，只做三件事：调 bootstrap、拿返回码、os.Exit
│
├── internal/
│   ├── bootstrap/                   [W1] 唯一"知道所有模块"的地方
│   │   ├── app.go                   Run(ctx)：从加载配置到监听端口的完整顺序
│   │   ├── deps.go                  Deps 结构体：所有依赖挂在一个 struct 上，显式传递
│   │   ├── migrate.go               AUTO_MIGRATE 开关时的兜底迁移（默认不走）
│   │   └── shutdown.go              优雅关闭序列（反序 + 分阶段超时）
│   │
│   ├── config/
│   │   ├── config.go                Config 结构体 + Load()
│   │   └── validate.go              Validate()：缺必填项直接返回 error，不降级
│   │
│   ├── platform/                    [W1] 横切设施，不含任何业务判断
│   │   ├── logger/
│   │   │   ├── logger.go            New(cfg)、包级全局 logger、Sync()
│   │   │   └── ctx.go               WithLogger / FromCtx，往 ctx 塞带 request_id 的 logger
│   │   ├── tenantctx/
│   │   │   └── tenantctx.go         With(ctx, tid) / From(ctx) / RoleFrom(ctx)，约 40 行
│   │   ├── response/
│   │   │   └── response.go          OK(c, data) / Fail(c, err) / FailCode(c, code, msg)
│   │   └── apperr/
│   │       └── apperr.go            错误码常量 + Error{Code, Msg, Cause} + Wrap/Is
│   │
│   ├── middleware/                  [W1] 六个，每个一个文件
│   │   ├── requestid.go             生成/透传 X-Request-Id
│   │   ├── recover.go               panic → 500 + 堆栈入日志，不吞
│   │   ├── accesslog.go             方法/路径/状态/耗时/租户/request_id
│   │   ├── cors.go                  仅 dev 生效，生产由 nginx 管
│   │   ├── auth.go                  JWT 解析 → 塞 user_id/role/tid 进 ctx
│   │   └── tenant.go                super_admin 的 X-Tenant-Id 覆盖 + 兜底校验
│   │
│   ├── model/                       [W1] 五张表五个文件，只有 struct + gorm tag
│   │   ├── tenant.go
│   │   ├── user.go
│   │   ├── comment.go
│   │   ├── rule.go
│   │   └── alert.go
│   │
│   ├── repository/                  [W1] 只写两个，其余等真用到再写
│   │   ├── db.go                    Open()：连接池参数 + Ping with backoff
│   │   ├── tenant.go                GetByCode / ListActive
│   │   └── user.go                  GetByTenantAndUsername / GetByID / UpdateLastLogin
│   │
│   ├── service/
│   │   └── auth.go                  [W1] Login(tenantCode, username, pwd) → (token, user, err)
│   │
│   ├── api/
│   │   ├── router.go                [W1] 分组 + 挂中间件，不含任何 handler 逻辑
│   │   ├── health/
│   │   │   └── handler.go           [W1] Health / Ready（读 bootstrap 注入的 readiness 状态）
│   │   └── admin/
│   │       └── auth/
│   │           └── handler.go       [W1] Login / Me
│   │
│   ├── queue/
│   │   ├── queue.go                 [W1] 接口：Push / Pop / Close / Len。只有这四个方法
│   │   └── memory.go                [W1] 有界 channel 实现 + 满时返回 ErrFull
│   │
│   └── ingest/                      [W2] http.go / ws.go / hub.go
│       pipeline/                    [W3] clean.go / dedup.go / consumer.go
│       analyzer/                    [W4] client.go / prompt.go / parser.go / fallback.go
│       rule/                        [W6] schema.go / compile.go / matcher.go / snapshot.go
│       dispatch/                    [W7] worker.go / pool.go
│       notify/                      [W8] sender.go / feishu.go / mail.go / retry.go
│
├── migrations/
│   ├── 000001_init.up.sql           [W1] 五张表
│   ├── 000001_init.down.sql         [W1] 反序 DROP
│   ├── 000002_seed.up.sql           [W1] 1 平台租户 + 3 业务租户 + 4 个账号
│   └── 000002_seed.down.sql         [W1]
│
├── deploy/
│   ├── docker-compose.yml           [W1]
│   ├── Dockerfile                   [W1] 三阶段：deps → builder → runtime，target 供 migrate 复用
│   └── nginx/default.conf           [W1] / → 静态（可空目录），/api → backend
│
├── scripts/
│   ├── smoke.sh                     [W1] 七条验收命令，一条命令跑完
│   └── check-deps.sh                [W1] 检查 import 方向有没有违规（见 §二）
│
├── configs/
│   └── config.example.yaml          [W1] 只列非敏感项；密码走 .env
├── .env.example                     [W1]
├── Makefile                         [W1] up/down/logs/migrate/migrate-down/test/build/smoke
├── go.mod
├── .gitignore
└── docs/
    ├── W1-design.md
    └── W1-structure.md              ← 本文
```

**数量感**：W1 一共约 **30 个 Go 文件**，其中 15 个在 60 行以内。如果写完发现文件数超过 45，说明抽象做多了。

---

## 二、分层规则：只有一条

> **依赖只能向内（向 model、向 platform），绝不能横向跨同级业务模块。**

```
        cmd/server
            │
            ▼
        bootstrap ──────────────┐
            │                   │
   ┌────────┼────────┐          │
   ▼        ▼        ▼          ▼
  api ──► service ──► repository ──► model
   │        │             │           ▲
   └────────┴─────────────┴───────────┘
            │
            ▼
        platform / queue        （谁都能用，它们不反过来 import 任何人）
```

允许的引用：

| 包 | 可以 import |
|---|---|
| `model` | 只有标准库 + gorm tag（不 import 任何 internal 包） |
| `platform/*` | 只有标准库 |
| `queue` | 只有标准库 |
| `repository` | `model`、`platform` |
| `service` | `repository`、`model`、`platform`、`queue` |
| `api/*` | `service`、`model`、`platform`、`middleware`、`queue` |
| `middleware` | `platform`、`repository`（只用来查角色）、`model` |
| `bootstrap` | 全部 |
| `cmd/*` | 只 import `bootstrap` |

明确禁止的四条：

1. **`internal/*` 之间不得成环**（Go 编译器会拦，但设计时就要避免"看起来需要互相引用"）
2. **`repository` 不得 import `service` / `api`**
3. **`model` 不得 import 任何 `internal` 包**（否则模型层会被业务污染，W3 之后会痛）
4. **任何包不得 import `bootstrap`**（bootstrap 是终点，不是工具）

`scripts/check-deps.sh` 用 `go list -f '{{.ImportPath}} {{join .Imports " "}}'` 输出后 grep 违规边，20 行能写完。个人项目用它跑在 `make test` 前面就够了，不必上 CI。

---

## 三、四个"为什么"

### 3.1 为什么 bootstrap 单独成包，不写在 main.go

`main.go` 一旦超过 100 行，就会变成"顺手在这加一句"的地方，最后没人说得清启动顺序。而**启动顺序是这个项目少数几个能讲的技术点之一**（消费者先于 HTTP 起、ready 后置、关闭反序），把它放在一个读起来像流程图的文件里，面试时可以直接翻开给人看。

`bootstrap.Deps` 把所有依赖挂在一个 struct 上显式传递，而不是每层自己 `New`：这样"谁依赖谁"在编译期就固定了，也避免 repository 里偷偷 `redis.NewClient()`。

### 3.2 为什么叫 `platform/` 而不是 `pkg/` 或 `common/`

`pkg/` 和 `common/` 都是"我不知道放哪"的垃圾桶，最终会变成什么都往里塞。`platform/` 的语义边界很清楚：**跨模块的基础设施，且不含任何业务判断**。

判断标准一句话：**一个文件里出现 `if tenant` 或 `if status == "pending"`，它就不属于 platform。** tenantctx 是例外——它只做"存取"，不做"判断"，四条函数，四个参数。

### 3.3 为什么 repository 只有两个文件

repository 的职责只有一件事：**把 SQL 关在一个地方**，让上层不知道表长什么样。W1 只有登录这一个查询场景，就只写两个文件。

不要为了"分层看起来很完整"给五张表各建一个 repo 再填满空函数——那是典型的形式主义，W3 真正写去重和分页时你会发现签名全错。

### 3.4 为什么 api 按功能域分目录，而不是一个 handler 包

`api/admin/auth/handler.go`、`api/admin/comment/handler.go`……每个功能域一个包。反例是 `handlers.go` 里放 20 个函数，W9 一次性写完三组接口后，那个文件会到 800 行，改一处要滚动半天。

代价是包变多（W12 会有 15 个左右）。这个代价换来的是：**改规则相关代码时，只需要打开 `rule/` 和 `api/admin/rule/` 两个目录**。

---

## 四、验证目录对不对：W2 加 ingest 的五步

这是判断"地基稳不稳"的唯一可靠方法。写到这里如果发现需要改地基，说明 W1 白干。

| 步骤 | 改什么 | 不改什么 |
|---|---|---|
| 1 | 新建 `internal/ingest/`（3 个文件） | — |
| 2 | 新建 `internal/api/ingest/handler.go` | — |
| 3 | `api/router.go` 加一个 `r.Group("/ingest")` + 3 行中间件 | 已有分组的任何一行 |
| 4 | `bootstrap/app.go` 加 2 行装配 | 启动顺序 |
| 5 | `config` 加 2 个字段（队列容量、WS 超时） | 其余所有包 |

**只要第 5 步需要动到 `logger`、`response`、`middleware`、`model`，就说明 W1 的横切层设计错了。**

---

## 五、命名与文件约定

- 包名全小写，不加下划线：`tenantctx`，不是 `tenant_ctx`
- 接口不加 `I` 前缀：`queue.Queue`。单方法接口用 `-er`：`Sender`、`Notifier`
- `ctx context.Context` 永远是第一个参数
- 错误变量 `ErrXxx`，哨兵错误放包级
- 一个文件不超过 300 行；超过就说明该拆了
- 不在 `init()` 里做任何事（依赖关系必须显式）
- 时间统一在边界处转 UTC，`internal` 内部不出现 `time.Local`

---

## 六、W1 之后目录的演化路径（不用改地基的前提）

| 阶段 | 新增目录 | 是否动地基 |
|---|---|---|
| W2 | `internal/ingest`、`internal/api/ingest`、`cmd/simulator` | 否 |
| W3 | `internal/pipeline` | 否 |
| W4-W5 | `internal/analyzer` | 否 |
| W6 | `internal/rule` | 否 |
| W7 | `internal/dispatch` | 否（queue 接口已在 W1 定好） |
| W8 | `internal/notify` | 否 |
| W9 | `internal/api/admin/{comment,rule,alert,overview}` | 否 |
| W10-W11 | `web/` | 否 |
| W12 | `deploy/` 增加压测脚本 | 否 |

如果某个阶段发现"必须改地基"，最可能的原因是 W1 把某个横切能力写死了（比如日志写死文件、错误码写死字符串）。这类问题要在 W1 收尾时自查一遍。
