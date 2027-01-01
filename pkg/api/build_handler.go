//go:build !solution

package api

import (
	"encoding/json"
	"net/http"

	"github.com/punkertron/distbuild/pkg/build"
	"go.uber.org/zap"
)

type BuildHandler struct {
	l *zap.Logger
	s Service
}

type statusWriter struct {
	isStarted bool
	rc        *http.ResponseController
	encoder   *json.Encoder
}

func (s *statusWriter) writeAndFlush(val any) error {
	if err := s.encoder.Encode(val); err != nil {
		return err
	}

	return s.rc.Flush()
}

func (s *statusWriter) Started(rsp *BuildStarted) error {
	s.isStarted = true
	return s.writeAndFlush(rsp)
}

func (s *statusWriter) Updated(update *StatusUpdate) error {
	return s.writeAndFlush(update)
}

func NewBuildService(l *zap.Logger, s Service) *BuildHandler {
	return &BuildHandler{
		l: l,
		s: s,
	}
}

func (h *BuildHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /build", h.handleBuild)
	mux.HandleFunc("POST /signal", h.handleSignal)
}

func (h *BuildHandler) handleBuild(w http.ResponseWriter, r *http.Request) {
	var req BuildRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.l.Error("failed to decode build request", zap.Error(err))
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	h.l.Debug("received build")

	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Cache-Control", "no-cache")

	rc := http.NewResponseController(w)
	sw := statusWriter{
		rc:      rc,
		encoder: json.NewEncoder(w),
	}
	if err := h.s.StartBuild(r.Context(), &req, &sw); err != nil {
		h.l.Error("build failed", zap.Error(err))

		if !sw.isStarted {
			http.Error(w, "internal error: "+err.Error(), http.StatusInternalServerError)
			return
		}

		bf := BuildFailed{
			Error: err.Error(),
		}
		status := StatusUpdate{
			BuildFailed: &bf,
		}
		if err = sw.Updated(&status); err != nil {
			h.l.Error("build failed: sw.Updated failed:", zap.Error(err))
		}

	}
}

func (h *BuildHandler) handleSignal(w http.ResponseWriter, r *http.Request) {
	buildIDStr := r.URL.Query().Get("build_id")

	if buildIDStr == "" {
		h.l.Error("missing build_id")
		http.Error(w, "missing build_id", http.StatusBadRequest)
		return
	}

	h.l.Debug("received signal", zap.String("build_id", buildIDStr))

	var buildID build.ID
	if err := buildID.UnmarshalText([]byte(buildIDStr)); err != nil {
		h.l.Error("wrong build_id")
		http.Error(w, "wrong build_id", http.StatusBadRequest)
		return
	}

	var req SignalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.l.Error("failed to decode signal request", zap.Error(err))
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	resp, err := h.s.SignalBuild(r.Context(), buildID, &req)
	if err != nil {
		h.l.Error("signal failed", zap.Error(err))
		http.Error(w, "internal error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		h.l.Error("failed to write signal response", zap.Error(err))
	}
}
