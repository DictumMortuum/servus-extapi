-- After adding column `year`, nominations per year require UNIQUE(email, category, year).
-- If an older UNIQUE(email, category) (or similar) remains, POST with a new year hits
-- ON DUPLICATE KEY UPDATE on the previous year's row and the API returns 500.
--
-- Inspect indexes:
--   SHOW INDEX FROM teurovisionparticipation;
-- Drop the legacy unique (name varies), e.g.:
--   ALTER TABLE teurovisionparticipation DROP INDEX <legacy_unique_name>;

ALTER TABLE teurovisionparticipation
  ADD UNIQUE KEY uk_eurovision_participation_email_category_year (email, category, year);