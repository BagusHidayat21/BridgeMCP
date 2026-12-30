package dashboard

import (
	"fmt"
	"net/http"

	"bridgemcp/internal/audit"
	"bridgemcp/internal/security"
	"bridgemcp/internal/vault"
)

func (h *Handler) handleListTrash(w http.ResponseWriter, _ *http.Request) {
	items, err := vault.ListTrash(h.cfg.Snapshot().DefaultRoot)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "items": items})
}

func (h *Handler) handleVault(w http.ResponseWriter, _ *http.Request) {
	root := h.cfg.Snapshot().DefaultRoot
	backups, err := vault.ListBackups(root)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	trash, err := vault.ListTrash(root)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "backups": backups, "trash": trash})
}

func (h *Handler) handleBackupPreview(w http.ResponseWriter, r *http.Request) {
	snap := h.cfg.Snapshot()
	id := r.URL.Query().Get("id")
	preview, err := vault.PreviewBackup(id, snap.DefaultRoot, func(p string) (string, error) {
		return security.ResolveSafePath(p, snap.WorkspaceRoots, snap.DefaultRoot)
	}, security.RedactSecrets)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"record":         preview.Record,
		"backupContent":  preview.BackupContent,
		"currentContent": preview.CurrentContent,
		"currentExists":  preview.CurrentExists,
		"truncated":      preview.Truncated,
	})
}

func (h *Handler) handleBackupRestore(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	snap := h.cfg.Snapshot()
	id, _ := body["id"].(string)
	res, err := vault.RestoreBackup(id, snap.DefaultRoot, func(p string) (string, error) {
		return security.ResolveSafePath(p, snap.WorkspaceRoots, snap.DefaultRoot)
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.audit.Record("backup_restored", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(res.RestoredPath))
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleBackupDelete(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	id, _ := body["id"].(string)
	if err := vault.DeleteBackup(id, h.cfg.Snapshot().DefaultRoot); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.audit.Record("backup_deleted", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(id))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": id})
}

func (h *Handler) handleTrashRestore(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	snap := h.cfg.Snapshot()
	id, _ := body["id"].(string)
	overwrite, _ := body["overwrite"].(bool)
	restoredPath, err := vault.RestoreFromTrash(id, snap.WorkspaceRoots, snap.DefaultRoot, overwrite, func(p string) (string, error) {
		return security.ResolveSafePath(p, snap.WorkspaceRoots, snap.DefaultRoot)
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.audit.Record("trash_restored", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(restoredPath))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": id, "restoredPath": restoredPath})
}

func (h *Handler) handleTrashEmpty(w http.ResponseWriter, _ *http.Request, _ map[string]any) {
	removed, err := vault.EmptyTrash(h.cfg.Snapshot().DefaultRoot)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.audit.Record("trash_emptied", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(fmt.Sprintf("%d item(s)", removed)))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "removedCount": removed})
}
