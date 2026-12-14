ALTER TABLE teurovisionparticipation
  ADD COLUMN year INT NOT NULL DEFAULT 2026;

-- Drop any legacy UNIQUE on (email, category) first (see teurovision_year_unique_fix.sql).

ALTER TABLE teurovisionparticipation
  ADD UNIQUE KEY uk_eurovision_participation_email_category_year (email, category, year);

ALTER TABLE teurovisionvotes
  ADD COLUMN year INT NOT NULL DEFAULT 2026;

ALTER TABLE teurovisionvotes
  ADD UNIQUE KEY uk_eurovision_vote_email_year (email, year);