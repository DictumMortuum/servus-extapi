ALTER TABLE tevents
  ADD COLUMN group_id VARCHAR(64) NULL AFTER status,
  ADD INDEX idx_tevents_group_id (group_id);