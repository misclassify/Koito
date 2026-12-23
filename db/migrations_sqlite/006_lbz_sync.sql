-- +goose Up
CREATE TABLE IF NOT EXISTS lbz_sync (
    id INTEGER PRIMARY KEY,
    next_run INTEGER NOT NULL,
    newest INTEGER NOT NULL,
    oldest INTEGER NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS lbz_sync;
