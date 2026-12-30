package config

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// UpdateToolPolicy toggles read-only mode and/or an individual tool.
func (s *Store) UpdateToolPolicy(readOnly *bool, tool string, enabled *bool) (ToolPolicyConfig, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	s.mu.RLock()
	nextRO := s.readOnly
	nextDisabled := maps.Clone(s.disabledTools)
	envPath := s.envFilePath
	s.mu.RUnlock()

	if nextDisabled == nil {
		nextDisabled = make(map[string]bool)
	}
	if readOnly != nil {
		nextRO = *readOnly
	}
	if tool != "" {
		normalized := strings.ToLower(strings.TrimSpace(tool))
		if !slices.Contains(AllToolNames, normalized) {
			return ToolPolicyConfig{}, fmt.Errorf("unknown tool name: %s", tool)
		}
		nextEnabled := nextDisabled[normalized]
		if enabled != nil {
			nextEnabled = *enabled
		}
		if nextEnabled {
			delete(nextDisabled, normalized)
		} else {
			nextDisabled[normalized] = true
		}
	}
	disabled := sortedKeys(nextDisabled)

	if err := PersistEnvUpdates(envPath, map[string]string{
		"MCP_READ_ONLY":      strconv.FormatBool(nextRO),
		"MCP_DISABLED_TOOLS": strings.Join(disabled, ","),
	}); err != nil {
		return ToolPolicyConfig{}, err
	}

	s.mu.Lock()
	s.readOnly = nextRO
	s.disabledTools = nextDisabled
	s.mu.Unlock()

	s.notify()
	return ToolPolicyConfig{ReadOnly: nextRO, DisabledTools: disabled}, nil
}

// UpdateApproval updates HITL approval toggle and timeout.
func (s *Store) UpdateApproval(enabled *bool, timeoutMs *int) (ApprovalConfig, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	s.mu.RLock()
	nextCfg := s.approvals
	envPath := s.envFilePath
	s.mu.RUnlock()

	if enabled != nil {
		nextCfg.Enabled = *enabled
	}
	if timeoutMs != nil {
		nextCfg.TimeoutMs = clampInt(*timeoutMs, 5000, 300000)
	}

	if err := PersistEnvUpdates(envPath, map[string]string{
		"MCP_REQUIRE_APPROVAL":    strconv.FormatBool(nextCfg.Enabled),
		"MCP_APPROVAL_TIMEOUT_MS": strconv.Itoa(nextCfg.TimeoutMs),
	}); err != nil {
		return ApprovalConfig{}, err
	}

	s.mu.Lock()
	s.approvals = nextCfg
	s.mu.Unlock()

	s.notify()
	return nextCfg, nil
}
