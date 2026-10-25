CREATE TABLE IF NOT EXISTS ttrades (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  boardgame_id BIGINT NOT NULL,
  name VARCHAR(512) NOT NULL DEFAULT '',
  image VARCHAR(1024) NOT NULL DEFAULT '',
  year BIGINT NULL,
  user_id VARCHAR(255) NOT NULL,
  `condition` VARCHAR(128) NOT NULL DEFAULT '',
  notes TEXT,
  created_at DATETIME(3) NOT NULL,
  INDEX idx_ttrades_user_id (user_id),
  INDEX idx_ttrades_boardgame_id (boardgame_id)
);
