DELETE FROM rules WHERE tenant_id IN (2,3,4) AND name IN ('负向退款投诉','外挂吐槽高互动');
DELETE FROM users WHERE username IN ('admin','alpha_ops','beta_ops','gamma_ops');
DELETE FROM tenants WHERE code IN ('platform','proj-alpha','proj-beta','proj-gamma');
