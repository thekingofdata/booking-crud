-- +goose Up
CREATE TABLE chairs(
  id SERIAL PRIMARY KEY,
  is_busy BOOLEAN,
  user_id INT
);

-- +goose Down
DROP TABLE chairs;
