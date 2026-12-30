package dashboard

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"bridgemcp/internal/audit"
)

func (h *Handler) handleApprovalToggle(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	nextEnabled := !h.cfg.Snapshot().Approvals.Enabled
	if v, ok := body["enabled"].(bool); ok {
		nextEnabled = v
	}
	var timeoutPtr *int
	if v, ok := body["timeoutMs"].(float64); ok {
		n := int(v)
		timeoutPtr = &n
	}
	updated, err := h.cfg.UpdateApproval(&nextEnabled, timeoutPtr)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	detail := "disabled"
	if updated.Enabled {
		detail = "enabled"
	}
	h.audit.Record("approval_mode_updated", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(detail))
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true,
		"approvals": ApprovalState{
			Enabled:   updated.Enabled,
			TimeoutMs: updated.TimeoutMs,
			Pending:   nonNilSlice(h.approvals.ListPending()),
		},
	})
}

func (h *Handler) handleApprovalDecide(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	id, _ := body["id"].(string)
	approve, _ := body["approve"].(bool)
	reason, _ := body["reason"].(string)
	found, item, decision := h.approvals.Decide(id, approve, reason)
	if !found {
		writeError(w, http.StatusNotFound, "Approval request not found or already resolved")
		return
	}
	ev := "approval_denied"
	if approve {
		ev = "approval_approved"
	}
	h.audit.Record(ev, audit.WithMethod("POST"), audit.WithRPCMethod(item.Tool), audit.WithStatus(200), audit.WithDetail(item.Summary))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": id, "decision": decision})
}

func (h *Handler) handleToolPolicy(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	var roPtr *bool
	if v, ok := body["readOnly"].(bool); ok {
		roPtr = &v
	}
	tool, _ := body["tool"].(string)
	var enPtr *bool
	if v, ok := body["enabled"].(bool); ok {
		enPtr = &v
	}
	updated, err := h.cfg.UpdateToolPolicy(roPtr, tool, enPtr)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	details := make([]string, 0, 2)
	if roPtr != nil {
		details = append(details, fmt.Sprintf("readOnly=%v", updated.ReadOnly))
	}
	if tool != "" {
		norm := strings.ToLower(strings.TrimSpace(tool))
		status := "on"
		if slices.Contains(updated.DisabledTools, norm) {
			status = "off"
		}
		details = append(details, fmt.Sprintf("%s=%s", norm, status))
	}
	h.audit.Record("tool_policy_updated", audit.WithMethod("POST"), audit.WithRPCMethod(tool), audit.WithStatus(200), audit.WithDetail(strings.Join(details, ", ")))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "toolPolicy": updated})
}
