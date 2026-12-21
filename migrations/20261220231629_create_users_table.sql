-- +goose Up
CREATE TABLE users (
  id SERIAL PRIMARY KEY,
  username VARCHAR NOT NULL UNIQUE,
  fullname VARCHAR,
  password VARCHAR NOT NULL
);

-- +goose Down
DROP TABLE users;
