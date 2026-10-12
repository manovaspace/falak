-- +goose Up
CREATE TABLE fryto_access_subjects (
  subject_id VARCHAR(128) PRIMARY KEY,
  first_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
INSERT INTO fryto_access_subjects(subject_id,first_seen_at,last_seen_at)
SELECT subject_id,MIN(assigned_at),MAX(assigned_at)
FROM fryto_user_roles
GROUP BY subject_id;

-- +goose Down
DROP TABLE fryto_access_subjects;
