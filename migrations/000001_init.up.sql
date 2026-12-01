CREATE TABLE tenants (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  code       VARCHAR(64)  NOT NULL COMMENT '租户编码，登录时选择',
  name       VARCHAR(128) NOT NULL COMMENT '展示名，模拟的项目/游戏名',
  status     TINYINT      NOT NULL DEFAULT 1 COMMENT '1=启用 0=停用',
  timezone   VARCHAR(64)  NOT NULL DEFAULT 'Asia/Shanghai' COMMENT '仅用于展示层转换',
  created_at DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_code (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='租户';

CREATE TABLE users (
  id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  tenant_id     BIGINT UNSIGNED NOT NULL COMMENT '所属租户；平台超管挂在 code=platform 的租户下',
  username      VARCHAR(64)  NOT NULL,
  password_hash VARCHAR(100) NOT NULL COMMENT 'bcrypt',
  role          VARCHAR(16)  NOT NULL DEFAULT 'member' COMMENT 'super_admin/tenant_admin/member',
  status        TINYINT      NOT NULL DEFAULT 1,
  last_login_at DATETIME(3)  NULL,
  created_at    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_tenant_username (tenant_id, username),
  KEY idx_tenant_status (tenant_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='后台用户';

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
  tags            JSON          NULL COMMENT '["辱骂","外挂","退款"]，模型产出',
  interactions    JSON          NULL COMMENT '{"like_count":12,"reply_count":3}，源端互动数据',
  analyze_status  VARCHAR(16)   NOT NULL DEFAULT 'pending' COMMENT 'pending/done/failed/skipped',
  analyze_error   VARCHAR(512)  NOT NULL DEFAULT '' COMMENT '失败原因，降级留痕',
  analyzed_at     DATETIME(3)   NULL,
  raw_payload     JSON          NULL COMMENT '原始上报，排障用',
  created_at      DATETIME(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at      DATETIME(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_tenant_dedup (tenant_id, dedup_key) COMMENT 'DB 层幂等兜底',
  KEY idx_tenant_ingested (tenant_id, ingested_at),
  KEY idx_tenant_sentiment (tenant_id, sentiment, ingested_at),
  KEY idx_tenant_publish (tenant_id, platform, publish_at),
  KEY idx_tenant_analyze (tenant_id, analyze_status),
  FULLTEXT KEY ft_body (body) WITH PARSER ngram
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='评论/发言';

CREATE TABLE rules (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  tenant_id   BIGINT UNSIGNED NOT NULL,
  name        VARCHAR(128) NOT NULL,
  description VARCHAR(512) NOT NULL DEFAULT '',
  enabled     TINYINT      NOT NULL DEFAULT 1,
  priority    INT          NOT NULL DEFAULT 100 COMMENT '数值小的先匹配，命中即短路',
  match_mode  VARCHAR(8)   NOT NULL DEFAULT 'AND' COMMENT '顶层组合：AND/OR',
  conditions  JSON         NOT NULL COMMENT '条件树',
  severity    VARCHAR(16)  NOT NULL DEFAULT 'warning' COMMENT 'critical/warning/info',
  version     INT          NOT NULL DEFAULT 1 COMMENT '每次保存 +1，供内存快照热更新比对',
  created_at  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at  DATETIME(3)  NULL COMMENT '软删：告警历史还要引用 rule_id',
  PRIMARY KEY (id),
  KEY idx_tenant_enabled (tenant_id, enabled, priority),
  KEY idx_tenant_updated (tenant_id, updated_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='告警规则';

CREATE TABLE alerts (
  id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  tenant_id     BIGINT UNSIGNED NOT NULL,
  rule_id       BIGINT UNSIGNED NOT NULL,
  comment_id    BIGINT UNSIGNED NOT NULL,
  rule_name     VARCHAR(128) NOT NULL DEFAULT '' COMMENT '命中时快照',
  channel       VARCHAR(32)  NOT NULL DEFAULT 'feishu' COMMENT 'feishu/mail/webhook',
  status        VARCHAR(16)  NOT NULL DEFAULT 'pending' COMMENT 'pending/sending/sent/failed/dropped',
  attempts      INT          NOT NULL DEFAULT 0,
  max_attempts  INT          NOT NULL DEFAULT 5,
  next_retry_at DATETIME(3)  NULL COMMENT '退避后的下次重试时间',
  last_error    VARCHAR(512) NOT NULL DEFAULT '',
  payload       JSON         NULL COMMENT '发送体快照，重发时原样重放',
  sent_at       DATETIME(3)  NULL,
  created_at    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_tenant_rule_comment (tenant_id, rule_id, comment_id) COMMENT '同一规则对同一条评论只告警一次',
  KEY idx_tenant_created (tenant_id, created_at),
  KEY idx_tenant_status (tenant_id, status, created_at),
  KEY idx_retry_scan (status, next_retry_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='告警记录（outbox）';
