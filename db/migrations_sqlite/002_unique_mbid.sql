-- +goose Up
CREATE UNIQUE INDEX IF NOT EXISTS uq_artists_mbid ON artists(musicbrainz_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_releases_mbid ON releases(musicbrainz_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_tracks_mbid ON tracks(musicbrainz_id);
