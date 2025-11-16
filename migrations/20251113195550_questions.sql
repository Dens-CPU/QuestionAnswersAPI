-- Active: 1755972684638@@127.0.0.1@5432@QuestionsAnswersAPI@public
-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS questions(
    id SERIAL PRIMARY KEY,
    text TEXT NOT NULL,
    create_at TIMESTAMP NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS questions;
-- +goose StatementEnd
