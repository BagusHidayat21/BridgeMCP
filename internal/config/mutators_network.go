package config

import (
	"errors"
	"fmt"
	"maps"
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

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	s.mu.RLock()
	if slices.Contains(s.workspaceRoots, real) {
		s.mu.RUnlock()
		return real, nil
	}
	nextRoots := append(slices.Clone(s.workspaceRoots), real)
	envPath := s.envFilePath
	s.mu.RUnlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_WORKSPACE_ROOTS": strings.Join(nextRoots, ",")}); err != nil {
		return "", err
	}

	s.mu.Lock()
	s.workspaceRoots = nextRoots
	s.mu.Unlock()

	s.notify()
	return real, nil
}

// RemoveWorkspaceRoot removes a workspace directory (must keep at least one).
func (s *Store) RemoveWorkspaceRoot(rawDir string) error {
	target := strings.TrimSpace(rawDir)

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	s.mu.RLock()
	if len(s.workspaceRoots) <= 1 {
		s.mu.RUnlock()
		return errors.New("at least one workspace root must remain active")
	}
	idx := slices.Index(s.workspaceRoots, target)
	if idx == -1 && target != "" {
		if abs, err := filepath.Abs(target); err == nil {
			if real, err := filepath.EvalSymlinks(abs); err == nil {
				idx = slices.Index(s.workspaceRoots, real)
			} else {
				idx = slices.Index(s.workspaceRoots, abs)
			}
		}
	}
	if idx == -1 {
		s.mu.RUnlock()
		return errors.New("folder not found in workspace roots")
	}
	nextRoots := slices.Clone(s.workspaceRoots)
	nextRoots = append(nextRoots[:idx], nextRoots[idx+1:]...)
	envPath := s.envFilePath
	s.mu.RUnlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_WORKSPACE_ROOTS": strings.Join(nextRoots, ",")}); err != nil {
		return err
	}

	s.mu.Lock()
	s.workspaceRoots = nextRoots
	s.mu.Unlock()

	s.notify()
	return nil
}

// AddTunnelHost validates and persists a custom tunnel hostname.
func (s *Store) AddTunnelHost(rawHost string) (string, error) {
	host, err := normalizeTunnelHost(rawHost)
	if err != nil {
		return "", err
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	s.mu.RLock()
	if slices.Contains(s.tunnelHosts, host) {
		s.mu.RUnlock()
		return host, nil
	}
	nextHosts := append(slices.Clone(s.tunnelHosts), host)
	envPath := s.envFilePath
	s.mu.RUnlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_TUNNEL_HOSTS": strings.Join(nextHosts, ",")}); err != nil {
		return "", err
	}

	s.mu.Lock()
	s.tunnelHosts = nextHosts
	s.allowedHosts[host] = true
	s.mu.Unlock()

	s.notify()
	return host, nil
}

// RemoveTunnelHost deletes a custom tunnel hostname from the allowlist.
func (s *Store) RemoveTunnelHost(rawHost string) (string, error) {
	target := strings.ToLower(strings.TrimSpace(rawHost))

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	s.mu.RLock()
	idx := slices.Index(s.tunnelHosts, target)
	if idx == -1 {
		s.mu.RUnlock()
		return "", errors.New("tunnel hostname not found in list")
	}
	nextHosts := slices.Clone(s.tunnelHosts)
	nextHosts = append(nextHosts[:idx], nextHosts[idx+1:]...)
	envPath := s.envFilePath
	s.mu.RUnlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_TUNNEL_HOSTS": strings.Join(nextHosts, ",")}); err != nil {
		return "", err
	}

	s.mu.Lock()
	s.tunnelHosts = nextHosts
	delete(s.allowedHosts, target)
	s.mu.Unlock()

	s.notify()
	return target, nil
}

// AddAllowedOrigin validates and persists an allowed CORS origin.
func (s *Store) AddAllowedOrigin(rawOrigin string) (string, error) {
	origin, err := normalizeAllowedOrigin(rawOrigin)
	if err != nil {
		return "", err
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	s.mu.RLock()
	if s.allowedOrigins[origin] {
		s.mu.RUnlock()
		return origin, nil
	}
	nextOrigins := maps.Clone(s.allowedOrigins)
	if nextOrigins == nil {
		nextOrigins = make(map[string]bool)
	}
	nextOrigins[origin] = true
	envPath := s.envFilePath
	s.mu.RUnlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_ALLOWED_ORIGINS": strings.Join(sortedKeys(nextOrigins), ",")}); err != nil {
		return "", err
	}

	s.mu.Lock()
	s.allowedOrigins = nextOrigins
	s.mu.Unlock()

	s.notify()
	return origin, nil
}

// RemoveAllowedOrigin deletes a CORS origin from the allowlist.
func (s *Store) RemoveAllowedOrigin(rawOrigin string) (string, error) {
	target := strings.TrimSpace(rawOrigin)

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	s.mu.RLock()
	if !s.allowedOrigins[target] {
		if norm, err := normalizeAllowedOrigin(target); err == nil && s.allowedOrigins[norm] {
			target = norm
		} else {
			s.mu.RUnlock()
			return "", errors.New("origin not found in list")
		}
	}
	nextOrigins := maps.Clone(s.allowedOrigins)
	delete(nextOrigins, target)
	envPath := s.envFilePath
	s.mu.RUnlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_ALLOWED_ORIGINS": strings.Join(sortedKeys(nextOrigins), ",")}); err != nil {
		return "", err
	}

	s.mu.Lock()
	s.allowedOrigins = nextOrigins
	s.mu.Unlock()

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
