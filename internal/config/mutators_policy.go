package config

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// UpdateToolPolicy toggles read-only mode and/or an individual tool.
func (s *Store) UpdateToolPolicy(readOnly *bool, tool string, enabled *bool) (ToolPolicyConfig, error) {
	s.mu.Lock()
	if readOnly != nil {
		s.readOnly = *readOnly
	}
	if tool != "" {
		normalized := strings.ToLower(strings.TrimSpace(tool))
		if !slices.Contains(AllToolNames, normalized) {
			s.mu.Unlock()
			return ToolPolicyConfig{}, fmt.Errorf("unknown tool name: %s", tool)
		}
		nextEnabled := s.disabledTools[normalized]
		if enabled != nil {
			nextEnabled = *enabled
		}
		if nextEnabled {
			delete(s.disabledTools, normalized)
		} else {
			s.disabledTools[normalized] = true
		}
	}
	ro := s.readOnly
	disabled := sortedKeys(s.disabledTools)
	envPath := s.envFilePath
	s.mu.Unlock()

	if err := PersistEnvUpdates(envPath, map[string]string{
		"MCP_READ_ONLY":      strconv.FormatBool(ro),
		"MCP_DISABLED_TOOLS": strings.Join(disabled, ","),
	}); err != nil {
		return ToolPolicyConfig{}, err
	}
	s.notify()
	return ToolPolicyConfig{ReadOnly: ro, DisabledTools: disabled}, nil
}

// UpdateApproval updates HITL approval toggle and timeout.
func (s *Store) UpdateApproval(enabled *bool, timeoutMs *int) (ApprovalConfig, error) {
	s.mu.Lock()
	if enabled != nil {
		s.approvals.Enabled = *enabled
	}
	if timeoutMs != nil {
		s.approvals.TimeoutMs = clampInt(*timeoutMs, 5000, 300000)
	}
	cfg := s.approvals
	envPath := s.envFilePath
	s.mu.Unlock()

	if err := PersistEnvUpdates(envPath, map[string]string{
		"MCP_REQUIRE_APPROVAL":    strconv.FormatBool(cfg.Enabled),
		"MCP_APPROVAL_TIMEOUT_MS": strconv.Itoa(cfg.TimeoutMs),
	}); err != nil {
		return ApprovalConfig{}, err
	}
	s.notify()
	return cfg, nil
}
