CREATE TABLE IF NOT EXISTS tentries (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tool VARCHAR(64) NOT NULL,
  user_identifier VARCHAR(128) NULL,
  content TEXT,
  data JSON NOT NULL,
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  INDEX idx_tentries_tool_created (tool, created_at DESC),
  INDEX idx_tentries_user (user_identifier)
);
