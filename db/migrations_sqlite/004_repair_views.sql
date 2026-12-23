-- +goose Up
CREATE VIEW IF NOT EXISTS artists_with_name AS
SELECT a.*, aa.alias AS name
FROM artists a
JOIN artist_aliases aa ON a.id = aa.artist_id
WHERE aa.is_primary = 1;

CREATE VIEW IF NOT EXISTS releases_with_title AS
SELECT r.*, ra.alias AS title
FROM releases r
JOIN release_aliases ra ON r.id = ra.release_id
WHERE ra.is_primary = 1;

CREATE VIEW IF NOT EXISTS tracks_with_title AS
SELECT t.*, ta.alias AS title
FROM tracks t
JOIN track_aliases ta ON t.id = ta.track_id
WHERE ta.is_primary = 1;

-- +goose StatementBegin
CREATE TRIGGER IF NOT EXISTS trg_delete_orphan_releases
AFTER DELETE ON artist_releases
BEGIN
    DELETE FROM releases
    WHERE id = OLD.release_id
      AND NOT EXISTS (
          SELECT 1 FROM artist_releases WHERE release_id = OLD.release_id
      );
END;
-- +goose StatementEnd

CREATE INDEX IF NOT EXISTS idx_listens_listened_at       ON listens(listened_at);
CREATE INDEX IF NOT EXISTS idx_listens_track_id          ON listens(track_id);
CREATE INDEX IF NOT EXISTS idx_listens_track_id_listened_at ON listens(track_id, listened_at);
CREATE INDEX IF NOT EXISTS idx_listens_user_id           ON listens(user_id);
CREATE INDEX IF NOT EXISTS idx_artist_tracks_track_id    ON artist_tracks(track_id);
CREATE INDEX IF NOT EXISTS idx_artist_tracks_artist_id   ON artist_tracks(artist_id);
CREATE INDEX IF NOT EXISTS idx_artist_releases_release_id ON artist_releases(release_id);
CREATE INDEX IF NOT EXISTS idx_tracks_release_id         ON tracks(release_id);
CREATE INDEX IF NOT EXISTS idx_artist_aliases_artist_id  ON artist_aliases(artist_id);
CREATE INDEX IF NOT EXISTS idx_artist_aliases_alias      ON artist_aliases(alias);
CREATE INDEX IF NOT EXISTS idx_release_aliases_alias     ON release_aliases(alias);
CREATE INDEX IF NOT EXISTS idx_track_aliases_alias       ON track_aliases(alias);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at       ON sessions(expires_at);

