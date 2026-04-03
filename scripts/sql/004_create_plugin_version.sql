CREATE TABLE `plugin_version` (
  `id`             varchar(36)   NOT NULL               COMMENT 'Primary key, UUIDv7',
  `plugin_id`      varchar(36)   NOT NULL DEFAULT ''    COMMENT 'Parent plugin ID',
  `version_number` int unsigned  NOT NULL DEFAULT '0'   COMMENT 'Sequential version number within this plugin, starts at 1',
  `content`        text          NOT NULL               COMMENT 'Plugin content (Markdown for skill/command/rule, shell for hook)',
  `version`        int unsigned  NOT NULL DEFAULT '0'   COMMENT 'Optimistic lock version',
  `created_at`     bigint        NOT NULL DEFAULT '0'   COMMENT 'Creation timestamp (ms)',
  `updated_at`     bigint        NOT NULL DEFAULT '0'   COMMENT 'Update timestamp (ms)',
  `deleted_at`     bigint        NOT NULL DEFAULT '0'   COMMENT 'Soft delete timestamp (ms), 0=active',
  PRIMARY KEY (`id`),
  KEY `idx_plugin_id` (`plugin_id`),
  UNIQUE KEY `uniq_plugin_version` (`plugin_id`, `version_number`, `deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Plugin version snapshots';
