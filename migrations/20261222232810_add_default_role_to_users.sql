-- +goose Up
ALTER TABLE users
ALTER COLUMN role SET DEFAULT 'User';

-- +goose Down
ALTER TABLE users
ALTER COLUMN role DROP DEFAULT;
