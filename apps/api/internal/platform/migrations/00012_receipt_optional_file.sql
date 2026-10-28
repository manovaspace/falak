-- +goose Up
-- The receipt photo is optional. File fields are either all set (a stored
-- object) or all NULL (recorded without a photo).
ALTER TABLE receipts
  ALTER COLUMN original_filename DROP NOT NULL,
  ALTER COLUMN media_type DROP NOT NULL,
  ALTER COLUMN file_size DROP NOT NULL,
  ALTER COLUMN object_key DROP NOT NULL,
  ADD CONSTRAINT receipts_file_fields_all_or_none CHECK (
    (object_key IS NULL) = (original_filename IS NULL)
    AND (object_key IS NULL) = (media_type IS NULL)
    AND (object_key IS NULL) = (file_size IS NULL)
  );

-- +goose Down
-- Refuses to run while file-less receipts exist, so no receipt is deleted.
-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM receipts WHERE object_key IS NULL) THEN
    RAISE EXCEPTION 'cannot require receipt files: receipts without a file exist';
  END IF;
END
$$;
-- +goose StatementEnd
ALTER TABLE receipts
  DROP CONSTRAINT receipts_file_fields_all_or_none,
  ALTER COLUMN original_filename SET NOT NULL,
  ALTER COLUMN media_type SET NOT NULL,
  ALTER COLUMN file_size SET NOT NULL,
  ALTER COLUMN object_key SET NOT NULL;
