package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"bridgemcp/internal/approval"
	"bridgemcp/internal/config"
	"bridgemcp/internal/security"
	"bridgemcp/internal/vault"
)

func walkFiles(dir string, maxDepth, limit int) []string {
	out := make([]string, 0)
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || len(out) >= limit {
			return filepath.SkipAll
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil || rel == "." {
			return nil
		}
		depth := strings.Count(filepath.ToSlash(rel), "/")
		if d.IsDir() {
			if vault.IsIgnoredDir(d.Name()) || depth > maxDepth {
				return filepath.SkipDir
			}
			out = append(out, filepath.ToSlash(rel)+"/")
			return nil
		}
		if depth <= maxDepth {
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(out)
	return out
}

func relLabel(defaultRoot, target string) string {
	if rel, err := filepath.Rel(defaultRoot, target); err == nil && rel != "" {
		return filepath.ToSlash(rel)
	}
	return filepath.Base(target)
}

// ListFilesTool lists files inside allowed workspace roots.
type ListFilesTool struct{}

func (t *ListFilesTool) Name() string { return "list_files" }
func (t *ListFilesTool) Definition() map[string]any {
	return map[string]any{
		"name":        t.Name(),
		"description": "List files and directories inside an allowed workspace root (skips node_modules and .git).",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"dir":       map[string]any{"type": "string", "default": "."},
				"max_depth": map[string]any{"type": "integer", "default": 3},
				"limit":     map[string]any{"type": "integer", "default": 80},
			},
		},
	}
}
func (t *ListFilesTool) Execute(_ context.Context, snap config.Snapshot, args map[string]any) (string, bool) {
	safeDir, err := security.ResolveSafePath(strArg(args, "dir", "."), snap.WorkspaceRoots, snap.DefaultRoot)
	if err != nil {
		return err.Error(), true
	}
	maxDepth := intArg(args, "max_depth", 3)
	if maxDepth < 0 || maxDepth > 8 {
		maxDepth = 3
	}
	limit := intArg(args, "limit", 80)
	if limit < 1 || limit > 200 {
		limit = 80
	}
	entries := walkFiles(safeDir, maxDepth, limit)
	if len(entries) == 0 {
		return fmt.Sprintf("Directory: %s\n(empty)", safeDir), false
	}
	return fmt.Sprintf("Directory: %s\nCount: %d\n\n%s", safeDir, len(entries), strings.Join(entries, "\n")), false
}

// ReadFileTool reads a line-sliced range with SHA-256 hash and secret redaction.
type ReadFileTool struct{}

func (t *ReadFileTool) Name() string { return "read_file" }
func (t *ReadFileTool) Definition() map[string]any {
	return map[string]any{
		"name":        t.Name(),
		"description": "Read a line-sliced range from a file inside the workspace with SHA-256 hash.",
		"inputSchema": map[string]any{
			"type":     "object",
			"required": []string{"path"},
			"properties": map[string]any{
				"path":       map[string]any{"type": "string"},
				"start_line": map[string]any{"type": "integer", "default": 1},
				"max_lines":  map[string]any{"type": "integer", "default": 200},
			},
		},
	}
}
func (t *ReadFileTool) Execute(_ context.Context, snap config.Snapshot, args map[string]any) (string, bool) {
	target, err := security.ResolveSafePath(strArg(args, "path", ""), snap.WorkspaceRoots, snap.DefaultRoot)
	if err != nil {
		return err.Error(), true
	}
	raw, err := os.ReadFile(target)
	if err != nil {
		return err.Error(), true
	}
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	start := intArg(args, "start_line", 1)
	if start < 1 {
		start = 1
	}
	maxLines := intArg(args, "max_lines", 200)
	if maxLines < 1 || maxLines > 500 {
		maxLines = 200
	}
	end := start - 1 + maxLines
	if end > len(lines) {
		end = len(lines)
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "sha256: %s\nlines: %d-%d of %d\n---\n", vault.SHA256Hex(raw), start, end, len(lines))
	for i := start - 1; i < end; i++ {
		fmt.Fprintf(&sb, "%d: %s\n", i+1, lines[i])
	}
	return security.RedactSecrets(sb.String()), false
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
	raw, err := os.ReadFile(target)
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
	if raw, err := os.ReadFile(target); err == nil {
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

func suffixReason(reason string) string {
	if reason == "" {
		return ""
	}
	return ": " + reason
}
