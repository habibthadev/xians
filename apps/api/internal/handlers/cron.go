package handlers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"xians/api/internal/services"

	"github.com/rs/zerolog/log"
	"github.com/upstash/qstash-go"
)

// CronHandler runs scheduled work triggered by Upstash QStash messages.
type CronHandler struct {
	cleanupSvc *services.CleanupService
	receiver   *qstash.Receiver
}

// NewCronHandler builds a handler that accepts QStash-signed deliveries.
// With no signing keys configured the endpoint rejects every request.
func NewCronHandler(cleanupSvc *services.CleanupService, currentKey, nextKey string) *CronHandler {
	h := &CronHandler{cleanupSvc: cleanupSvc}
	if currentKey != "" || nextKey != "" {
		h.receiver = qstash.NewReceiver(currentKey, nextKey)
	}
	return h
}

// Cleanup handles GET /api/cron/cleanup: deletes expired galleries' R2
// objects, stale pending batches and rate-limit rows.
func (h *CronHandler) Cleanup(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	if h.receiver == nil || h.receiver.Verify(qstash.VerifyOptions{
		Signature: r.Header.Get("Upstash-Signature"),
		Body:      string(body),
		Tolerance: 5 * time.Minute,
	}) != nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Minute)
	defer cancel()

	if err := h.cleanupSvc.CleanupExpired(ctx); err != nil {
		log.Ctx(ctx).Error().Err(err).Msg("cron cleanup failed")
		writeError(w, http.StatusInternalServerError, "cleanup failed")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
