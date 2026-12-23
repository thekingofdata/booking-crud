-- +goose Up
ALTER TABLE users
ADD role VARCHAR;

-- +goose Down
ALTER TABLE users
DROP COLUMN role;
