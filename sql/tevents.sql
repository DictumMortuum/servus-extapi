CREATE TABLE IF NOT EXISTS tevents (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  event_type VARCHAR(32) NOT NULL DEFAULT 'other',
  status VARCHAR(32) NOT NULL DEFAULT 'scheduled',
  group_id VARCHAR(64) NULL,
  title VARCHAR(512) NOT NULL,
  description TEXT NULL,
  timezone VARCHAR(64) NOT NULL DEFAULT 'Europe/Athens',
  starts_at DATETIME(3) NOT NULL,
  ends_at DATETIME(3) NULL,
  format VARCHAR(16) NOT NULL DEFAULT 'online',
  location_name VARCHAR(256) NULL,
  location_url VARCHAR(1024) NULL,
  primary_url VARCHAR(1024) NULL,
  bgg_geeklist_id BIGINT NULL,
  bgg_seller_username VARCHAR(128) NULL,
  bgg_meta_thread_id BIGINT NULL,
  metadata JSON NULL,
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  INDEX idx_tevents_window (starts_at, ends_at),
  INDEX idx_tevents_type_status (event_type, status),
  INDEX idx_tevents_group_id (group_id),
  INDEX idx_tevents_upcoming (status, starts_at),
  UNIQUE KEY uk_tevents_bgg_geeklist (bgg_geeklist_id)
);

CREATE TABLE IF NOT EXISTS tevent_sources (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  event_id BIGINT NOT NULL,
  provider VARCHAR(32) NOT NULL,
  external_id VARCHAR(255) NOT NULL,
  payload JSON NULL,
  fetched_at DATETIME(3) NOT NULL,
  UNIQUE KEY uk_tevent_sources (provider, external_id),
  INDEX idx_tevent_sources_event (event_id),
  CONSTRAINT fk_tevent_sources_event
    FOREIGN KEY (event_id) REFERENCES tevents(id) ON DELETE CASCADE
);