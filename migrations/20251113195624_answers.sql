-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS answers(
    id SERIAL PRIMARY KEY,
    question_id INT REFERENCES questions(id) NOT NULL,
    user_id INT NOT NULL,
    text TEXT NOT NULL,
    create_time TIMESTAMP NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS answers;
-- +goose StatementEnd
