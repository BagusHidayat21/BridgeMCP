package security

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var deniedPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(^|/)\.env(\.|$)`),
	regexp.MustCompile(`(?i)(^|/)\.ssh(/|$)`),
	regexp.MustCompile(`(?i)(^|/)\.git/config$`),
	regexp.MustCompile(`(?i)(^|/)(id_rsa|id_ed25519|id_ecdsa)(\.pub)?$`),
	regexp.MustCompile(`(?i)(^|/)\.(npmrc|netrc|pypirc|aws/credentials)$`),
	regexp.MustCompile(`(?i)(^|/)\.mcp-oauth(/|$)`),
	regexp.MustCompile(`(?i)\.(pem|key|p12|pfx|jks)$`),
}

func resolveRealOrAncestor(candidate string) (string, error) {
	if real, err := filepath.EvalSymlinks(candidate); err == nil {
		return real, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}

	var trailing []string
	cur := candidate
	for {
		if _, err := os.Lstat(cur); err == nil {
			real, err := filepath.EvalSymlinks(cur)
			if err != nil {
				return "", err
			}
			parts := append([]string{real}, trailing...)
			return filepath.Join(parts...), nil
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", errors.New("path root does not exist")
		}
		trailing = append([]string{filepath.Base(cur)}, trailing...)
		cur = parent
	}
}

// IsDeniedSensitivePath reports whether path matches a blocked sensitive file pattern.
func IsDeniedSensitivePath(path string) bool {
	normalized := filepath.ToSlash(path)
	for _, rx := range deniedPatterns {
		if rx.MatchString(normalized) {
			return true
		}
	}
	return false
}

// ResolveSafePath confines userInput inside allowed workspace roots and blocks sensitive files.
func ResolveSafePath(userInput string, roots []string, defaultRoot string) (string, error) {
	if userInput == "" || strings.ContainsRune(userInput, '\x00') {
		return "", errors.New("invalid path")
	}
	if len(roots) == 0 {
		return "", errors.New("no workspace root configured")
	}
	baseRoot := defaultRoot
	if baseRoot == "" {
		baseRoot = roots[0]
	}

	candidate := userInput
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(baseRoot, candidate)
	}
	candidate = filepath.Clean(candidate)

	realTarget, err := resolveRealOrAncestor(candidate)
	if err != nil {
		return "", err
	}

	inside := false
	for _, root := range roots {
		realRoot := root
		if r, err := filepath.EvalSymlinks(root); err == nil {
			realRoot = r
		}
		rel, err := filepath.Rel(realRoot, realTarget)
		if err != nil {
			continue
		}
		if rel == "." || (!strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel)) {
			inside = true
			break
		}
	}
	if !inside {
		return "", errors.New("access denied: path is outside allowed workspace roots")
	}

	if IsDeniedSensitivePath(realTarget) {
		return "", errors.New("access denied: sensitive file pattern blocked")
	}
	return realTarget, nil
}
