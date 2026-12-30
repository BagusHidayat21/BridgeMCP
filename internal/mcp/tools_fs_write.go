package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"bridgemcp/internal/approval"
	"bridgemcp/internal/config"
	"bridgemcp/internal/security"
	"bridgemcp/internal/vault"
)

func relLabel(defaultRoot, target string) string {
	if rel, err := filepath.Rel(defaultRoot, target); err == nil && rel != "" {
		return filepath.ToSlash(rel)
	}
	return filepath.Base(target)
}

func suffixReason(reason string) string {
	if reason == "" {
		return ""
	}
	return ": " + reason
}

// EditFileTool replaces an exact unique snippet with snapshot backup and HITL approval.
type EditFileTool struct {
	approvals *approval.Manager
}

func (t *EditFileTool) Name() string { return "edit_file" }
func (t *EditFileTool) Definition() map[string]any {
	return map[string]any{
		"name":        t.Name(),
		"description": "Replace an exact unique snippet with backup snapshot and optional SHA-256 lock.",
		"inputSchema": map[string]any{
			"type":     "object",
			"required": []string{"path", "old_text", "new_text"},
			"properties": map[string]any{
				"path":            map[string]any{"type": "string"},
				"old_text":        map[string]any{"type": "string"},
				"new_text":        map[string]any{"type": "string"},
				"expected_sha256": map[string]any{"type": "string"},
			},
		},
	}
}

func (t *EditFileTool) Execute(ctx context.Context, snap config.Snapshot, args map[string]any) (string, bool) {
	target, err := security.ResolveSafePath(strArg(args, "path", ""), snap.WorkspaceRoots, snap.DefaultRoot)
	if err != nil {
		return err.Error(), true
	}
	oldText := strArg(args, "old_text", "")
	newText := strArg(args, "new_text", "")
	expectedSHA := strArg(args, "expected_sha256", "")
	raw, err := readFileBounded(target, maxReadFileBytes)
	if err != nil {
		return err.Error(), true
	}
	if expectedSHA != "" && !strings.EqualFold(expectedSHA, vault.SHA256Hex(raw)) {
		return "SHA-256 mismatch: file changed since last read", true
	}
	if oldText == "" || strings.Count(string(raw), oldText) != 1 {
		return "old_text must match exactly once in file", true
	}
	if snap.Approvals.Enabled && t.approvals != nil {
		out := t.approvals.Request(ctx, approval.RequestInput{
			Tool:      t.Name(),
			Summary:   "Edit " + relLabel(snap.DefaultRoot, target),
			Preview:   approval.Preview{Path: target, OldText: oldText, NewText: newText},
			TimeoutMs: snap.Approvals.TimeoutMs,
		})
		if out.Decision != "approved" {
			return fmt.Sprintf("edit_file %s by BridgeMCP Console%s", out.Decision, suffixReason(out.Reason)), true
		}
	}
	_, backupRel, err := vault.CreateBackupSnapshot(target, raw, snap.DefaultRoot, t.Name())
	if err != nil {
		return err.Error(), true
	}
	updated := []byte(strings.Replace(string(raw), oldText, newText, 1))
	if err := vault.AtomicWrite(target, updated); err != nil {
		return err.Error(), true
	}
	b, _ := json.MarshalIndent(map[string]any{
		"ok":     true,
		"path":   target,
		"sha256": vault.SHA256Hex(updated),
		"backup": backupRel,
	}, "", "  ")
	return string(b), false
}

// WriteFileTool atomically creates or overwrites a file with snapshot backup.
type WriteFileTool struct {
	approvals *approval.Manager
}

func (t *WriteFileTool) Name() string { return "write_file" }
func (t *WriteFileTool) Definition() map[string]any {
	return map[string]any{
		"name":        t.Name(),
		"description": "Create or overwrite a file atomically with backup snapshot.",
		"inputSchema": map[string]any{
			"type":     "object",
			"required": []string{"path", "content"},
			"properties": map[string]any{
				"path":            map[string]any{"type": "string"},
				"content":         map[string]any{"type": "string"},
				"overwrite":       map[string]any{"type": "boolean", "default": false},
				"expected_sha256": map[string]any{"type": "string"},
			},
		},
	}
}

func (t *WriteFileTool) Execute(ctx context.Context, snap config.Snapshot, args map[string]any) (string, bool) {
	target, err := security.ResolveSafePath(strArg(args, "path", ""), snap.WorkspaceRoots, snap.DefaultRoot)
	if err != nil {
		return err.Error(), true
	}
	content := strArg(args, "content", "")
	overwrite := boolArg(args, "overwrite", false)
	expectedSHA := strArg(args, "expected_sha256", "")

	var prevBytes []byte
	existed := false
	if raw, err := readFileBounded(target, maxReadFileBytes); err == nil {
		existed = true
		prevBytes = raw
		if !overwrite {
			return "File already exists (pass overwrite: true)", true
		}
		if expectedSHA != "" && !strings.EqualFold(expectedSHA, vault.SHA256Hex(raw)) {
			return "SHA-256 mismatch: file changed since last read", true
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err.Error(), true
	}

	if snap.Approvals.Enabled && t.approvals != nil {
		ex := existed
		out := t.approvals.Request(ctx, approval.RequestInput{
			Tool:      t.Name(),
			Summary:   "Write " + relLabel(snap.DefaultRoot, target),
			Preview:   approval.Preview{Path: target, NewText: content, Existed: &ex},
			TimeoutMs: snap.Approvals.TimeoutMs,
		})
		if out.Decision != "approved" {
			return fmt.Sprintf("write_file %s by BridgeMCP Console%s", out.Decision, suffixReason(out.Reason)), true
		}
	}

	backupRel := ""
	if existed {
		if _, rel, err := vault.CreateBackupSnapshot(target, prevBytes, snap.DefaultRoot, t.Name()); err == nil {
			backupRel = rel
		} else {
			return err.Error(), true
		}
	}

	updated := []byte(content)
	if err := vault.AtomicWrite(target, updated); err != nil {
		return err.Error(), true
	}
	res := map[string]any{
		"ok":     true,
		"path":   target,
		"sha256": vault.SHA256Hex(updated),
	}
	if backupRel != "" {
		res["backup"] = backupRel
	}
	b, _ := json.MarshalIndent(res, "", "  ")
	return string(b), false
}

// DeleteToTrashTool moves workspace entries into recoverable .mcp-trash/.
type DeleteToTrashTool struct {
	approvals *approval.Manager
}

func (t *DeleteToTrashTool) Name() string { return "delete_to_trash" }
func (t *DeleteToTrashTool) Definition() map[string]any {
	return map[string]any{
		"name":        t.Name(),
		"description": "Move a file or directory to recoverable .mcp-trash/ vault.",
		"inputSchema": map[string]any{
			"type":     "object",
			"required": []string{"path"},
			"properties": map[string]any{
				"path":   map[string]any{"type": "string"},
				"reason": map[string]any{"type": "string"},
			},
		},
	}
}

func (t *DeleteToTrashTool) Execute(ctx context.Context, snap config.Snapshot, args map[string]any) (string, bool) {
	target, err := security.ResolveSafePath(strArg(args, "path", ""), snap.WorkspaceRoots, snap.DefaultRoot)
	if err != nil {
		return err.Error(), true
	}
	info, err := os.Lstat(target)
	if err != nil {
		return err.Error(), true
	}
	entryType := "file"
	if info.IsDir() {
		entryType = "dir"
	}
	reason := strArg(args, "reason", "")

	if snap.Approvals.Enabled && t.approvals != nil {
		out := t.approvals.Request(ctx, approval.RequestInput{
			Tool:      t.Name(),
			Summary:   "Trash " + relLabel(snap.DefaultRoot, target),
			Preview:   approval.Preview{Path: target, EntryType: entryType, Reason: reason},
			TimeoutMs: snap.Approvals.TimeoutMs,
		})
		if out.Decision != "approved" {
			return fmt.Sprintf("delete_to_trash %s by BridgeMCP Console%s", out.Decision, suffixReason(out.Reason)), true
		}
	}

	record, err := vault.MoveToTrash(target, snap.WorkspaceRoots, snap.DefaultRoot, reason)
	if err != nil {
		return err.Error(), true
	}
	b, _ := json.MarshalIndent(map[string]any{
		"ok":            true,
		"trash_id":      record.ID,
		"original_path": record.OriginalPath,
		"entry_type":    record.EntryType,
		"deleted_at":    record.DeletedAt,
		"trash_vault":   ".mcp-trash/" + record.ID,
	}, "", "  ")
	return string(b), false
}
