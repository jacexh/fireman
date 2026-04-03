-- UP
CREATE TABLE `message` (
  `id`         varchar(36)       NOT NULL              COMMENT 'Primary key, UUIDv7',
  `task_id`    varchar(36)       NOT NULL DEFAULT ''   COMMENT 'Parent task ID',
  `role`       tinyint unsigned  NOT NULL DEFAULT '0'  COMMENT 'Role: 0=user, 1=assistant, 2=system',
  `content`    text              NOT NULL              COMMENT 'Message content',
  `metadata`   text              NOT NULL              COMMENT 'JSON metadata (tool calls, token usage, etc.)',
  `created_at` bigint            NOT NULL DEFAULT '0'  COMMENT 'Creation timestamp (ms)',
  PRIMARY KEY (`id`),
  KEY `idx_task_id` (`task_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Conversation messages per task';

-- DOWN
DROP TABLE IF EXISTS `message`;
