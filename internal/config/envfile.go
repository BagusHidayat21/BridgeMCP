package config

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

var envFileMu sync.Mutex

// GenerateAuthToken returns a cryptographically random 256-bit hex token.
func GenerateAuthToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate auth token: %w", err)
	}
	return hex.EncodeToString(b), nil
}

func unquoteEnvValue(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 2 && ((v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'')) {
		return v[1 : len(v)-1]
	}
	return v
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
		k, v, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		if k != "" {
			out[k] = unquoteEnvValue(v)
		}
	}
	return out, true, nil
}

func sanitizeEnvValue(val string) string {
	return strings.NewReplacer("\r", "", "\n", "", "\x00", "").Replace(val)
}

// PersistEnvUpdates updates keys in envPath while preserving comments and ordering,
// writing atomically with mode 0600 and serializing concurrent disk writes.
func PersistEnvUpdates(envPath string, updates map[string]string) error {
	if envPath == "" || len(updates) == 0 {
		return nil
	}
	envFileMu.Lock()
	defer envFileMu.Unlock()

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
		cleanKey := strings.TrimSpace(sanitizeEnvValue(k))
		if cleanKey == "" || strings.Contains(cleanKey, "=") {
			continue
		}
		remaining[cleanKey] = sanitizeEnvValue(v)
	}
	next := make([]string, 0, len(lines)+len(remaining))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			next = append(next, line)
			continue
		}
		rawKey, _, ok := strings.Cut(trimmed, "=")
		if !ok {
			next = append(next, line)
			continue
		}
		k := strings.TrimSpace(rawKey)
		if val, found := remaining[k]; found {
			next = append(next, k+"="+val)
			delete(remaining, k)
		} else {
			next = append(next, line)
		}
	}
	for _, k := range slices.Sorted(maps.Keys(remaining)) {
		next = append(next, k+"="+remaining[k])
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
	if err := os.Chmod(tmp, 0o600); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, envPath); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
