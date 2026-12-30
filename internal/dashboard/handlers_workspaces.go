package dashboard

import (
	"net/http"

	"bridgemcp/internal/audit"
	"bridgemcp/internal/platform"
)

func (h *Handler) handleRootPick(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	selected, err := platform.PickFolder(r.Context(), h.cfg.Snapshot().DefaultRoot)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if selected == "" {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "cancelled": true})
		return
	}
	added, err := h.cfg.AddWorkspaceRoot(selected)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.audit.Record("workspace_root_added", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(added))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "cancelled": false, "added": added, "workspaceRoots": h.cfg.Snapshot().WorkspaceRoots})
}

func (h *Handler) handleRootAdd(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	dir, _ := body["path"].(string)
	added, err := h.cfg.AddWorkspaceRoot(dir)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.audit.Record("workspace_root_added", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(added))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "added": added, "workspaceRoots": h.cfg.Snapshot().WorkspaceRoots})
}

func (h *Handler) handleRootRemove(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	dir, _ := body["path"].(string)
	if err := h.cfg.RemoveWorkspaceRoot(dir); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.audit.Record("workspace_root_removed", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(dir))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "workspaceRoots": h.cfg.Snapshot().WorkspaceRoots})
}
