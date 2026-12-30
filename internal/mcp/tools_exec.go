package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"bridgemcp/internal/approval"
	"bridgemcp/internal/config"
	"bridgemcp/internal/security"
)

// RunCommandTool executes allowlisted binaries without a shell.
type RunCommandTool struct {
	approvals *approval.Manager
}

func (t *RunCommandTool) Name() string { return "run_command" }
func (t *RunCommandTool) Definition() map[string]any {
	return map[string]any{
		"name":        t.Name(),
		"description": "Execute an allowlisted binary with explicit args (no shell, isolated env, secret redaction).",
		"inputSchema": map[string]any{
			"type":     "object",
			"required": []string{"bin"},
			"properties": map[string]any{
				"bin":        map[string]any{"type": "string", "enum": []string{"git", "rg", "fd", "fdfind", "pnpm", "tsc", "node"}},
				"args":       map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"cwd":        map[string]any{"type": "string", "default": "."},
				"timeout_ms": map[string]any{"type": "integer", "default": 20000},
			},
		},
	}
}
func (t *RunCommandTool) Execute(ctx context.Context, snap config.Snapshot, args map[string]any) (string, bool) {
	bin := strArg(args, "bin", "")
	cmdArgs := sliceStrArg(args, "args")
	safeCwd, err := security.ResolveSafePath(strArg(args, "cwd", "."), snap.WorkspaceRoots, snap.DefaultRoot)
	if err != nil {
		return err.Error(), true
	}
	timeoutMs := intArg(args, "timeout_ms", 20000)
	if timeoutMs < 1000 || timeoutMs > 60000 {
		timeoutMs = 20000
	}

	if snap.Approvals.Enabled && t.approvals != nil {
		cmdLine := strings.TrimSpace(bin + " " + strings.Join(cmdArgs, " "))
		out := t.approvals.Request(ctx, approval.RequestInput{
			Tool:      t.Name(),
			Summary:   cmdLine,
			Preview:   approval.Preview{Bin: bin, Args: cmdArgs, Cwd: safeCwd, TimeoutMs: timeoutMs},
			TimeoutMs: snap.Approvals.TimeoutMs,
		})
		if out.Decision != "approved" {
			return fmt.Sprintf("run_command %s by BridgeMCP Console%s", out.Decision, suffixReason(out.Reason)), true
		}
	}

	res, err := security.SafeRunCommand(ctx, bin, cmdArgs, safeCwd, timeoutMs)
	if err != nil {
		return err.Error(), true
	}
	b, _ := json.MarshalIndent(res, "", "  ")
	return string(b), res.ExitCode != 0
}
