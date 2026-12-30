//go:build !solution

package api

import (
	"encoding/json"
	"net/http"

	"go.uber.org/zap"
)

type HeartbeatHandler struct {
	l *zap.Logger
	s HeartbeatService
}

func NewHeartbeatHandler(l *zap.Logger, s HeartbeatService) *HeartbeatHandler {
	return &HeartbeatHandler{
		l: l,
		s: s,
	}
}

func (h *HeartbeatHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /heartbeat", h.handleHeartbeat)
}

func (h *HeartbeatHandler) handleHeartbeat(w http.ResponseWriter, r *http.Request) {
	var req HeartbeatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.l.Error("failed to decode heartbeat request", zap.Error(err))
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	h.l.Debug("received heartbeat", zap.String("worker_id", req.WorkerID.String()))

	resp, err := h.s.Heartbeat(r.Context(), &req)
	if err != nil {
		h.l.Error("heartbeat failed", zap.Error(err))
		http.Error(w, "internal error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		h.l.Error("failed to write heartbeat response", zap.Error(err))
	}
}
