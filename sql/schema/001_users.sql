-- +goose Up
    CREATE TABLE users(
        id SERIAL PRIMARY KEY ,
        created_at TIMESTAMP NOT NULL ,
        updated_at TIMESTAMP NOT NULL ,
        name VARCHAR(100) UNIQUE
    );

-- +goose Down
DROP TABLE users;