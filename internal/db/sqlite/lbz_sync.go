package sqlite

import (
	"context"
	"time"
)

// ClaimSync returns the cursors if no other instance synced in the last minute.
func (s *Sqlite) ClaimSync(ctx context.Context) (newest, oldest int64, ok bool, err error) {
	now := time.Now().Unix()
	if _, err = s.db.ExecContext(ctx, `INSERT OR IGNORE INTO lbz_sync (id, next_run, newest, oldest) VALUES (1, 0, ?, ?)`, now, now+1); err != nil {
		return
	}
	res, err := s.db.ExecContext(ctx, `UPDATE lbz_sync SET next_run = ? WHERE id = 1 AND next_run <= ?`, now+60, now)
	if err != nil {
		return
	}
	if n, e := res.RowsAffected(); e != nil || n == 0 {
		return 0, 0, false, e
	}
	err = s.db.QueryRowContext(ctx, `SELECT newest, oldest FROM lbz_sync WHERE id = 1`).Scan(&newest, &oldest)
	return newest, oldest, err == nil, err
}

func (s *Sqlite) SaveSyncCursors(ctx context.Context, newest, oldest int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE lbz_sync SET newest = ?, oldest = ? WHERE id = 1`, newest, oldest)
	return err
}
