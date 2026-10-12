-- +goose Up
CREATE TABLE fryto_user_roles (
  subject_id VARCHAR(128) NOT NULL,
  role VARCHAR(32) NOT NULL CHECK (role IN ('admin','manager','staff')),
  assigned_by VARCHAR(128) NOT NULL,
  assigned_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (subject_id, role)
);
CREATE INDEX fryto_user_roles_role_idx ON fryto_user_roles(role);

-- +goose Down
DROP TABLE fryto_user_roles;
