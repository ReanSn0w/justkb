-- +goose Up
ALTER TABLE epics ADD COLUMN default_assignee_id TEXT REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE users ADD COLUMN board_filters TEXT NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE users DROP COLUMN board_filters;
ALTER TABLE epics DROP COLUMN default_assignee_id;
