package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/gabehf/koito/internal/models"
)

func (s *Sqlite) SaveNowPlaying(ctx context.Context, userID int32, d models.NowPlayingData, ttl time.Duration) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT OR REPLACE INTO now_playing (user_id, track_id, started_at, expires_at) VALUES (?, ?, ?, ?)`,
		userID, d.TrackID, d.StartTime.Unix(), time.Now().Add(ttl).Unix())
	return err
}

// GetNowPlaying returns nil when nothing is playing.
func (s *Sqlite) GetNowPlaying(ctx context.Context, userID int32) (*models.NowPlayingData, error) {
	var d models.NowPlayingData
	var started int64
	err := s.db.QueryRowContext(ctx,
		`SELECT track_id, started_at FROM now_playing WHERE user_id = ? AND expires_at > ?`,
		userID, time.Now().Unix()).Scan(&d.TrackID, &started)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d.StartTime = time.Unix(started, 0)
	return &d, nil
}
