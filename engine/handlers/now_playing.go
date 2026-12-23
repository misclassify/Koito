package handlers

import (
	"net/http"

	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/logger"
	"github.com/gabehf/koito/internal/models"
	"github.com/gabehf/koito/internal/utils"
)

type NowPlayingResponse struct {
	CurrentlyPlaying bool         `json:"currently_playing"`
	StartedAt        int64        `json:"started_at"`
	Track            models.Track `json:"track"`
}

func NowPlayingHandler(store db.TrackStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		l.Debug().Msg("NowPlayingHandler: Got request")

		// Hardcoded user id as 1 until multi-user is supported.
		data, err := store.GetNowPlaying(ctx, 1)
		if err != nil {
			l.Error().Err(err).Msg("NowPlayingHandler: Failed to read now playing")
			utils.WriteError(w, "failed to fetch currently playing track", http.StatusInternalServerError)
			return
		}
		if data == nil {
			utils.WriteJSON(w, http.StatusOK, NowPlayingResponse{CurrentlyPlaying: false})
			return
		}
		track, err := store.GetTrack(ctx, db.GetTrackOpts{ID: data.TrackID})
		if err != nil {
			l.Error().Err(err).Msg("NowPlayingHandler: Failed to get track from database")
			utils.WriteError(w, "failed to fetch currently playing track from database", http.StatusInternalServerError)
			return
		}
		utils.WriteJSON(w, http.StatusOK, NowPlayingResponse{CurrentlyPlaying: true, StartedAt: data.StartTime.Unix(), Track: *track})
	}
}
