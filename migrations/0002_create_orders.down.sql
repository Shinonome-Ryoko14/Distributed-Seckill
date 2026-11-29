-- 0002_create_orders.down.sql
-- 目标：回滚 0002_create_orders.up.sql。
-- 验收：make migrate-down 后 orders 表不存在，其余三张表不受影响。

DROP TABLE IF EXISTS orders;
