-- Active: 1750347383042@@127.0.0.1@5433@postgres
-- +goose Up
-- +goose StatementBegin
CREATE TABLE tasks (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT DEFAULT '',
    status VARCHAR(255) DEFAULT 'в процессе',
    created_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP 
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE tasks;
-- +goose StatementEnd