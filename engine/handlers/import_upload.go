package handlers

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"time"

	"github.com/gabehf/koito/internal/cfg"
	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/importer"
	"github.com/gabehf/koito/internal/logger"
	"github.com/gabehf/koito/internal/mbz"
	"github.com/gabehf/koito/internal/utils"
)

// ImportUploadHandler imports one small batch of an export file sent by the browser.
func ImportUploadHandler(store db.DB, mbzc mbz.MusicBrainzCaller) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logger.FromContext(r.Context())
		// finish the batch even if the browser goes away
		ctx := context.WithoutCancel(r.Context())
		kind := r.URL.Query().Get("kind")
		name := fmt.Sprintf("upload-%d-%s", time.Now().UnixNano(), kind)
		body := http.MaxBytesReader(w, r.Body, 4<<20)

		var err error
		if kind == "listenbrainz" {
			err = importer.ImportListenBrainzFile(ctx, store, mbzc, body, name)
		} else {
			dir := path.Join(cfg.ConfigDir(), "import")
			file := path.Join(dir, name)
			var data []byte
			if data, err = io.ReadAll(body); err == nil {
				err = os.MkdirAll(dir, 0755)
			}
			if err == nil {
				err = os.WriteFile(file, data, 0644)
			}
			if err == nil {
				switch kind {
				case "spotify":
					err = importer.ImportSpotifyFile(ctx, store, mbzc, name)
				case "lastfm":
					err = importer.ImportLastFMFile(ctx, store, mbzc, name)
				case "maloja":
					err = importer.ImportMalojaFile(ctx, store, mbzc, name)
				case "koito":
					err = importer.ImportKoitoFile(ctx, store, name)
				default:
					err = fmt.Errorf("unknown import type")
				}
			}
			os.Remove(file)
			os.Remove(path.Join(cfg.ConfigDir(), "import_complete", name))
		}
		if err != nil {
			l.Err(err).Msg("ImportUploadHandler: import failed")
			utils.WriteError(w, "import failed: "+err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
