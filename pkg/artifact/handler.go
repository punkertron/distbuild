//go:build !solution

package artifact

import (
	"errors"
	"net/http"

	"github.com/punkertron/distbuild/pkg/build"
	"github.com/punkertron/distbuild/pkg/tarstream"
	"go.uber.org/zap"
)

type Handler struct {
	l *zap.Logger
	c *Cache
}

func NewHandler(l *zap.Logger, c *Cache) *Handler {
	return &Handler{
		l: l,
		c: c,
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /artifact", h.handleArtifact)
}

func (h *Handler) handleArtifact(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	if id == "" {
		h.l.Error("missing artifact id")
		http.Error(w, "missing artifact id", http.StatusBadRequest)
		return
	}

	h.l.Debug("received artifact request", zap.String("artifact_id", id))

	var buildID build.ID
	if err := buildID.UnmarshalText([]byte(id)); err != nil {
		h.l.Error("wrong build_id")
		http.Error(w, "wrong build_id", http.StatusBadRequest)
		return
	}

	path, unlock, err := h.c.Get(buildID)
	if err != nil {
		h.l.Error("failed to get artifact", zap.String("artifact_id", id), zap.Error(err))
		switch {
		case errors.Is(err, ErrNotFound):
			http.Error(w, ErrNotFound.Error(), http.StatusNotFound)
		case errors.Is(err, ErrWriteLocked):
			http.Error(w, ErrWriteLocked.Error(), http.StatusConflict)
		default:
			http.Error(w, "failed to get artifact", http.StatusInternalServerError)
		}
		return
	}
	defer unlock()

	w.Header().Set("Content-Type", "application/x-tar")
	err = tarstream.Send(path, w)
	if err != nil {
		h.l.Debug("error in sending tar", zap.Error(err))
		panic(http.ErrAbortHandler)
	}
}
