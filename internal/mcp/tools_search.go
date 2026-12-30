package mcp

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"bridgemcp/internal/config"
	"bridgemcp/internal/security"
	"bridgemcp/internal/vault"
)

func searchWorkspace(ctx context.Context, safeDir, pattern string, maxMatches int) (string, error) {
	if _, err := exec.LookPath("rg"); err == nil {
		res, runErr := security.SafeRunCommand(ctx, "rg", []string{
			"--line-number",
			"--no-heading",
			"--max-count", fmt.Sprintf("%d", maxMatches),
			"--glob", "!.env",
			"--glob", "!.env.*",
			"--glob", "!*.pem",
			"--glob", "!*.key",
			"--glob", "!*.p12",
			"--glob", "!*.pfx",
			"--glob", "!*.jks",
			"--glob", "!.mcp-oauth/**",
			"--",
			pattern,
			safeDir,
		}, safeDir, 15000)
		if runErr == nil {
			if res.Stdout != "" {
				return res.Stdout, nil
			}
			if res.Stderr != "" {
				return res.Stderr, nil
			}
			return "No matches found.", nil
		}
	}

	rx, err := regexp.Compile("(?i)" + pattern)
	if err != nil {
		return "", err
	}
	matches := make([]string, 0)
	_ = filepath.WalkDir(safeDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || len(matches) >= maxMatches {
			return filepath.SkipAll
		}
		if ctx.Err() != nil {
			return filepath.SkipAll
		}
		if d.IsDir() {
			if vault.IsIgnoredDir(d.Name()) || security.IsDeniedSensitivePath(p) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 || security.IsDeniedSensitivePath(p) {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.Size() > 512*1024 {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(safeDir, p)
		relSlash := filepath.ToSlash(rel)
		for i, line := range strings.Split(string(b), "\n") {
			if rx.MatchString(line) {
				matches = append(matches, fmt.Sprintf("%s:%d:%s", relSlash, i+1, truncateText(line, 200)))
				if len(matches) >= maxMatches {
					break
				}
			}
		}
		return nil
	})
	if len(matches) == 0 {
		return "No matches found.", nil
	}
	return security.RedactSecrets(strings.Join(matches, "\n")), nil
}

// SearchCodeTool runs ripgrep (with Go regex fallback) inside an allowed directory.
type SearchCodeTool struct{}

func (t *SearchCodeTool) Name() string { return "search_code" }
func (t *SearchCodeTool) Definition() map[string]any {
	return map[string]any{
		"name":        t.Name(),
		"description": "Regex/text search inside workspace (uses rg when available, with Go fallback).",
		"inputSchema": map[string]any{
			"type":     "object",
			"required": []string{"pattern"},
			"properties": map[string]any{
				"pattern":     map[string]any{"type": "string"},
				"dir":         map[string]any{"type": "string", "default": "."},
				"max_matches": map[string]any{"type": "integer", "default": 40},
			},
		},
	}
}
func (t *SearchCodeTool) Execute(ctx context.Context, snap config.Snapshot, args map[string]any) (string, bool) {
	pattern := strings.TrimSpace(strArg(args, "pattern", ""))
	if pattern == "" {
		return "pattern must not be empty", true
	}
	safeDir, err := security.ResolveSafePath(strArg(args, "dir", "."), snap.WorkspaceRoots, snap.DefaultRoot)
	if err != nil {
		return err.Error(), true
	}
	maxMatches := intArg(args, "max_matches", 40)
	if maxMatches < 1 || maxMatches > 100 {
		maxMatches = 40
	}
	out, err := searchWorkspace(ctx, safeDir, pattern, maxMatches)
	if err != nil {
		return err.Error(), true
	}
	return out, false
}

// RunPlayground executes read-only dashboard playground actions matching src/mcp.ts.
func RunPlayground(ctx context.Context, snap config.Snapshot, tool, arg string) (string, error) {
	switch tool {
	case "list_files":
		dir := arg
		if dir == "" {
			dir = "."
		}
		safeDir, err := security.ResolveSafePath(dir, snap.WorkspaceRoots, snap.DefaultRoot)
		if err != nil {
			return "", err
		}
		entries := walkFiles(safeDir, 2, 60)
		if len(entries) == 0 {
			return fmt.Sprintf("Directory: %s\n(empty)", safeDir), nil
		}
		return fmt.Sprintf("Directory: %s\nCount: %d\n\n%s", safeDir, len(entries), strings.Join(entries, "\n")), nil

	case "read_file":
		target, err := security.ResolveSafePath(arg, snap.WorkspaceRoots, snap.DefaultRoot)
		if err != nil {
			return "", err
		}
		raw, err := readFileBounded(target, maxReadFileBytes)
		if err != nil {
			return "", err
		}
		lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
		end := 80
		if len(lines) < end {
			end = len(lines)
		}
		slice := make([]string, 0, end)
		for i := 0; i < end; i++ {
			slice = append(slice, fmt.Sprintf("%d: %s", i+1, lines[i]))
		}
		return fmt.Sprintf("File: %s\nLines: 1-%d of %d\n\n%s", target, end, len(lines), security.RedactSecrets(strings.Join(slice, "\n"))), nil

	case "search_code":
		if strings.TrimSpace(arg) == "" {
			return "", fmt.Errorf("search pattern must not be empty")
		}
		safeDir, err := security.ResolveSafePath(".", snap.WorkspaceRoots, snap.DefaultRoot)
		if err != nil {
			return "", err
		}
		return searchWorkspace(ctx, safeDir, arg, 30)

	default:
		return "", fmt.Errorf("unsupported playground tool: %s", tool)
	}
}
