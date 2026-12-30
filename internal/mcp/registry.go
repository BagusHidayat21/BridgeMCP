package mcp

import (
	"context"
	"fmt"

	"bridgemcp/internal/approval"
	"bridgemcp/internal/config"
)

// Tool defines a single MCP tool implementation.
type Tool interface {
	Name() string
	Definition() map[string]any
	Execute(ctx context.Context, snap config.Snapshot, args map[string]any) (text string, isErr bool)
}

// Registry holds all registered MCP tools in deterministic order.
type Registry struct {
	tools map[string]Tool
	order []string
}

func NewRegistry(approvals *approval.Manager) *Registry {
	r := &Registry{
		tools: make(map[string]Tool, len(config.AllToolNames)),
		order: make([]string, 0, len(config.AllToolNames)),
	}
	builtins := []Tool{
		&ListFilesTool{},
		&ReadFileTool{},
		&EditFileTool{approvals: approvals},
		&WriteFileTool{approvals: approvals},
		&DeleteToTrashTool{approvals: approvals},
		&SearchCodeTool{},
		&RunCommandTool{approvals: approvals},
	}
	for _, t := range builtins {
		r.tools[t.Name()] = t
		r.order = append(r.order, t.Name())
	}
	return r
}

// ListEnabled returns MCP tool definitions currently enabled under snap.
func (r *Registry) ListEnabled(snap config.Snapshot) []map[string]any {
	out := make([]map[string]any, 0, len(r.order))
	for _, name := range r.order {
		if snap.IsToolEnabled(name) {
			out = append(out, r.tools[name].Definition())
		}
	}
	return out
}

// Call executes the named tool if registered and enabled under snap.
func (r *Registry) Call(ctx context.Context, snap config.Snapshot, name string, args map[string]any) (string, bool) {
	tool, ok := r.tools[name]
	if !ok {
		return fmt.Sprintf("Unknown tool: %s", name), true
	}
	if !snap.IsToolEnabled(name) {
		return fmt.Sprintf("Tool %q is disabled or blocked by Read-Only mode.", name), true
	}
	if args == nil {
		args = map[string]any{}
	}
	return tool.Execute(ctx, snap, args)
}
