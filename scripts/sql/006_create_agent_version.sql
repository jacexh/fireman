CREATE TABLE `agent_version` (
  `id`             varchar(36)   NOT NULL               COMMENT 'Primary key, UUIDv7',
  `agent_id`       varchar(36)   NOT NULL DEFAULT ''    COMMENT 'Parent agent ID',
  `version_number` int unsigned  NOT NULL DEFAULT '0'   COMMENT 'Sequential version number, starts at 1',
  `system_prompt`  text          NOT NULL               COMMENT 'System prompt content for this version',
  `version`        int unsigned  NOT NULL DEFAULT '0'   COMMENT 'Optimistic lock version',
  `created_at`     bigint        NOT NULL DEFAULT '0'   COMMENT 'Creation timestamp (ms)',
  `updated_at`     bigint        NOT NULL DEFAULT '0'   COMMENT 'Update timestamp (ms)',
  `deleted_at`     bigint        NOT NULL DEFAULT '0'   COMMENT 'Soft delete timestamp (ms), 0=active',
  PRIMARY KEY (`id`),
  KEY `idx_agent_id` (`agent_id`),
  UNIQUE KEY `uniq_agent_version` (`agent_id`, `version_number`, `deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Agent version snapshots with system prompt';
