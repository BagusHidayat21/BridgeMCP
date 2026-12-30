package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// AddWorkspaceRoot resolves and appends a workspace directory.
func (s *Store) AddWorkspaceRoot(rawDir string) (string, error) {
	trimmed := strings.TrimSpace(rawDir)
	if trimmed == "" || strings.ContainsRune(trimmed, '\x00') {
		return "", errors.New("invalid folder path")
	}
	abs, err := filepath.Abs(trimmed)
	if err != nil {
		return "", err
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("folder not found: %s", abs)
	}
	info, err := os.Stat(real)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("path is not a directory: %s", real)
	}

	s.mu.Lock()
	if slices.Contains(s.workspaceRoots, real) {
		s.mu.Unlock()
		return real, nil
	}
	s.workspaceRoots = append(s.workspaceRoots, real)
	joined := strings.Join(s.workspaceRoots, ",")
	envPath := s.envFilePath
	s.mu.Unlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_WORKSPACE_ROOTS": joined}); err != nil {
		return "", err
	}
	s.notify()
	return real, nil
}

// RemoveWorkspaceRoot removes a workspace directory (must keep at least one).
func (s *Store) RemoveWorkspaceRoot(rawDir string) error {
	target := strings.TrimSpace(rawDir)
	s.mu.Lock()
	if len(s.workspaceRoots) <= 1 {
		s.mu.Unlock()
		return errors.New("at least one workspace root must remain active")
	}
	idx := slices.Index(s.workspaceRoots, target)
	if idx == -1 {
		s.mu.Unlock()
		return errors.New("folder not found in workspace roots")
	}
	s.workspaceRoots = append(s.workspaceRoots[:idx], s.workspaceRoots[idx+1:]...)
	joined := strings.Join(s.workspaceRoots, ",")
	envPath := s.envFilePath
	s.mu.Unlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_WORKSPACE_ROOTS": joined}); err != nil {
		return err
	}
	s.notify()
	return nil
}

// AddTunnelHost validates and persists a custom tunnel hostname.
func (s *Store) AddTunnelHost(rawHost string) (string, error) {
	host, err := normalizeTunnelHost(rawHost)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	if slices.Contains(s.tunnelHosts, host) {
		s.mu.Unlock()
		return host, nil
	}
	s.tunnelHosts = append(s.tunnelHosts, host)
	s.allowedHosts[host] = true
	joined := strings.Join(s.tunnelHosts, ",")
	envPath := s.envFilePath
	s.mu.Unlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_TUNNEL_HOSTS": joined}); err != nil {
		return "", err
	}
	s.notify()
	return host, nil
}

// RemoveTunnelHost deletes a custom tunnel hostname from the allowlist.
func (s *Store) RemoveTunnelHost(rawHost string) (string, error) {
	target := strings.ToLower(strings.TrimSpace(rawHost))
	s.mu.Lock()
	idx := slices.Index(s.tunnelHosts, target)
	if idx == -1 {
		s.mu.Unlock()
		return "", errors.New("tunnel hostname not found in list")
	}
	s.tunnelHosts = append(s.tunnelHosts[:idx], s.tunnelHosts[idx+1:]...)
	delete(s.allowedHosts, target)
	joined := strings.Join(s.tunnelHosts, ",")
	envPath := s.envFilePath
	s.mu.Unlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_TUNNEL_HOSTS": joined}); err != nil {
		return "", err
	}
	s.notify()
	return target, nil
}

// AddAllowedOrigin validates and persists an allowed CORS origin.
func (s *Store) AddAllowedOrigin(rawOrigin string) (string, error) {
	origin, err := normalizeAllowedOrigin(rawOrigin)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	if s.allowedOrigins[origin] {
		s.mu.Unlock()
		return origin, nil
	}
	s.allowedOrigins[origin] = true
	joined := strings.Join(sortedKeys(s.allowedOrigins), ",")
	envPath := s.envFilePath
	s.mu.Unlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_ALLOWED_ORIGINS": joined}); err != nil {
		return "", err
	}
	s.notify()
	return origin, nil
}

// RemoveAllowedOrigin deletes a CORS origin from the allowlist.
func (s *Store) RemoveAllowedOrigin(rawOrigin string) (string, error) {
	target := strings.TrimSpace(rawOrigin)
	s.mu.Lock()
	if !s.allowedOrigins[target] {
		s.mu.Unlock()
		return "", errors.New("origin not found in list")
	}
	delete(s.allowedOrigins, target)
	joined := strings.Join(sortedKeys(s.allowedOrigins), ",")
	envPath := s.envFilePath
	s.mu.Unlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_ALLOWED_ORIGINS": joined}); err != nil {
		return "", err
	}
	s.notify()
	return target, nil
}

// SetDynamicTunnelHost updates runtime-only AllowedHosts without persisting to .env.
func (s *Store) SetDynamicTunnelHost(nextHost, prevHost string) {
	s.mu.Lock()
	if prev := strings.ToLower(strings.TrimSpace(prevHost)); prev != "" && !slices.Contains(s.tunnelHosts, prev) {
		delete(s.allowedHosts, prev)
	}
	if next := strings.ToLower(strings.TrimSpace(nextHost)); next != "" {
		s.allowedHosts[next] = true
	}
	s.mu.Unlock()
	s.notify()
}
