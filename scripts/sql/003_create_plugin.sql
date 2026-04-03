CREATE TABLE `plugin` (
  `id`           varchar(36)       NOT NULL                COMMENT 'Primary key, UUIDv7',
  `user_id`      varchar(36)       NOT NULL DEFAULT ''     COMMENT 'Owner user ID',
  `name`         varchar(100)      NOT NULL DEFAULT ''     COMMENT 'Plugin name',
  `description`  varchar(500)      NOT NULL DEFAULT ''     COMMENT 'Plugin description',
  `type`         tinyint unsigned  NOT NULL DEFAULT '0'    COMMENT 'Type: 0=skill, 1=hook, 2=command, 3=rule',
  `visibility`   tinyint unsigned  NOT NULL DEFAULT '0'    COMMENT 'Visibility: 0=private, 1=public',
  `published_at` bigint            NOT NULL DEFAULT '0'    COMMENT 'First publish timestamp (ms), 0=never published',
  `version`      int unsigned      NOT NULL DEFAULT '0'    COMMENT 'Optimistic lock version',
  `created_at`   bigint            NOT NULL DEFAULT '0'    COMMENT 'Creation timestamp (ms)',
  `updated_at`   bigint            NOT NULL DEFAULT '0'    COMMENT 'Update timestamp (ms)',
  `deleted_at`   bigint            NOT NULL DEFAULT '0'    COMMENT 'Soft delete timestamp (ms), 0=active',
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  UNIQUE KEY `uniq_user_name` (`user_id`, `name`, `deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Plugin definitions';
