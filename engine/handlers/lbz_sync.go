package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"time"

	"github.com/gabehf/koito/engine/middleware"
	"github.com/gabehf/koito/internal/cfg"
	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/logger"
	"github.com/gabehf/koito/internal/mbz"
	"github.com/gabehf/koito/internal/models"
	"github.com/gabehf/koito/internal/utils"
)

type syncStore interface {
	ClaimSync(ctx context.Context) (newest, oldest int64, ok bool, err error)
	SaveSyncCursors(ctx context.Context, newest, oldest int64) error
}

type lbzListen struct {
	ListenedAt    int64           `json:"listened_at,omitempty"`
	TrackMetadata json.RawMessage `json:"track_metadata"`
}

// LbzSync pulls listens from a ListenBrainz account into Koito.
type LbzSync struct {
	store  db.DB
	submit http.HandlerFunc
}

func NewLbzSync(store db.DB, mbzc mbz.MusicBrainzCaller) *LbzSync {
	return &LbzSync{store: store, submit: LbzSubmitListenHandler(store, mbzc)}
}

func fetchLbz(ctx context.Context, path string) ([]lbzListen, error) {
	u := "https://api.listenbrainz.org/1/user/" + url.PathEscape(os.Getenv("KOITO_LBZ_SYNC_USER")) + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Koito-Vercel/1.0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ListenBrainz returned %s", resp.Status)
	}
	var out struct {
		Payload struct {
			Listens []lbzListen `json:"listens"`
		} `json:"payload"`
	}
	err = json.NewDecoder(resp.Body).Decode(&out)
	return out.Payload.Listens, err
}

// save feeds one listen through the normal scrobble handler.
func (s *LbzSync) save(ctx context.Context, listenType string, listen lbzListen) int {
	body, err := json.Marshal(map[string]any{"listen_type": listenType, "payload": []lbzListen{listen}})
	if err != nil {
		return http.StatusBadRequest
	}
	ctx = context.WithValue(ctx, middleware.UserContextKey, &models.User{ID: 1})
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body)).WithContext(ctx)
	rec := httptest.NewRecorder()
	s.submit(rec, req)
	return rec.Code
}

func (s *LbzSync) run(parent context.Context) (imported int, err error) {
	store, ok := s.store.(syncStore)
	// relaying synced listens would send them straight back to ListenBrainz
	if !ok || os.Getenv("KOITO_LBZ_SYNC_USER") == "" || cfg.LbzRelayEnabled() {
		return 0, nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), 50*time.Second)
	defer cancel()
	newest, oldest, ok, err := store.ClaimSync(ctx)
	if !ok {
		return 0, err
	}
	stop := time.Now().Add(25 * time.Second)

	if now, err := fetchLbz(ctx, "/playing-now"); err == nil {
		if len(now) > 0 {
			s.save(ctx, "playing_now", now[0])
		} else if err := s.store.SaveNowPlaying(ctx, 1, models.NowPlayingData{}, -time.Second); err != nil {
			return 0, err
		}
	}

	// new listens, oldest first
	recent, err := fetchLbz(ctx, fmt.Sprintf("/listens?count=100&min_ts=%d", newest))
	if err != nil {
		return 0, err
	}
	for i := len(recent) - 1; i >= 0 && time.Now().Before(stop); i-- {
		code := s.save(ctx, "single", recent[i])
		if code >= 500 {
			return imported, fmt.Errorf("failed to save listen")
		}
		if code == http.StatusOK {
			imported++
		}
		newest = recent[i].ListenedAt
		if err := store.SaveSyncCursors(ctx, newest, oldest); err != nil {
			return imported, err
		}
	}

	// older history, newest first; oldest = 0 means finished
	if oldest == 0 || !time.Now().Before(stop) {
		return imported, nil
	}
	older, err := fetchLbz(ctx, fmt.Sprintf("/listens?count=100&max_ts=%d", oldest))
	if err != nil {
		return imported, err
	}
	if len(older) == 0 {
		return imported, store.SaveSyncCursors(ctx, newest, 0)
	}
	for _, listen := range older {
		if !time.Now().Before(stop) {
			break
		}
		code := s.save(ctx, "single", listen)
		if code >= 500 {
			return imported, fmt.Errorf("failed to save listen")
		}
		if code == http.StatusOK {
			imported++
		}
		if err := store.SaveSyncCursors(ctx, newest, listen.ListenedAt); err != nil {
			return imported, err
		}
	}
	return imported, nil
}

// Before syncs (at most once a minute) and then runs next.
func (s *LbzSync) Before(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, err := s.run(r.Context()); err != nil {
			logger.FromContext(r.Context()).Err(err).Msg("LbzSync failed")
		}
		next(w, r)
	}
}

func (s *LbzSync) Handler(w http.ResponseWriter, r *http.Request) {
	n, err := s.run(r.Context())
	if err != nil {
		logger.FromContext(r.Context()).Err(err).Msg("LbzSync failed")
		utils.WriteError(w, "sync failed, check the logs", http.StatusBadGateway)
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]int{"imported": n})
}
