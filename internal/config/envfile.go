package config

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// GenerateAuthToken returns a cryptographically random 256-bit hex token.
func GenerateAuthToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate auth token: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// ParseEnvFile reads key=value pairs from a dotenv file.
func ParseEnvFile(path string) (map[string]string, bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return map[string]string{}, false, nil
		}
		return nil, false, err
	}
	out := make(map[string]string)
	for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		idx := strings.IndexByte(trimmed, '=')
		if idx == -1 {
			continue
		}
		k := strings.TrimSpace(trimmed[:idx])
		v := strings.TrimSpace(trimmed[idx+1:])
		if k != "" {
			out[k] = v
		}
	}
	return out, true, nil
}

// PersistEnvUpdates updates keys in envPath while preserving comments and ordering,
// writing atomically with mode 0600.
func PersistEnvUpdates(envPath string, updates map[string]string) error {
	if envPath == "" || len(updates) == 0 {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(envPath), 0o755); err != nil {
		return err
	}

	raw, err := os.ReadFile(envPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	var lines []string
	if len(raw) > 0 {
		lines = strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	}

	remaining := make(map[string]string, len(updates))
	for k, v := range updates {
		remaining[k] = v
	}

	next := make([]string, 0, len(lines)+len(remaining))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			next = append(next, line)
			continue
		}
		idx := strings.IndexByte(trimmed, '=')
		if idx == -1 {
			next = append(next, line)
			continue
		}
		k := strings.TrimSpace(trimmed[:idx])
		if val, ok := remaining[k]; ok {
			next = append(next, k+"="+val)
			delete(remaining, k)
		} else {
			next = append(next, line)
		}
	}
	for k, v := range remaining {
		next = append(next, k+"="+v)
	}
	for len(next) > 0 && next[len(next)-1] == "" {
		next = next[:len(next)-1]
	}

	content := strings.Join(next, "\n") + "\n"
	randBuf := make([]byte, 4)
	_, _ = rand.Read(randBuf)
	tmp := fmt.Sprintf("%s.%d.%s.tmp", envPath, os.Getpid(), hex.EncodeToString(randBuf))
	if err := os.WriteFile(tmp, []byte(content), 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, envPath); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
