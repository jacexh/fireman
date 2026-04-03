CREATE TABLE `agent_version_plugin` (
  `id`                varchar(36) NOT NULL             COMMENT 'Primary key, UUIDv7',
  `agent_version_id`  varchar(36) NOT NULL DEFAULT ''  COMMENT 'FK to agent_version.id',
  `plugin_version_id` varchar(36) NOT NULL DEFAULT ''  COMMENT 'FK to plugin_version.id',
  `created_at`        bigint      NOT NULL DEFAULT '0' COMMENT 'Creation timestamp (ms)',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_agent_plugin` (`agent_version_id`, `plugin_version_id`),
  KEY `idx_agent_version_id` (`agent_version_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Junction: binds AgentVersion to PluginVersions';
