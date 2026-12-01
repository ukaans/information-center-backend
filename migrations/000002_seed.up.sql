INSERT INTO tenants (id, code, name, status, timezone) VALUES
  (1, 'platform',   '平台',       1, 'Asia/Shanghai'),
  (2, 'proj-alpha', '项目 Alpha', 1, 'Asia/Shanghai'),
  (3, 'proj-beta',  '项目 Beta',  1, 'Asia/Shanghai'),
  (4, 'proj-gamma', '项目 Gamma', 1, 'Asia/Shanghai');

-- 密码（仅演示用，公网仓库不留真实凭据）：
--   admin     / Admin@123
--   alpha_ops / Tenant@123   （proj-alpha）
--   beta_ops  / Tenant@123   （proj-beta）
--   gamma_ops / Tenant@123   （proj-gamma）
INSERT INTO users (tenant_id, username, password_hash, role, status) VALUES
  (1, 'admin',     '$2a$10$o7jkGgvRCHscW8aCE092KuhKKjc5cgrjCGeOUlUoYK6o6wNgFu.aG', 'super_admin',  1),
  (2, 'alpha_ops', '$2a$10$KkTVOCboyj37WfNDF4tKAOS2atcDD2ugR7gq.IiFVCNc5WPg5D8Z.', 'tenant_admin', 1),
  (3, 'beta_ops',  '$2a$10$KkTVOCboyj37WfNDF4tKAOS2atcDD2ugR7gq.IiFVCNc5WPg5D8Z.', 'tenant_admin', 1),
  (4, 'gamma_ops', '$2a$10$KkTVOCboyj37WfNDF4tKAOS2atcDD2ugR7gq.IiFVCNc5WPg5D8Z.', 'tenant_admin', 1);

-- 示例规则：默认禁用，W6 再启用
INSERT INTO rules (tenant_id, name, description, enabled, priority, match_mode, conditions, severity) VALUES
  (2, '负向退款投诉', '情绪负面且提到退款相关词', 0, 10, 'AND',
   JSON_OBJECT('mode','AND','children',
     JSON_ARRAY(
       JSON_OBJECT('field','sentiment','op','in','value',JSON_ARRAY('negative')),
       JSON_OBJECT('field','body','op','contains_any','value',JSON_ARRAY('退款','充错','退钱'))
     )), 'critical'),
  (2, '外挂吐槽高互动', '提到外挂或举报，且互动数超过 100', 0, 20, 'AND',
   JSON_OBJECT('mode','AND','children',
     JSON_ARRAY(
       JSON_OBJECT('field','body','op','contains_any','value',JSON_ARRAY('外挂','举报')),
       JSON_OBJECT('field','interactions.like_count','op','gte','value',100)
     )), 'warning');
