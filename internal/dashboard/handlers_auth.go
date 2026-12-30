package dashboard

import (
	"net/http"

	"bridgemcp/internal/audit"
	"bridgemcp/internal/security"
)

func (h *Handler) handleTokenReveal(w http.ResponseWriter, _ *http.Request, _ map[string]any) {
	h.audit.Record("token_revealed", audit.WithMethod("POST"), audit.WithStatus(200))
	writeJSON(w, http.StatusOK, map[string]string{"token": h.cfg.Snapshot().AuthToken})
}

func (h *Handler) handleTokenRotate(w http.ResponseWriter, _ *http.Request, _ map[string]any) {
	next, err := h.cfg.RotateToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.audit.Record("token_rotated", audit.WithMethod("POST"), audit.WithStatus(200))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "token": next, "maskedToken": security.MaskToken(next)})
}
