# W1 落地设计（P1 骨架）

> 目标：`docker compose up` 一条命令起全栈，`/health` 与 `/readyz` 返回正常，migration 可重放，路由分组与启动顺序定型。
> 本文只定设计，不含业务实现。W2 的 ingest、W3 的 pipeline 都在这份骨架上加模块，不改骨架。

---

## 0. 先定三个原则（后面所有细节都从这三条推出来）

1. **依赖显式注入，不用反射容器**。依赖总数 < 15，不需要 wire/dig。构造函数一把梭，`main` 里能一眼看完整个装配过程——面试时这比"我用了依赖注入框架"更有说服力。
2. **队列是可替换的实现，不是架构**。`queue.Queue` 是接口，W1 只有 `memory` 一种实现。换 Redis Stream 是改一个文件，不是改调用点。
3. **落库先于入队**。凡是"丢了要出事故"的数据（告警），必须先写 MySQL 再进队列。队列只是加速器，DB 才是账本。这一条直接决定了进程内队列敢不敢用。

---

## 1. 目录结构

按 **业务模块分包**，不按 `handler/service/repo` 三层切。理由是这套系统的模块边界本来就是按流水线切的（ingest → pipeline → analyzer → rule → dispatch → notify），按模块分，一个模块的改动落在一个目录里；按三层分，一次改动要横跨三个目录，且 `service` 包最终会变成什么都往里塞的垃圾桶。

```
.
├── cmd/
│   ├── server/main.go          # 唯一常驻进程
│   ├── migrate/main.go         # 独立迁移 CLI（up/down/version）
│   └── simulator/main.go       # W2 起的模拟器，独立进程
├── internal/
│   ├── config/                 # env + yaml 加载，启动即校验，缺必填项直接退出
│   ├── bootstrap/              # 依赖装配 + 启动/关闭顺序（唯一"知道所有模块"的地方）
│   ├── platform/               # 横切能力，不含业务
│   │   ├── logger/             # zap 封装 + request_id 注入
│   │   ├── tenantctx/          # 从 ctx 取/放 tenant_id，唯一入口
│   │   ├── response/           # 统一响应体 + 错误码
│   │   ├── apperr/             # 带 code 的错误类型
│   │   └── idgen/              # 雪花/uuid，用于 request_id、event_id
│   ├── middleware/             # requestid / recover / accesslog / auth / tenant / ratelimit
│   ├── model/                  # GORM 模型，1:1 对应 5 张表
│   ├── repository/             # 数据访问，唯一允许出现 db.Model 的地方
│   ├── queue/                  # queue.go(接口) + memory.go(有界 channel 实现)
│   ├── ingest/                 # W2：http.go / ws.go / hub.go
│   ├── pipeline/               # W3：clean.go / dedup.go / consumer.go
│   ├── analyzer/               # W4：client.go / prompt.go / parser.go / fallback.go
│   ├── rule/                   # W6：schema.go / compile.go / matcher.go / snapshot.go
│   ├── dispatch/               # W7：worker.go / pool.go
│   ├── notify/                 # W8：sender.go / feishu.go / mail.go / retry.go
│   ├── service/                # 跨模块编排（如"规则命中 → 建告警 → 入队"）
│   └── api/
│       ├── router.go           # 路由注册总入口，只做分组和挂中间件
│       ├── health/             # /health /readyz
│       ├── ingest/             # 对外接入手（无统一响应包装）
│       └── admin/              # 后台手：auth/overview/content/rule/alert/source/setting
├── migrations/                 # 0001_init.up.sql / .down.sql ...（golang-migrate 命名）
├── deploy/
│   ├── docker-compose.yml
│   ├── Dockerfile              # 多阶段：builder → distroless/alpine
│   └── nginx/default.conf
├── web/                        # Vue3 + Vite（W10）
├── configs/config.example.yaml
├── Makefile
└── docs/
```

`internal/` 全部不可被外部 import，`cmd/*` 只做参数解析和调 `bootstrap`。

---

## 2. docker-compose.yml

```yaml
name: opinion-monitor

x-logging: &default-logging
  driver: json-file
  options:
    max-size: "10m"
    max-file: "3"

services:
  mysql:
    image: mysql:8.0.36
    command:
      - --character-set-server=utf8mb4
      - --collation-server=utf8mb4_0900_ai_ci
      - --default-time-zone=+00:00          # 全链路 UTC，见 §5 取舍
      - --max-connections=200
      - --slow-query-log=1
      - --long-query-time=0.5
    environment:
      MYSQL_ROOT_PASSWORD: ${MYSQL_ROOT_PASSWORD:-rootpass}
      MYSQL_DATABASE: ${MYSQL_DATABASE:-opinion}
      MYSQL_USER: ${MYSQL_USER:-app}
      MYSQL_PASSWORD: ${MYSQL_PASSWORD:-apppass}
      TZ: UTC
    ports: ["3306:3306"]
    volumes:
      - mysql_data:/var/lib/mysql
    healthcheck:
      test: ["CMD", "mysqladmin", "ping", "-h", "127.0.0.1", "-u", "root", "-p$$MYSQL_ROOT_PASSWORD"]
      interval: 5s
      timeout: 3s
      retries: 20
      start_period: 30s
    logging: *default-logging

  redis:
    image: redis:7.2-alpine
    command:
      - redis-server
      - --appendonly
      - "no"
      - --maxmemory
      - 256mb
      - --maxmemory-policy
      - volatile-lru          # 只淘汰带 TTL 的 key：去重 key 全带 TTL，刻意保留
    ports: ["6379:6379"]
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 3s
      retries: 10
    logging: *default-logging

  migrate:
    build:
      context: ..
      dockerfile: deploy/Dockerfile
      target: migrate
    command: ["-path", "/migrations", "-database", "mysql://${MYSQL_USER:-app}:${MYSQL_PASSWORD:-apppass}@tcp(mysql:3306)/${MYSQL_DATABASE:-opinion}?multiStatements=true", "up"]
    depends_on:
      mysql: { condition: service_healthy }
    restart: "no"
    profiles: ["tools", "full"]    # 默认不跑，避免每次都 no-op

  backend:
    build:
      context: ..
      dockerfile: deploy/Dockerfile
      target: server
    environment:
      APP_ENV: dev
      HTTP_ADDR: ":8080"
      MYSQL_DSN: "${MYSQL_USER:-app}:${MYSQL_PASSWORD:-apppass}@tcp(mysql:3306)/${MYSQL_DATABASE:-opinion}?parseTime=true&loc=UTC&charset=utf8mb4"
      REDIS_ADDR: "redis:6379"
      LOG_LEVEL: debug
      AUTO_MIGRATE: "false"       # 生产/联调都关，交给 migrate 容器
    ports: ["8080:8080"]
    depends_on:
      mysql: { condition: service_healthy }
      redis: { condition: service_healthy }
    healthcheck:
      test: ["CMD", "wget", "-qO-", "http://127.0.0.1:8080/health"]
      interval: 10s
      timeout: 3s
      retries: 5
      start_period: 10s
    restart: unless-stopped
    logging: *default-logging

  nginx:
    image: nginx:1.27-alpine
    ports: ["80:80"]
    volumes:
      - ./nginx/default.conf:/etc/nginx/conf.d/default.conf:ro
      - ../web/dist:/usr/share/nginx/html:ro   # 前端未构建时是空目录，nginx 只反代 /api
    depends_on:
      backend: { condition: service_started }

volumes:
  mysql_data:
```

**注意三个刻意的选择**

| 选择 | 理由 |
|---|---|
| `migrate` 用 `profiles: [tools, full]`，默认不启动 | 每次 `up` 都跑一次迁移是噪音；显式 `make migrate` 更可控，也不会有"两个实例同时跑迁移抢锁"的问题 |
| backend 的 `depends_on` 用 `service_healthy` 而非 `service_started` | MySQL 容器起来到能接连接有 20~30s；只等 started 会让后端在 retry 循环里刷错误日志 |
| `AUTO_MIGRATE` 默认 false，但代码里保留开关 | 本地纯 `go run` 调试时不用起 migrate 容器，省一步 |

**服务内部仍要自己重试连接**，不能依赖 compose 的 healthcheck——那只是 compose 的能力，`go run` / k8s 场景没有它。

---

## 3. MySQL 表结构（5 张表）

通用约定：`utf8mb4_0900_ai_ci`；时间统一 `DATETIME(3)` 存 UTC；主键 `BIGINT UNSIGNED`；不加物理外键（见取舍 5.3）。

### 3.1 tenants

```sql
CREATE TABLE tenants (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  code       VARCHAR(64)  NOT NULL COMMENT '租户编码，登录时选择/URL 携带',
  name       VARCHAR(128) NOT NULL COMMENT '展示名，模拟的项目/游戏名',
  status     TINYINT      NOT NULL DEFAULT 1 COMMENT '1=启用 0=停用',
  timezone   VARCHAR(64)  NOT NULL DEFAULT 'Asia/Shanghai' COMMENT '仅用于展示层转换',
  created_at DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_code (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
```

### 3.2 users

```sql
CREATE TABLE users (
  id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  tenant_id     BIGINT UNSIGNED NOT NULL COMMENT '所属租户；平台超管挂在 code=platform 的租户下',
  username      VARCHAR(64)  NOT NULL,
  password_hash VARCHAR(100) NOT NULL COMMENT 'bcrypt，60 字符，留余量',
  role          VARCHAR(16)  NOT NULL DEFAULT 'member' COMMENT 'super_admin/tenant_admin/member',
  status        TINYINT      NOT NULL DEFAULT 1,
  last_login_at DATETIME(3)  NULL,
  created_at    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_tenant_username (tenant_id, username),
  KEY idx_tenant_status (tenant_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
```

> 用户名唯一性做在 `(tenant_id, username)` 而不是全局：不同租户可以有同名账号，且不会泄露"这个用户名在别处存在"。超管不特殊建表，靠 `role` 区分，避免两套登录逻辑。

### 3.3 comments

> 表名 `comments`（原 `contents`）。改名理由与注意事项见 §5.4；`alerts.comment_id`、唯一索引名已同步。

```sql
CREATE TABLE comments (
  id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  tenant_id       BIGINT UNSIGNED NOT NULL,
  platform        VARCHAR(32)   NOT NULL COMMENT '来源平台标识，模拟器生成',
  external_id     VARCHAR(128)  NOT NULL DEFAULT '' COMMENT '源端消息 id',
  author_id       VARCHAR(128)  NOT NULL DEFAULT '' COMMENT '源端用户标识（哈希后）',
  author_name     VARCHAR(128)  NOT NULL DEFAULT '',
  body            TEXT          NOT NULL COMMENT '归一化后的正文',
  body_hash       CHAR(64)      NOT NULL COMMENT 'sha256(归一化正文)，跨窗口去重用',
  dedup_key       CHAR(64)      NOT NULL COMMENT 'sha256(tenant|platform|author|body_hash|时间桶)',
  publish_at      DATETIME(3)   NOT NULL COMMENT '源端发布时间，已归一为 UTC',
  ingested_at     DATETIME(3)   NOT NULL COMMENT '本系统入库时间，UTC',
  sentiment       VARCHAR(16)   NOT NULL DEFAULT 'unknown' COMMENT 'positive/neutral/negative/unknown',
  sentiment_score DECIMAL(4,3)  NULL COMMENT '模型置信度 0~1',
  tags            JSON          NULL COMMENT '["辱骂","外挂","退款"]，模型产出，W11 按它筛选',
  interactions    JSON          NULL COMMENT '{"like_count":12,"reply_count":3}，源端互动数据',
  analyze_status  VARCHAR(16)   NOT NULL DEFAULT 'pending' COMMENT 'pending/done/failed/skipped',
  analyze_error   VARCHAR(512)  NOT NULL DEFAULT '' COMMENT '失败原因，降级留痕',
  analyzed_at     DATETIME(3)   NULL,
  raw_payload     JSON          NULL COMMENT '原始上报，排障用',
  created_at      DATETIME(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at      DATETIME(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_tenant_dedup (tenant_id, dedup_key) COMMENT 'DB 层幂等兜底，Redis 漏了也不重复入库',
  KEY idx_tenant_ingested (tenant_id, ingested_at),
  KEY idx_tenant_sentiment (tenant_id, sentiment, ingested_at),
  KEY idx_tenant_publish (tenant_id, platform, publish_at),
  KEY idx_tenant_analyze (tenant_id, analyze_status),
  FULLTEXT KEY ft_body (body) WITH PARSER ngram COMMENT 'W11 关键词检索；量级 < 10w 时 LIKE 也够',
  -- 可选，W11 再评估：KEY idx_tags ((CAST(tags->'$[*]' AS CHAR(32) ARRAY)))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
```

三个字段的用意，面试必问：

- `body_hash` vs `dedup_key` 分开存：前者是"内容是否重复"的纯语义指纹，后者是"这条消息是否已处理"的幂等键（带了平台、作者、时间桶）。分开才能回答"这条内容被几个平台转了几次"这类问题。
- `analyze_status` + `analyze_error`：分析失败不丢数据、不阻塞，留下可重放的状态位（W5 的失败降级就靠这两个字段）。
- `publish_at` / `ingested_at` 双时间：延迟指标（P95）必须用 `ingested_at - publish_at` 算，只有一个时间戳算不出来。

### 3.4 rules

```sql
CREATE TABLE rules (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  tenant_id   BIGINT UNSIGNED NOT NULL,
  name        VARCHAR(128) NOT NULL,
  description VARCHAR(512) NOT NULL DEFAULT '',
  enabled     TINYINT      NOT NULL DEFAULT 1,
  priority    INT          NOT NULL DEFAULT 100 COMMENT '数值小的先匹配，命中即短路',
  match_mode  VARCHAR(8)   NOT NULL DEFAULT 'AND' COMMENT '顶层组合：AND/OR',
  conditions  JSON         NOT NULL COMMENT '条件树，结构见下',
  severity    VARCHAR(16)  NOT NULL DEFAULT 'warning' COMMENT 'critical/warning/info，进告警体与排序',
  version     INT          NOT NULL DEFAULT 1 COMMENT '每次保存 +1，供内存快照热更新比对',
  created_at  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at  DATETIME(3)  NULL COMMENT '软删：告警历史还要引用 rule_id',
  PRIMARY KEY (id),
  KEY idx_tenant_enabled (tenant_id, enabled, priority),
  KEY idx_tenant_updated (tenant_id, updated_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
```

条件树（存 JSON，不拆关系表）：

```json
{
  "mode": "AND",
  "children": [
    { "field": "sentiment", "op": "in",     "value": ["negative"] },
    { "field": "body",      "op": "contains_any", "value": ["外挂", "退款", "骗"] },
    {
      "mode": "OR",
      "children": [
        { "field": "tags",      "op": "contains_any", "value": ["辱骂"] },
        { "field": "interactions.like_count", "op": "gte", "value": 100 }
      ]
    }
  ]
}
```

字段白名单：`sentiment` / `body` / `tags` / `platform` / `author_id` / `interactions.like_count` / `publish_at`。
算子白名单：`eq` / `in` / `contains_any` / `contains_all` / `not_in` / `gte` / `lte` / `regex`（regex 默认禁用，防 ReDoS）。

> 互动数放 `interactions` JSON 而不是平铺列：需求清单里只有"互动数"一项，但真实场景一定还有转发/收藏。平铺一列，加一个指标就要改 DDL + model + 前端；放 JSON 则匹配引擎按 `interactions.like_count` 取值即可，缺字段按 0 处理（正好服务于 W3 的"字段缺失"脏数据场景）。注意：**只有 JSON 里的数值会被比较，不要指望 MySQL 给 JSON 内层建索引**——规则匹配在内存里做，不需要索引。

> **没有 `actions` 列**（原 `actions JSON` 已删）：渠道归租户级配置，模板归全局配置，节流归运行时状态，三者都不属于"这条规则"。详见 §5.5。规则只管"要不要报"和"多紧急"。

### 3.5 alerts

```sql
CREATE TABLE alerts (
  id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  tenant_id     BIGINT UNSIGNED NOT NULL,
  rule_id       BIGINT UNSIGNED NOT NULL,
  comment_id    BIGINT UNSIGNED NOT NULL,
  rule_name     VARCHAR(128) NOT NULL DEFAULT '' COMMENT '命中时快照，规则改名/删除后历史仍可读',
  channel       VARCHAR(32)  NOT NULL DEFAULT 'feishu' COMMENT 'feishu/mail/webhook',
  status        VARCHAR(16)  NOT NULL DEFAULT 'pending' COMMENT 'pending/sending/sent/failed/dropped',
  attempts      INT          NOT NULL DEFAULT 0,
  max_attempts  INT          NOT NULL DEFAULT 5,
  next_retry_at DATETIME(3)  NULL COMMENT '退避后的下次重试时间，扫描用',
  last_error    VARCHAR(512) NOT NULL DEFAULT '',
  payload       JSON         NULL COMMENT '发送体快照，重发时原样重放',
  sent_at       DATETIME(3)  NULL,
  created_at    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_tenant_rule_comment (tenant_id, rule_id, comment_id) COMMENT '同一规则对同一条评论只告警一次',
  KEY idx_tenant_created (tenant_id, created_at),
  KEY idx_tenant_status (tenant_id, status, created_at),
  KEY idx_retry_scan (status, next_retry_at) COMMENT '后台重试扫描器专用'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
```

> **这张表就是 outbox。** 告警不是"发出去了才记一笔"，而是"先落库成 pending，再由 worker 领走发送"。所以进程内队列挂了、进程被 kill 了，重启后一个 `WHERE status='pending' OR (status='failed' AND next_retry_at<=now())` 就能全部补发。这是"敢用内存队列"的底气来源，也是 W8「断网 30 秒恢复后消息不丢」的验收基础。

### 3.6 种子数据（0002_seed.up.sql）

- 1 个平台租户 `code=platform`，1 个超管 `admin/Admin@123`（bcrypt 预生成，写死在 seed 里）
- 3 个业务租户：`proj-alpha` / `proj-beta` / `proj-gamma`，各 1 个 `tenant_admin`
- 每租户 2 条示例规则（禁用状态，W6 再启用）
- 不 seed 任何 comment / alert，数据全由 simulator 产生

---

## 4. 启动顺序与路由分组

### 4.1 启动顺序（`cmd/server/main.go`）

顺序不是随便排的，每一步失败都必须让进程**直接退出**而不是降级启动（除了 LLM 之外没有可降级的依赖）。

```
1. config.Load()            读 env + yaml，校验必填，失败 exit(1)
2. logger.New(cfg)          zap：json 编码、service/env 字段、level 可调
3. mysql.Open()            连接池 + Ping，最多重试 30s（1s 间隔，指数退避）
4. redis.Open()            Ping，同样重试
5. [if AUTO_MIGRATE] migrate.Up()
6. repository.New(db)      纯构造，不查库
7. queue.NewMemory(cfg)    有界 channel，容量取自配置
8. 装配 service 层          rule.Snapshot 预热（把 enabled 规则读进内存）
9. worker.Start()          ⚠️ 关键：消费者必须先于生产者启动
10. http.Server 监听        此时 /health 已可用，/readyz 仍返回 503
11. ready = true           依赖 + worker 全就绪后才放行 /readyz
12. 阻塞等待 SIGINT/SIGTERM
```

第 9 步在第 10 步之前，是因为反过来的话，服务刚起来的那几百毫秒里生产者已经在往队列塞数据而没有任何消费者——队列瞬时打满，第一批数据全被丢弃。这个顺序在面试里是个很好的细节。

**优雅关闭（反序）**：

```
SIGTERM 收到 → ready=false（/readyz 立刻 503，让 LB 摘流量）
  → http.Server.Shutdown(ctx 10s)    停止接新请求，等在途请求
  → ws.Hub.CloseAll()                给所有 WS 连接发 close frame
  → queue.Close()                    拒绝新入队
  → queue.Drain(ctx 30s)             等消费者把缓冲跑完
  → worker.Stop() / 关闭 DB、Redis 连接池
  → logger.Sync() → exit(0)
```

带 `drain 超时`：超时未跑完就打 WARN 日志强制退出。不无限等，否则容器 stop 会变成 SIGKILL（10s 后），日志反而丢。

`main.go` 只做两件事：`bootstrap.Run()` 和打印退出原因。所有装配逻辑在 `bootstrap`，`main` 保持 30 行以内。

### 4.2 路由分组

```
GET  /health                    liveness：进程活着就 200，不查依赖
GET  /readyz                    readiness：DB + Redis + worker 全就绪才 200
GET  /metrics                   （W12 视需要加，W1 留位置）

/api/v1/ingest                  ← 对外接入组
  中间件链：RequestID → Recover → BodyLimit(1MB) → APIKey → RateLimit(IP)
  响应：直接 202 + {"accepted":true,"event_id":"..."}，**不做统一包装**
  POST /events                  单条
  POST /events/batch            批量（≤100 条，超出 413）
  GET  /ws                      WebSocket upgrade

/api/v1/admin                   ← 后台组
  中间件链：RequestID → Recover → AccessLog → JWTAuth → TenantInject → RespWrap
  POST   /auth/login            免 JWT（唯一例外，单独挂）
  POST   /auth/refresh
  GET    /auth/me
  GET    /tenants               仅 super_admin
  GET    /overview/summary      今日采集量、命中数、待处理告警
  GET    /overview/trend        24h 折线（按小时聚合）
  GET    /overview/sentiment    情感分布
  GET    /comments              分页 + 关键词 + 标签 + 情感筛选
  GET    /comments/:id          详情（含 raw_payload）
  GET    /rules                 列表
  POST   /rules                 新建（保存即刷内存快照）
  PUT    /rules/:id             整体替换
  PATCH  /rules/:id/enabled     启停（避免整表提交）
  DELETE /rules/:id             软删
  GET    /alerts                列表（按状态/时间/规则筛）
  POST   /alerts/:id/resend     手工重发（重置 next_retry_at）
  GET    /sources               数据源配置
  PUT    /sources/:id
  GET    /settings/prompt
  PUT    /settings/prompt
  GET    /settings/model
  PUT    /settings/model
```

**为什么 ingest 不套统一响应和 AccessLog**：接入端 QPS 是后台的几十倍，每条都做 JSON 包装 + 结构化日志写盘是纯浪费；而且它对外的契约应该是"尽量简单、尽量快"，越薄越不容易出事。出问题靠 RequestID + 采样日志排查。

**为什么 `RespWrap` 挂在 admin 组而不是全局**：全局包装会让 WebSocket 握手、文件下载、健康检查全部变形，后面每加一个特殊端点就要写一次豁免，豁免名单会失控。分组挂，职责清晰。

### 4.3 鉴权与租户注入规则（容易出错，先定死）

| 场景 | tenant_id 来源 | 规则 |
|---|---|---|
| 普通用户请求 | JWT claim `tid` | **忽略**任何客户端传来的 tenant 参数，传了也不认 |
| `super_admin` 请求 | JWT claim `tid` 或 header `X-Tenant-Id` | header 优先，用于跨租户查看；无 header 则看自己 |
| 接入端 API Key | Key 记录里绑定的 tenant_id | 一个 Key 只属于一个租户，跨租户要申请多个 Key |

`TenantInject` 中间件的产物只有一样东西：`ctx = tenantctx.With(ctx, tenantID)`。**所有 repository 方法的第一个参数都是 ctx**，从 ctx 取租户——不在函数签名里传 tenantID，避免"某处忘了传"。

配套的兜底：写一个 GORM callback，在 `Query/Update/Delete` 前自动追加 `tenant_id = ?`；再写一个单测，遍历 `model` 包所有结构体，断言"有 tenant_id 字段的表都在注入白名单里"。这样即使有人绕过 repo 层直接用 db，也不会串租户。

---

## 5. 取舍（面试要讲的部分）

### 5.1 为什么用进程内队列，不用 Redis Stream

**结论**：W1~W7 用 `chan`（带 buffer）实现的进程内队列，但队列是接口，换成 Redis Stream 只需要新增一个实现文件。

支持这个决定的理由：

1. **量级不到**。目标吞吐 50~500 msg/s，单条处理（含一次 LLM 调用，200ms~2s）的真实瓶颈在 LLM 并发数，不在队列。channel 的百万级/秒吞吐完全不是瓶颈，引入 MQ 解决的是一个不存在的问题。
2. **Stream 的复杂度不在"接上"，在"接对"**。at-least-once 意味着必须处理重复消费 → 消费者要幂等 → 又回到 `dedup_key` 唯一索引；还要处理 pending list 里堆积的僵尸消息、`XAUTOCLAIM` 认领、消费者组扩容时的 rebalance。这些在一个 12 周的个人项目里，投入产出比极低，而且很容易做成"看起来用了 MQ，其实语义全错"，面试官一问就露馅。
3. **进程内队列让"背压"变成可观测的一等公民**。`len(ch)/cap(ch)` 直接就是队列水位，W7 压测时"注入 10 倍流量 → 队列打满 → 丢弃并打日志"这条链路，用内存队列一行代码就能验证；用 Stream 得去 `XLEN`、看 pending、算 lag。
4. **可靠性缺口由 outbox 补上，不是由队列补**。分析链路丢几条内容可以接受（可重放、内容本身是模拟数据）；告警不能丢，而告警已经先落 DB（§3.5），队列丢了重启扫表即可。**所以"进程内队列会丢消息"这个致命缺陷，在这套设计里只影响可丢的部分。**

什么时候必须换（明确写下触发条件，面试时说得出边界）：

- 后端要多实例部署（内存队列无法跨进程分发，会重复消费或负载不均）
- 需要重放历史消息（改完提示词想把 7 天前的内容重新打标）
- 需要跨进程削峰（接入端与分析端拆成两个服务）
- 单实例队列水位长期 > 70%

升级路径：`queue.Queue` 接口不动，实现换成 Redis Stream + 消费者组，`Ack` 语义补充到接口（内存实现里 Ack 是空操作）。改动范围：1 个新文件 + 1 行构造。

### 5.2 为什么按 tenant_id 字段做行级隔离

**结论**：单库单 schema，所有业务表带 `tenant_id`，靠"联合索引以 tenant_id 打头 + 中间件注入 + GORM callback 强制过滤"三重保证。

理由：

1. **租户数是 3~10，不是 3000**。分库分表/独立 schema 的收益是"租户间物理隔离、单租户故障不扩散"，成本是连接池管理、DDL 要在 N 个库跑一遍、跨租户统计要写聚合层。这个项目里租户只是"演示多项目"，物理隔离纯属自我感动。
2. **行级隔离能把"多租户"这条主线讲透，而且讲的是真问题**。多租户系统最经典的事故就是"忘了加 tenant_id 导致越权"，面试官一定问。我的答法是：不靠自觉，靠 `tenantctx` 单一入口 + GORM callback 自动追加条件 + 单测遍历模型断言覆盖。这比"我分了 10 个库"更体现工程判断。
3. **索引天然对齐**。所有查询都是"某租户内按时间/状态筛"，联合索引 `(tenant_id, ...)` 正好是最优前缀，没有额外成本。

代价与缓解：

| 代价 | 缓解 |
|---|---|
| 存在越权风险（漏写条件） | callback 自动注入 + 模型覆盖单测 + repo 层是唯一入口 |
| 大租户会拖慢小租户（共表） | 本项目无真实大租户；真有则按 tenant_id 做 hash 分区（MySQL 8 支持，改 DDL 不改代码） |
| 单租户数据导出/删除麻烦 | 加 `idx_tenant_*` 后按 tenant_id 批量删即可；不追求"一键删库级隔离" |

**明确不做**：租户级资源配额（限速按租户）、租户级独立密钥轮换、跨租户数据聚合报表。这些是 SaaS 化才需要的东西。

### 5.3 其他几个小取舍

| 决策 | 选择 | 备选与理由 |
|---|---|---|
| 表结构管理 | golang-migrate，SQL 文件版本化 | 不用 GORM `AutoMigrate`：它不删列、不回滚、改字段类型时行为不可预期，且无法 review。代价是多一个容器（已用 profile 处理） |
| 物理外键 | 不建 | 分库分表会失效、批量导入变慢、删除顺序要精确。引用完整性靠 service 层 + 唯一索引 |
| 时间处理 | 全链路 UTC（DB 时区 `+00:00`，DSN `loc=UTC`），只在展示层按 `tenants.timezone` 转 | 避免"服务器 Asia/Shanghai、容器 UTC、前端本地时区"三方打架，这是 W3「时区错位脏数据」的前提 |
| 主键 | `BIGINT AUTO_INCREMENT` | 不用 UUID：InnoDB 聚簇索引上 UUID 随机插入导致页分裂，且占空间。对外暴露用独立 `external_id`/雪花 |
| ID 生成 | request_id / event_id 用 ULID | 可排序，日志里能直接按时间排 |
| 依赖注入 | 手写构造函数 | 不用 wire：15 个依赖，生成的代码比手写更难读 |
| 错误处理 | `apperr.Error{Code, Msg, Cause}`，HTTP 层统一映射 | 不用 `pkg/errors` 裸传，否则前端拿不到稳定错误码 |
| Redis 用途 | 仅去重 Set + 缓存 | W1 不往 Redis 放队列（见 5.1）；后期若换 Stream 复用同一实例 |

### 5.4 为什么表名叫 `comments` 而不是 `contents`

改名的理由站得住的是**语义精确**这一条：这张表装的是"一条玩家说法 + 它的分析结果"，一行就是一次发言。`contents` 容易被读成"内容管理系统里的一篇文档"，跟这张表的实际形态（短文本、高频、只增不改）对不上。命名跟领域对齐，读代码的人少一次心智转换。

但要说清三点，否则这个改名会埋雷：

1. **只能叫 `comments`，不能叫 `game_comments` / `player_comments`**。一旦带上业务限定，这套系统就不再是通用平台，也不符合"不出现真实游戏名"的红线。`comments` 是中性词，够用。
2. **字段名跟着改：`content_id` → `comment_id`**。表名改了字段还留 `content_id`，是最典型的"改了一半"，后面每读一次都要在脑子里翻译一次。已同步改 `alerts` 表和唯一索引名。
3. **概念名要一步到底**：JSON 字段里 `field: "content"` 改成 `field: "body"`（贴合真实列名 `body`）；Go 里用 `Comment` / `comment.Service`；API 是 `/api/v1/admin/comments`。

**这个改名的成本当下是最低的**（只有两份文档），收益是往后 11 周都少一次翻译。但要提醒：这是最后一次改命名。表名/字段名每改一次，等于 DDL、model、repo、API、前端、文档六处各改一遍，W3 之后就不要再动了——改名属于低价值劳动，别反复纠结。

### 5.5 为什么 `rules` 表不记录"命中后动作"

结论：**删掉 `actions` 列**，规则表只留三个与"报不报"相关的字段：`conditions`（条件）、`priority`（谁先匹配）、`severity`（多紧急）。

原设计里 `actions` 想装三样东西，逐一看它们该归谁：

| `actions` 里想装的内容 | 正确归属 | 理由 |
|---|---|---|
| `channels: ["feishu","mail"]` | **租户级配置**（`data_source`/通知配置） | 发给谁、发到哪个群，是"这个项目"的组织属性，不是"这条规则"的逻辑属性。20 条规则各写一遍渠道，换个群要改 20 次，这是典型的配置冗余 |
| `template: "..."` 消息模板 | **全局配置**（系统设置页） | 告警长什么样，所有规则应该一致；按规则定制模板是后期需求，不是 W1 该预埋的复杂度 |
| `throttle: "5m"` 节流 | **运行时状态**（Redis 计数），不是规则定义 | 节流是"发得太密了先压一压"的执行策略，属于 dispatch/notify 的职责。写进规则表会让规则变成"带状态的配置"，重启、并发、多实例都会出问题 |
| `severity` | ✅ 留在规则表 | 它影响告警排序、是否走立即通道、看板颜色，是规则的语义属性，必须跟条件一起走 |

再加三条判断理由：

1. **让"规则"这个词回到它该有的范围**。规则 = 一组条件 + 优先级 + 紧急度，就是一个纯函数 `match(comment) -> bool | nil`。纯度越高，W6 的单测越好写，也越好回答"20 条规则覆盖 AND/OR 组合"的验收。一旦规则里带动作，它就不再是纯函数，测试要 mock 通知器。
2. **避免一张表被两拨人改**。运营改条件、运维改渠道，如果都在同一行，谁保存谁覆盖谁——`version` 乐观锁只会让两人互相 409，解决不了冲突本身。
3. **删列的成本现在是最低的**。这条列现在只有一个 JSON 字段，W8 写 notify 的时候才会真正用到。如果到 W8 才发现"渠道应该归租户"，要做的改动是：DDL 加配置表 + 20 条规则数据迁移 + 前端表单改 + 提示词重跑。现在删，是改两行。

**代价与兜底**：将来真出现"VIP 规则单独发到老板群"这类需求，加回来也不难——但那应该加在通知配置里做**按规则覆盖（override）**，而不是把渠道塞进规则定义：

```
租户默认渠道：feishu(运营群)
规则 A 覆盖：  mail(boss@example.com)     ← 例外写在配置层，规则本身不动
```

一句话：**规则回答"要不要报"，渠道回答"报到哪"。两件事分开存，谁都不用为对方改。**

---

## 6. W1 交付物清单与验收

| 交付 | 验收方式 |
|---|---|
| `deploy/docker-compose.yml` | `make up` 后 5 个容器 healthy，`curl localhost/health` 返回 200 |
| `migrations/0001_init.{up,down}.sql` | `make migrate` → `make migrate-down` → `make migrate` 可循环，版本号正确 |
| `cmd/server` 骨架 | 日志按 §4.1 顺序打印，`/readyz` 在依赖未就绪时 503 |
| 路由分组 | `/api/v1/admin/auth/login` 能拿到 token；`/api/v1/ingest/events` 无 Key 返回 401 |
| 优雅关闭 | `docker compose stop backend` 后日志出现 drain 记录，无 SIGKILL |
| `Makefile` | `up / down / logs / migrate / migrate-down / build / test` 全部可用 |

明确不在 W1 做：任何真实的 ingest 逻辑、LLM 调用、规则匹配、前端。W1 的 `/health` 通过了就停手。

---

## 7. 需要你拍板的 4 个点

1. **UUID 风格的对外 ID**：现在设计是内部 `BIGINT` 自增，对外（API 返回给前端/看板）是否也直接暴露自增 ID？我倾向于**直接暴露**（个人项目没必要防遍历攻击），但这属于"以后想改要动所有接口"的决定。
2. **超管跨租户**：`X-Tenant-Id` header 切换的方案是否保留？如果只是为了演示多租户，也可以让超管固定看 `proj-alpha`，前端登录页做租户下拉。我倾向保留 header（成本低，演示时能讲"平台视角"）。
3. **规则条件存 JSON 还是拆表**：我选 JSON（整体读写、规则数在百级）。如果你希望 W6 的规则引擎实现更"像数据库工程"，也可以拆 `rule_conditions` 表，但匹配前仍要把树读回内存，多一层 join 没有收益。
4. **模拟器是否进 compose 默认启动**：我倾向 W2 起把它做成 `profiles: [sim]`，默认不启动，避免 W1 验收时就有数据在跑干扰调试。
