-- UP
CREATE TABLE `task` (
  `id`               varchar(36)       NOT NULL                COMMENT 'Primary key, UUIDv7',
  `user_id`          varchar(36)       NOT NULL DEFAULT ''     COMMENT 'Owner user ID',
  `agent_version_id` varchar(36)       NOT NULL DEFAULT ''     COMMENT 'Agent version used for this task',
  `name`             varchar(200)      NOT NULL DEFAULT ''     COMMENT 'Task name',
  `status`           tinyint unsigned  NOT NULL DEFAULT '0'    COMMENT 'Status: 0=pending, 1=running, 2=paused, 3=completed, 4=expired',
  `pod_name`         varchar(255)      NOT NULL DEFAULT ''     COMMENT 'K8s Pod name (empty when no pod)',
  `volume_name`      varchar(255)      NOT NULL DEFAULT ''     COMMENT 'K8s PersistentVolume name',
  `expires_at`       bigint            NOT NULL DEFAULT '0'    COMMENT 'Task expiration timestamp (ms)',
  `version`          int unsigned      NOT NULL DEFAULT '0'    COMMENT 'Optimistic lock version',
  `created_at`       bigint            NOT NULL DEFAULT '0'    COMMENT 'Creation timestamp (ms)',
  `updated_at`       bigint            NOT NULL DEFAULT '0'    COMMENT 'Update timestamp (ms)',
  `deleted_at`       bigint            NOT NULL DEFAULT '0'    COMMENT 'Soft delete timestamp (ms), 0=active',
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_agent_version_id` (`agent_version_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Task instances';

-- DOWN
DROP TABLE IF EXISTS `task`;
