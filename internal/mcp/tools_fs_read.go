package mcp

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"bridgemcp/internal/config"
	"bridgemcp/internal/security"
	"bridgemcp/internal/vault"
)

const maxReadFileBytes int64 = 10 * 1024 * 1024 // 10 MiB

func readFileBounded(path string, maxBytes int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("path is a directory: %s", path)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("unsupported non-regular file: %s", path)
	}
	if info.Size() > maxBytes {
		return nil, fmt.Errorf("file too large (%d bytes; max %d bytes)", info.Size(), maxBytes)
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > maxBytes {
		return nil, fmt.Errorf("file too large (max %d bytes)", maxBytes)
	}
	return raw, nil
}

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
			if vault.IsIgnoredDir(d.Name()) || security.IsDeniedSensitivePath(p) || depth > maxDepth {
				return filepath.SkipDir
			}
			out = append(out, filepath.ToSlash(rel)+"/")
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 || security.IsDeniedSensitivePath(p) {
			return nil
		}
		if depth <= maxDepth {
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	slices.Sort(out)
	return out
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
	raw, err := readFileBounded(target, maxReadFileBytes)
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
	var sb strings.Builder
	if start > len(lines) {
		fmt.Fprintf(&sb, "sha256: %s\nlines: (past EOF; total %d lines)\n---\n", vault.SHA256Hex(raw), len(lines))
		return security.RedactSecrets(sb.String()), false
	}
	end := min(start-1+maxLines, len(lines))
	fmt.Fprintf(&sb, "sha256: %s\nlines: %d-%d of %d\n---\n", vault.SHA256Hex(raw), start, end, len(lines))
	for i := start - 1; i < end; i++ {
		fmt.Fprintf(&sb, "%d: %s\n", i+1, lines[i])
	}
	return security.RedactSecrets(sb.String()), false
}
