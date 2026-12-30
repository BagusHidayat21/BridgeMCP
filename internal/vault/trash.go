package vault

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const TrashDirName = ".mcp-trash"

var validTrashIDRE = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// TrashRecord mirrors web/src/types.ts TrashRecord.
type TrashRecord struct {
	ID           string `json:"id"`
	OriginalPath string `json:"originalPath"`
	RelPath      string `json:"relPath"`
	ItemName     string `json:"itemName"`
	EntryType    string `json:"entryType"`
	SizeBytes    int64  `json:"sizeBytes"`
	DeletedAt    string `json:"deletedAt"`
	Reason       string `json:"reason,omitempty"`
}

// TrashRoot returns <defaultRoot>/.mcp-trash.
func TrashRoot(defaultRoot string) string {
	return filepath.Join(defaultRoot, TrashDirName)
}

func isWithinDir(target, base string) bool {
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return false
	}
	return rel == "." || (!strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel))
}

func copySymlink(src, dest string) error {
	linkTarget, err := os.Readlink(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	return os.Symlink(linkTarget, dest)
}

func moveEntry(src, dest string) error {
	if err := os.Rename(src, dest); err == nil {
		return nil
	}
	// Cross-device fallback for files, symlinks, and directories.
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		if err := copySymlink(src, dest); err != nil {
			return err
		}
		return os.Remove(src)
	}
	if !info.IsDir() {
		if err := copyFile(src, dest, info.Mode()); err != nil {
			return err
		}
		return os.Remove(src)
	}
	err = filepath.WalkDir(src, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, rel)
		if d.Type()&os.ModeSymlink != 0 {
			return copySymlink(p, target)
		}
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		return copyFile(p, target, fi.Mode())
	})
	if err != nil {
		return err
	}
	return os.RemoveAll(src)
}

func copyFile(src, dest string, mode fs.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode.Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// MoveToTrash moves a workspace file or directory into .mcp-trash/ with metadata.
func MoveToTrash(safePath string, roots []string, defaultRoot, reason string) (TrashRecord, error) {
	if slices.Contains(roots, safePath) {
		return TrashRecord{}, errors.New("access denied: cannot trash a configured workspace root")
	}

	trashRoot := TrashRoot(defaultRoot)
	backupsRoot := BackupsRoot(defaultRoot)
	if isWithinDir(safePath, trashRoot) || isWithinDir(safePath, backupsRoot) {
		return TrashRecord{}, errors.New("access denied: cannot trash internal BridgeMCP vault")
	}

	info, err := os.Lstat(safePath)
	if err != nil {
		return TrashRecord{}, err
	}
	if !info.Mode().IsRegular() && !info.IsDir() {
		return TrashRecord{}, errors.New("unsupported entry type for delete_to_trash")
	}

	id := fmt.Sprintf("tr_%d_%s", time.Now().UnixMilli(), RandomHex(3))
	entryDir := filepath.Join(trashRoot, id)
	itemName := filepath.Base(safePath)
	storedPath := filepath.Join(entryDir, itemName)

	if err := os.MkdirAll(entryDir, 0o700); err != nil {
		return TrashRecord{}, err
	}
	if err := moveEntry(safePath, storedPath); err != nil {
		_ = os.RemoveAll(entryDir)
		return TrashRecord{}, err
	}

	relPath := itemName
	if rel, err := filepath.Rel(defaultRoot, safePath); err == nil {
		relPath = filepath.ToSlash(rel)
	}

	entryType := "file"
	sizeBytes := info.Size()
	if info.IsDir() {
		entryType = "dir"
		sizeBytes = 0
	}

	trimmedReason := strings.TrimSpace(reason)
	if runes := []rune(trimmedReason); len(runes) > 200 {
		trimmedReason = string(runes[:200])
	}

	record := TrashRecord{
		ID:           id,
		OriginalPath: safePath,
		RelPath:      relPath,
		ItemName:     itemName,
		EntryType:    entryType,
		SizeBytes:    sizeBytes,
		DeletedAt:    time.Now().UTC().Format(time.RFC3339Nano),
		Reason:       trimmedReason,
	}

	metaBytes, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		_ = moveEntry(storedPath, safePath)
		_ = os.RemoveAll(entryDir)
		return TrashRecord{}, err
	}
	if err := os.WriteFile(filepath.Join(entryDir, "meta.json"), metaBytes, 0o600); err != nil {
		_ = moveEntry(storedPath, safePath)
		_ = os.RemoveAll(entryDir)
		return TrashRecord{}, err
	}

	return record, nil
}

// ListTrash returns all recoverable trash items sorted newest-first (never nil).
func ListTrash(defaultRoot string) ([]TrashRecord, error) {
	trashRoot := TrashRoot(defaultRoot)
	dirs, err := os.ReadDir(trashRoot)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return make([]TrashRecord, 0), nil
		}
		return nil, err
	}

	records := make([]TrashRecord, 0, len(dirs))
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		metaPath := filepath.Join(trashRoot, d.Name(), "meta.json")
		raw, err := os.ReadFile(metaPath)
		if err != nil {
			continue
		}
		var parsed TrashRecord
		if json.Unmarshal(raw, &parsed) == nil && parsed.ID != "" && parsed.OriginalPath != "" {
			records = append(records, parsed)
		}
	}

	slices.SortFunc(records, func(a, b TrashRecord) int {
		return cmp.Compare(b.DeletedAt, a.DeletedAt)
	})
	return records, nil
}

// RestoreFromTrash restores a trashed item back to its original path.
func RestoreFromTrash(
	trashID string,
	roots []string,
	defaultRoot string,
	overwrite bool,
	resolveSafe func(string) (string, error),
) (string, error) {
	cleanID := strings.TrimSpace(trashID)
	if cleanID == "" || !validTrashIDRE.MatchString(cleanID) {
		return "", errors.New("invalid trash_id")
	}

	entryDir := filepath.Join(TrashRoot(defaultRoot), cleanID)
	rawMeta, err := os.ReadFile(filepath.Join(entryDir, "meta.json"))
	if err != nil {
		return "", fmt.Errorf("trash entry not found: %s", cleanID)
	}
	var record TrashRecord
	if err := json.Unmarshal(rawMeta, &record); err != nil || record.OriginalPath == "" {
		return "", fmt.Errorf("corrupt trash metadata: %s", cleanID)
	}

	safeDest, err := resolveSafe(record.OriginalPath)
	if err != nil {
		return "", err
	}

	if record.ItemName == "" ||
		record.ItemName == "." ||
		record.ItemName == ".." ||
		strings.ContainsAny(record.ItemName, `/\`) ||
		filepath.Base(record.ItemName) != record.ItemName {
		return "", fmt.Errorf("invalid item name in trash metadata: %s", cleanID)
	}
	storedItem := filepath.Join(entryDir, record.ItemName)
	if !isWithinDir(storedItem, entryDir) {
		return "", fmt.Errorf("invalid stored path in trash entry: %s", cleanID)
	}
	if _, err := os.Lstat(storedItem); err != nil {
		return "", fmt.Errorf("stored item missing in trash entry: %s", cleanID)
	}

	if _, err := os.Lstat(safeDest); err == nil {
		if !overwrite {
			return "", fmt.Errorf("destination already exists: %s (pass overwrite=true to replace)", safeDest)
		}
		if _, err := MoveToTrash(safeDest, roots, defaultRoot, "Replaced during restore of "+cleanID); err != nil {
			return "", err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}

	if err := os.MkdirAll(filepath.Dir(safeDest), 0o755); err != nil {
		return "", err
	}
	if err := moveEntry(storedItem, safeDest); err != nil {
		return "", err
	}
	_ = os.RemoveAll(entryDir)
	return safeDest, nil
}

// EmptyTrash permanently deletes all entries inside .mcp-trash/.
func EmptyTrash(defaultRoot string) (int, error) {
	trashRoot := TrashRoot(defaultRoot)
	entries, err := os.ReadDir(trashRoot)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}

	removed := 0
	for _, entry := range entries {
		if err := os.RemoveAll(filepath.Join(trashRoot, entry.Name())); err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}
