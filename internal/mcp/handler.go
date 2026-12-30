package mcp

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"bridgemcp/internal/audit"
	"bridgemcp/internal/config"
	"bridgemcp/internal/security"
	"bridgemcp/internal/version"
)

// Handler serves /health, RFC 9728 metadata, and stateless Streamable HTTP /mcp.
type Handler struct {
	cfg       *config.Store
	audit     *audit.Store
	verifier  *security.OAuthVerifier
	registry  *Registry
	boundPort func() int
}

func NewHandler(
	cfg *config.Store,
	auditStore *audit.Store,
	verifier *security.OAuthVerifier,
	registry *Registry,
	boundPort func() int,
) *Handler {
	return &Handler{
		cfg:       cfg,
		audit:     auditStore,
		verifier:  verifier,
		registry:  registry,
		boundPort: boundPort,
	}
}

// Register mounts MCP, health, public brand icons, and OAuth metadata routes on mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/health", h.handleHealth)
	mux.HandleFunc("/.well-known/oauth-protected-resource", h.handleOAuthMetadata)
	mux.HandleFunc("/.well-known/oauth-protected-resource/mcp", h.handleOAuthMetadata)
	mux.HandleFunc("/favicon.svg", h.handleBrandIcon("image/svg+xml; charset=utf-8", func() []byte { return []byte(brandIconSVG) }))
	mux.HandleFunc("/favicon.ico", h.handleBrandIcon("image/x-icon", brandIconICO))
	mux.HandleFunc("/icon.png", h.handleBrandIcon("image/png", brandIconPNG128))
	mux.HandleFunc("/apple-touch-icon.png", h.handleBrandIcon("image/png", brandIconPNG128))
	mux.HandleFunc("/apple-touch-icon-precomposed.png", h.handleBrandIcon("image/png", brandIconPNG128))
	mux.HandleFunc("/mcp", h.handleMCP)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeRPCError(w http.ResponseWriter, status int, id any, code int, msg string) {
	writeJSON(w, status, RPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &RPCError{Code: code, Message: msg},
	})
}

func (h *Handler) port() int {
	if h.boundPort != nil {
		return h.boundPort()
	}
	return h.cfg.Snapshot().Port
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method Not Allowed"})
		return
	}
	snap := h.cfg.Snapshot()
	security.ApplySecurityHeaders(w, r.Header.Get("Origin"), snap)
	if !snap.IsAllowedHost(r.Host, h.port()) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Forbidden: invalid Host header"})
		return
	}
	activeCount := 0
	for _, t := range RegisteredTools {
		if snap.IsToolEnabled(t.Name) {
			activeCount++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":              "ok",
		"brand":               version.Brand,
		"version":             version.Version,
		"transport":           "streamable-http",
		"mode":                "stateless",
		"authMode":            snap.OAuth.Mode,
		"readOnly":            snap.ToolPolicy.ReadOnly,
		"requireApproval":     snap.Approvals.Enabled,
		"activeToolsCount":    activeCount,
		"workspaceRootsCount": len(snap.WorkspaceRoots),
	})
}

func (h *Handler) handleOAuthMetadata(w http.ResponseWriter, r *http.Request) {
	snap := h.cfg.Snapshot()
	security.ApplySecurityHeaders(w, r.Header.Get("Origin"), snap)
	if !snap.IsAllowedHost(r.Host, h.port()) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Forbidden: invalid Host header"})
		return
	}
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET, OPTIONS")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method Not Allowed"})
		return
	}
	if snap.OAuth.Mode == config.AuthBearer {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "OAuth 2.1 metadata is disabled in static bearer mode"})
		return
	}
	writeJSON(w, http.StatusOK, security.BuildProtectedResourceMetadata(snap, r, h.port()))
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func (sr *statusRecorder) Unwrap() http.ResponseWriter {
	return sr.ResponseWriter
}

func (sr *statusRecorder) Status() int {
	if sr.status == 0 {
		return http.StatusOK
	}
	return sr.status
}

func (h *Handler) handleMCP(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	snap := h.cfg.Snapshot()
	boundPort := h.port()
	rec := &statusRecorder{ResponseWriter: w}

	if security.GuardMCPRequest(r.Context(), rec, r, snap, boundPort, h.verifier) {
		h.audit.Record("http_guard_handled",
			audit.WithMethod(r.Method),
			audit.WithStatus(rec.Status()),
			audit.WithDurationMs(time.Since(started).Milliseconds()),
		)
		return
	}

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST, OPTIONS")
		writeRPCError(w, http.StatusMethodNotAllowed, nil, -32000, "Method not allowed in stateless mode.")
		return
	}
	accept := r.Header.Get("Accept")
	if !strings.Contains(accept, "application/json") || !strings.Contains(accept, "text/event-stream") {
		writeRPCError(w, http.StatusNotAcceptable, nil, -32000, "Not Acceptable: Client must accept both application/json and text/event-stream")
		return
	}
	if !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		writeRPCError(w, http.StatusUnsupportedMediaType, nil, -32000, "Unsupported Media Type: Content-Type must be application/json")
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(rec, r.Body, snap.MaxBodyBytes))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeRPCError(rec, http.StatusRequestEntityTooLarge, nil, -32000, "Payload Too Large")
		} else {
			writeRPCError(rec, http.StatusBadRequest, nil, -32700, "Failed to read request body")
		}
		h.audit.Record("mcp_error",
			audit.WithMethod(r.Method),
			audit.WithStatus(rec.Status()),
			audit.WithDurationMs(time.Since(started).Milliseconds()),
			audit.WithDetail(err.Error()),
		)
		return
	}

	var req RPCRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeRPCError(rec, http.StatusBadRequest, nil, -32700, "Parse error: Invalid JSON")
		h.audit.Record("mcp_error",
			audit.WithMethod(r.Method),
			audit.WithStatus(rec.Status()),
			audit.WithDurationMs(time.Since(started).Milliseconds()),
			audit.WithDetail("invalid JSON"),
		)
		return
	}

	auditEvent := "mcp_request"
	auditDetail := ""

	switch req.Method {
	case "initialize":
		origin := security.ResolveRequestOrigin(r, boundPort)
		writeJSON(rec, http.StatusOK, RPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2025-03-26",
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo": map[string]any{
					"name":    "bridgemcp",
					"title":   version.Brand,
					"version": version.Version,
					"icons": []map[string]any{
						{
							"src":      origin + "/favicon.svg",
							"mimeType": "image/svg+xml",
							"sizes":    []string{"any"},
						},
						{
							"src":      origin + "/icon.png",
							"mimeType": "image/png",
							"sizes":    []string{"128x128"},
						},
					},
				},
			},
		})
	case "notifications/initialized":
		rec.WriteHeader(http.StatusAccepted)
	case "ping":
		writeJSON(rec, http.StatusOK, RPCResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}})
	case "tools/list":
		writeJSON(rec, http.StatusOK, RPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": h.registry.ListEnabled(snap)},
		})
	case "tools/call":
		var params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			writeRPCError(rec, http.StatusOK, req.ID, -32602, "Invalid tool call params")
			h.audit.Record("mcp_error",
				audit.WithMethod(r.Method),
				audit.WithRPCMethod(req.Method),
				audit.WithStatus(rec.Status()),
				audit.WithDurationMs(time.Since(started).Milliseconds()),
				audit.WithDetail("invalid tool params"),
			)
			return
		}
		auditDetail = params.Name
		text, isErr := h.registry.Call(r.Context(), snap, params.Name, params.Arguments)
		writeJSON(rec, http.StatusOK, RPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"content": []map[string]any{{"type": "text", "text": text}},
				"isError": isErr,
			},
		})
	default:
		auditEvent = "mcp_error"
		auditDetail = "method not found"
		writeRPCError(rec, http.StatusOK, req.ID, -32601, "Method not found: "+req.Method)
	}

	opts := []audit.Option{
		audit.WithMethod(r.Method),
		audit.WithRPCMethod(req.Method),
		audit.WithStatus(rec.Status()),
		audit.WithDurationMs(time.Since(started).Milliseconds()),
	}
	if auditDetail != "" {
		opts = append(opts, audit.WithDetail(auditDetail))
	}
	h.audit.Record(auditEvent, opts...)
}
