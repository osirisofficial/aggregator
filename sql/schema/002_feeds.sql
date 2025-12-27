-- +goose Up
CREATE TABLE feeds(
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    url VARCHAR(100) UNIQUE NOT NULL,
    user_id integer REFERENCES users(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE feeds;