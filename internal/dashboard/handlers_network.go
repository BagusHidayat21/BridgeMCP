package dashboard

import (
	"fmt"
	"net/http"
	"time"

	"bridgemcp/internal/audit"
)

func (h *Handler) handleTunnelStart(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	localURL := fmt.Sprintf("http://127.0.0.1:%d", h.port())
	status, err := h.tunnel.Start(r.Context(), localURL, 25*time.Second)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	detail := ""
	if status.PublicURL != nil {
		detail = *status.PublicURL
	}
	h.audit.Record("tunnel_started", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(detail))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "tunnel": status})
}

func (h *Handler) handleTunnelStop(w http.ResponseWriter, _ *http.Request, _ map[string]any) {
	status := h.tunnel.Stop()
	h.audit.Record("tunnel_stopped", audit.WithMethod("POST"), audit.WithStatus(200))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "tunnel": status})
}

func (h *Handler) handleTunnelHostAdd(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	raw, _ := body["host"].(string)
	added, err := h.cfg.AddTunnelHost(raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.audit.Record("tunnel_host_added", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(added))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "added": added, "tunnelHosts": h.cfg.Snapshot().TunnelHosts})
}

func (h *Handler) handleTunnelHostRemove(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	raw, _ := body["host"].(string)
	removed, err := h.cfg.RemoveTunnelHost(raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.audit.Record("tunnel_host_removed", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(removed))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "removed": removed, "tunnelHosts": h.cfg.Snapshot().TunnelHosts})
}

func (h *Handler) handleOriginAdd(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	raw, _ := body["origin"].(string)
	added, err := h.cfg.AddAllowedOrigin(raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.audit.Record("origin_added", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(added))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "added": added, "allowedOrigins": h.cfg.Snapshot().AllowedOrigins})
}

func (h *Handler) handleOriginRemove(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	raw, _ := body["origin"].(string)
	removed, err := h.cfg.RemoveAllowedOrigin(raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.audit.Record("origin_removed", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(removed))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "removed": removed, "allowedOrigins": h.cfg.Snapshot().AllowedOrigins})
}
