CREATE TABLE IF NOT EXISTS ttierlists (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  user_identifier VARCHAR(255) NOT NULL,
  name VARCHAR(512) NOT NULL DEFAULT '',
  tiers JSON NOT NULL,
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  UNIQUE KEY uk_tierlists_user_identifier (user_identifier)
);