-- Run once on an existing protection table while all writers are stopped.
ALTER TABLE cf_file_protection ADD COLUMN entry_type VARCHAR(4) CHARACTER SET ascii COLLATE ascii_bin NOT NULL DEFAULT 'file' AFTER file_id;
