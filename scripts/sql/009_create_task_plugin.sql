-- UP
CREATE TABLE `task_plugin` (
  `id`                varchar(36)  NOT NULL              COMMENT 'Primary key, UUIDv7',
  `task_id`           varchar(36)  NOT NULL DEFAULT ''   COMMENT 'Task ID',
  `plugin_version_id` varchar(36)  NOT NULL DEFAULT ''   COMMENT 'Plugin version ID',
  `created_at`        bigint       NOT NULL DEFAULT '0'  COMMENT 'Creation timestamp (ms)',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_task_plugin` (`task_id`, `plugin_version_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Extra plugins loaded per task';

-- DOWN
DROP TABLE IF EXISTS `task_plugin`;
