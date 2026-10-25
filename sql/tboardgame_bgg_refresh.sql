CREATE TABLE IF NOT EXISTS tboardgame_bgg_refresh (
  boardgame_id BIGINT NOT NULL PRIMARY KEY,
  refreshed_at DATETIME(3) NOT NULL,
  ttl_days INT NOT NULL DEFAULT 60,
  INDEX idx_tboardgame_bgg_refresh_refreshed_at (refreshed_at)
);

-- Existing rows with BGG JSON keep their current cache window (no mass re-fetch on deploy).
INSERT IGNORE INTO tboardgame_bgg_refresh (boardgame_id, refreshed_at, ttl_days)
SELECT
  id,
  COALESCE(updated_at, created_at, NOW(3)),
  60
FROM tboardgames
WHERE bgg_data IS NOT NULL
  AND bgg_data != ''
  AND bgg_data != 'null';
