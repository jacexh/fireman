-- UP
CREATE TABLE `env_variable` (
  `id` varchar(36) NOT NULL COMMENT 'Primary key ID, UUID format',
  `user_id` varchar(36) NOT NULL DEFAULT '' COMMENT 'Owner user ID',
  `key_name` varchar(128) NOT NULL DEFAULT '' COMMENT 'Variable key name',
  `encrypted_value` varchar(2048) NOT NULL DEFAULT '' COMMENT 'AES-GCM encrypted variable value',
  `scope` tinyint unsigned NOT NULL DEFAULT '0' COMMENT 'Scope: 0-global, 1-per-task',
  `version` int unsigned NOT NULL DEFAULT '0' COMMENT 'Optimistic lock version',
  `created_at` bigint NOT NULL DEFAULT '0' COMMENT 'Creation timestamp (milliseconds)',
  `updated_at` bigint NOT NULL DEFAULT '0' COMMENT 'Update timestamp (milliseconds)',
  `deleted_at` bigint NOT NULL DEFAULT '0' COMMENT 'Soft delete timestamp (milliseconds), 0 means not deleted',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_user_id_key_name` (`user_id`, `key_name`, `deleted_at`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Environment variable table';

-- DOWN
DROP TABLE IF EXISTS `env_variable`;
