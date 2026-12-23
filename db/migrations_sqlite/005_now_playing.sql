-- +goose Up
CREATE TABLE IF NOT EXISTS now_playing (
    user_id INTEGER PRIMARY KEY,
    track_id INTEGER NOT NULL,
    started_at INTEGER NOT NULL,
    expires_at INTEGER NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS now_playing;
