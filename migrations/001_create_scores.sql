-- +goose Up
CREATE TABLE IF NOT EXISTS scores (
    id          INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_name   VARCHAR(20) NOT NULL,
    average     INT NOT NULL,
    best        INT NOT NULL,
    worst       INT NOT NULL,
    mistakes    INT NOT NULL,
    created_at  VARCHAR(20) NOT NULL
);

CREATE INDEX IF NOT EXISTS scores_average_idx ON scores (average);

-- +goose Down
DROP INDEX IF EXISTS scores_average_idx;
DROP TABLE IF EXISTS scores;