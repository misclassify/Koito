-- +goose Up
-- +goose StatementBegin
CREATE TRIGGER IF NOT EXISTS cascade_artists AFTER DELETE ON artists BEGIN
    DELETE FROM artist_aliases WHERE artist_id = OLD.id;
    DELETE FROM artist_releases WHERE artist_id = OLD.id;
    DELETE FROM artist_tracks WHERE artist_id = OLD.id;
END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER IF NOT EXISTS cascade_releases AFTER DELETE ON releases BEGIN
    DELETE FROM artist_releases WHERE release_id = OLD.id;
    DELETE FROM release_aliases WHERE release_id = OLD.id;
    DELETE FROM tracks WHERE release_id = OLD.id;
END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER IF NOT EXISTS cascade_tracks AFTER DELETE ON tracks BEGIN
    DELETE FROM artist_tracks WHERE track_id = OLD.id;
    DELETE FROM track_aliases WHERE track_id = OLD.id;
    DELETE FROM listens WHERE track_id = OLD.id;
END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER IF NOT EXISTS cascade_users AFTER DELETE ON users BEGIN
    DELETE FROM api_keys WHERE user_id = OLD.id;
    DELETE FROM sessions WHERE user_id = OLD.id;
    DELETE FROM listens WHERE user_id = OLD.id;
END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER IF EXISTS cascade_artists;
DROP TRIGGER IF EXISTS cascade_releases;
DROP TRIGGER IF EXISTS cascade_tracks;
DROP TRIGGER IF EXISTS cascade_users;
