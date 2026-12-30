package dashboard

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

var extraMIME = map[string]string{
	".html":  "text/html; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".mjs":   "text/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".svg":   "image/svg+xml",
	".png":   "image/png",
	".ico":   "image/x-icon",
	".json":  "application/json; charset=utf-8",
	".woff2": "font/woff2",
}

func (h *Handler) handleStatic(w http.ResponseWriter, r *http.Request) {
	snap := h.cfg.Snapshot()
	applyHeaders(w, snap)
	if !h.isLoopback(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{
			"error": "Forbidden: BridgeMCP Console is local loopback only",
		})
		return
	}
	if h.webFS == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "Web UI not built. Run `pnpm build:ui` first.",
		})
		return
	}

	rel := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if rel == "" || rel == "." {
		rel = "index.html"
	}
	if strings.HasPrefix(rel, "..") {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Not Found"})
		return
	}

	data, err := fs.ReadFile(h.webFS, rel)
	if err != nil {
		if rel == "index.html" {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "Web UI not built. Run `pnpm build:ui` first.",
			})
			return
		}
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Not Found"})
		return
	}

	ext := strings.ToLower(path.Ext(rel))
	ct := extraMIME[ext]
	if ct == "" {
		ct = mime.TypeByExtension(ext)
	}
	if ct == "" {
		ct = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Frame-Options", "DENY")
	if rel == "index.html" {
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'")
	} else if strings.HasPrefix(rel, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(data)
	}
}
