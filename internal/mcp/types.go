package mcp

import "encoding/json"

// ToolMetadata describes an MCP tool for the dashboard console.
type ToolMetadata struct {
	Name    string `json:"name"`
	Title   string `json:"title"`
	Access  string `json:"access"` // read | write | exec
	Summary string `json:"summary"`
}

// RegisteredTools mirrors src/server.ts REGISTERED_TOOLS.
var RegisteredTools = []ToolMetadata{
	{
		Name:    "list_files",
		Title:   "List Files",
		Access:  "read",
		Summary: "Browse allowed workspace roots (skips node_modules, .git)",
	},
	{
		Name:    "read_file",
		Title:   "Read File",
		Access:  "read",
		Summary: "Line-sliced file read with SHA-256 hash & secret redaction",
	},
	{
		Name:    "edit_file",
		Title:   "Edit File",
		Access:  "write",
		Summary: "Atomic patch with .mcp-backups snapshot & SHA-256 lock",
	},
	{
		Name:    "write_file",
		Title:   "Write File",
		Access:  "write",
		Summary: "Atomic create/overwrite with .mcp-backups snapshot & SHA-256 lock",
	},
	{
		Name:    "delete_to_trash",
		Title:   "Delete to Trash",
		Access:  "write",
		Summary: "Moves files/dirs to recoverable .mcp-trash/ vault (never rm)",
	},
	{
		Name:    "search_code",
		Title:   "Search Code",
		Access:  "read",
		Summary: "Fast ripgrep search with automatic Go fallback",
	},
	{
		Name:    "run_command",
		Title:   "Run Command",
		Access:  "exec",
		Summary: "Allowlisted binary exec (no shell, isolated env, tree-kill)",
	},
}

type RPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type RPCResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id"`
	Result  any       `json:"result,omitempty"`
	Error   *RPCError `json:"error,omitempty"`
}

func strArg(args map[string]any, key, def string) string {
	if v, ok := args[key].(string); ok {
		return v
	}
	return def
}

func intArg(args map[string]any, key string, def int) int {
	if v, ok := args[key].(float64); ok {
		return int(v)
	}
	return def
}

func boolArg(args map[string]any, key string, def bool) bool {
	if v, ok := args[key].(bool); ok {
		return v
	}
	return def
}

func sliceStrArg(args map[string]any, key string) []string {
	raw, ok := args[key].([]any)
	if !ok {
		return make([]string, 0)
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func truncateText(s string, maxChars int) string {
	runes := []rune(s)
	if len(runes) <= maxChars {
		return s
	}
	return string(runes[:maxChars]) + "\n... [truncated]"
}
