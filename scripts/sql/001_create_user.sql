-- UP
CREATE TABLE `user` (
  `id` varchar(36) NOT NULL COMMENT 'Primary key ID, UUID format',
  `username` varchar(64) NOT NULL DEFAULT '' COMMENT 'Username',
  `email` varchar(255) NOT NULL DEFAULT '' COMMENT 'Email address',
  `password_hash` varbinary(255) NOT NULL DEFAULT '' COMMENT 'Bcrypt hashed password',
  `version` int unsigned NOT NULL DEFAULT '0' COMMENT 'Optimistic lock version',
  `created_at` bigint NOT NULL DEFAULT '0' COMMENT 'Creation timestamp (milliseconds)',
  `updated_at` bigint NOT NULL DEFAULT '0' COMMENT 'Update timestamp (milliseconds)',
  `deleted_at` bigint NOT NULL DEFAULT '0' COMMENT 'Soft delete timestamp (milliseconds), 0 means not deleted',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_email` (`email`, `deleted_at`),
  UNIQUE KEY `uniq_username` (`username`, `deleted_at`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='User table';

-- DOWN
DROP TABLE IF EXISTS `user`;
