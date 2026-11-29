-- 0002_create_orders.up.sql
-- 任务卡（里程碑 A · W2-1）
-- 目标：建立订单表；唯一索引兜底一人一单（ADR-0015）。
-- 约束：
--   * order_no 为对外单号（ULID，26 字符），唯一。
--   * UNIQUE(user_id, activity_id)：同一用户对同一活动只能有一单，取消也不恢复资格。
--   * 不对 activity_id 建外键：避免热路径 INSERT 触发父行共享锁（ADR-0015）。
-- 验收：
--   * make migrate 成功，SHOW CREATE TABLE orders 能看到两个唯一索引。
--   * make migrate-down 后 orders 不存在。

CREATE TABLE orders(
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,

  order_no CHAR(26) NOT NULL COMMENT '对外订单号，ULID，可按时间排序',
  user_id BIGINT UNSIGNED NOT NULL,
  activity_id BIGINT UNSIGNED NOT NULL,
  price INT UNSIGNED NOT NULL COMMENT '成交价快照，单位：分',
  status TINYINT NOT NULL COMMENT '1 待支付 / 2 已支付 / 3 已取消',

  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

  PRIMARY KEY(id),
  UNIQUE KEY uk_orders_order_no (order_no),
  UNIQUE KEY uk_orders_user_activity (user_id, activity_id),
  KEY idx_orders_user_created (user_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
