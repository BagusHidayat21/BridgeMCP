package dashboard

import (
	"net/http"
	"time"

	"bridgemcp/internal/audit"
	"bridgemcp/internal/mcp"
)

func (h *Handler) handlePing(w http.ResponseWriter, _ *http.Request, _ map[string]any) {
	started := time.Now()
	snap := h.cfg.Snapshot()
	count := 0
	for _, t := range mcp.RegisteredTools {
		if snap.IsToolEnabled(t.Name) {
			count++
		}
	}
	dur := time.Since(started).Milliseconds()
	h.audit.Record("dashboard_self_test", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDurationMs(dur))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "toolsCount": count, "durationMs": dur})
}

func (h *Handler) handlePlayground(w http.ResponseWriter, r *http.Request, body map[string]any) {
	started := time.Now()
	tool, _ := body["tool"].(string)
	arg, _ := body["arg"].(string)
	output, err := mcp.RunPlayground(r.Context(), h.cfg.Snapshot(), tool, arg)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	dur := time.Since(started).Milliseconds()
	h.audit.Record("playground_run", audit.WithMethod("POST"), audit.WithRPCMethod(tool), audit.WithStatus(200), audit.WithDurationMs(dur))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "output": output, "durationMs": dur})
}

func (h *Handler) handleShutdown(w http.ResponseWriter, _ *http.Request, _ map[string]any) {
	h.audit.Record("server_shutdown_requested", audit.WithMethod("POST"), audit.WithStatus(200))
	h.broker.Broadcast("shutdown", map[string]string{"reason": "user_requested"})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "Shutting down BridgeMCP"})
	if h.onShutdown != nil {
		go func() {
			time.Sleep(120 * time.Millisecond)
			h.onShutdown()
		}()
	}
}
