package dashboard

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"bridgemcp/internal/config"
	"bridgemcp/internal/security"
)

const maxDashboardBodyBytes = 64 * 1024

func applyHeaders(w http.ResponseWriter, snap config.Snapshot) {
	security.ApplySecurityHeaders(w, "", snap)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func readJSONBody(w http.ResponseWriter, r *http.Request) (map[string]any, int, error) {
	if r.Body == nil {
		return map[string]any{}, http.StatusOK, nil
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxDashboardBodyBytes))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, http.StatusRequestEntityTooLarge, fmt.Errorf("payload too large")
		}
		return nil, http.StatusBadRequest, err
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return map[string]any{}, http.StatusOK, nil
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, http.StatusBadRequest, fmt.Errorf("invalid JSON body")
	}
	if out == nil {
		out = map[string]any{}
	}
	return out, http.StatusOK, nil
}

func (h *Handler) requireLoopback(fn http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		applyHeaders(w, h.cfg.Snapshot())
		if !h.isLoopback(r) {
			writeError(w, http.StatusForbidden, "Forbidden: loopback only")
			return
		}
		fn(w, r)
	}
}

func (h *Handler) requireMutation(fn func(http.ResponseWriter, *http.Request, map[string]any)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		applyHeaders(w, h.cfg.Snapshot())
		if !security.IsValidLocalMutation(r, h.port()) {
			writeError(w, http.StatusForbidden, "Forbidden: loopback console header required")
			return
		}
		body, status, err := readJSONBody(w, r)
		if err != nil {
			writeError(w, status, err.Error())
			return
		}
		fn(w, r, body)
	}
}
