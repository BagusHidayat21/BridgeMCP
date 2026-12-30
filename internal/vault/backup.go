package vault

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	BackupsDirName            = ".mcp-backups"
	maxPreviewChars           = 16000
	maxBackupPreviewReadBytes = 10 * 1024 * 1024 // 10 MiB
)

var legacyPrefixRE = regexp.MustCompile(`^\d+_(?:[a-f0-9]{6}_)?`)

// BackupRecord mirrors web/src/types.ts BackupRecord.
type BackupRecord struct {
	ID             string `json:"id"`
	OriginalPath   string `json:"originalPath"`
	RelPath        string `json:"relPath"`
	FileName       string `json:"fileName"`
	Tool           string `json:"tool"`
	PreviousSHA256 string `json:"previousSha256"`
	SizeBytes      int64  `json:"sizeBytes"`
	CreatedAt      string `json:"createdAt"`
	CanRestore     bool   `json:"canRestore"`
}

// MarshalJSON ensures empty OriginalPath marshals as null for frontend parity.
func (r BackupRecord) MarshalJSON() ([]byte, error) {
	type wire struct {
		ID             string  `json:"id"`
		OriginalPath   *string `json:"originalPath"`
		RelPath        string  `json:"relPath"`
		FileName       string  `json:"fileName"`
		Tool           string  `json:"tool"`
		PreviousSHA256 string  `json:"previousSha256"`
		SizeBytes      int64   `json:"sizeBytes"`
		CreatedAt      string  `json:"createdAt"`
		CanRestore     bool    `json:"canRestore"`
	}
	var orig *string
	if r.OriginalPath != "" {
		v := r.OriginalPath
		orig = &v
	}
	return json.Marshal(wire{
		ID:             r.ID,
		OriginalPath:   orig,
		RelPath:        r.RelPath,
		FileName:       r.FileName,
		Tool:           r.Tool,
		PreviousSHA256: r.PreviousSHA256,
		SizeBytes:      r.SizeBytes,
		CreatedAt:      r.CreatedAt,
		CanRestore:     r.CanRestore,
	})
}

// BackupPreview mirrors web/src/types.ts BackupPreviewData.
type BackupPreview struct {
	Record         BackupRecord `json:"record"`
	BackupContent  string       `json:"backupContent"`
	CurrentContent *string      `json:"currentContent"`
	CurrentExists  bool         `json:"currentExists"`
	Truncated      bool         `json:"truncated"`
}

// RestoreResult describes the outcome of restoring a backup snapshot.
type RestoreResult struct {
	OK           bool    `json:"ok"`
	ID           string  `json:"id"`
	RestoredPath string  `json:"restoredPath"`
	SafetyBackup *string `json:"safetyBackup"`
}

func sanitizeBackupID(rawID string) (string, error) {
	clean := strings.TrimSpace(rawID)
	if clean == "" ||
		strings.Contains(clean, "/") ||
		strings.Contains(clean, `\`) ||
		strings.Contains(clean, "..") ||
		!strings.HasSuffix(clean, ".bak") {
		return "", errors.New("invalid backup id")
	}
	return clean, nil
}

// BackupsRoot returns <defaultRoot>/.mcp-backups.
func BackupsRoot(defaultRoot string) string {
	return filepath.Join(defaultRoot, BackupsDirName)
}

// CreateBackupSnapshot stores a backup file and its sidecar metadata JSON.
func CreateBackupSnapshot(safePath string, previousContent []byte, defaultRoot, tool string) (BackupRecord, string, error) {
	backupDir := BackupsRoot(defaultRoot)
	if err := os.MkdirAll(backupDir, 0o700); err != nil {
		return BackupRecord{}, "", err
	}

	fileName := filepath.Base(safePath)
	backupName := fmt.Sprintf("%d_%s_%s.bak", time.Now().UnixMilli(), RandomHex(3), fileName)
	backupPath := filepath.Join(backupDir, backupName)
	metaPath := backupPath + ".meta.json"

	relPath := fileName
	if rel, err := filepath.Rel(defaultRoot, safePath); err == nil {
		relPath = filepath.ToSlash(rel)
	}

	record := BackupRecord{
		ID:             backupName,
		OriginalPath:   safePath,
		RelPath:        relPath,
		FileName:       fileName,
		Tool:           tool,
		PreviousSHA256: SHA256Hex(previousContent),
		SizeBytes:      int64(len(previousContent)),
		CreatedAt:      time.Now().UTC().Format(time.RFC3339Nano),
		CanRestore:     true,
	}

	if err := os.WriteFile(backupPath, previousContent, 0o600); err != nil {
		return BackupRecord{}, "", err
	}
	metaBytes, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		_ = os.Remove(backupPath)
		return BackupRecord{}, "", err
	}
	if err := os.WriteFile(metaPath, metaBytes, 0o600); err != nil {
		_ = os.Remove(backupPath)
		return BackupRecord{}, "", err
	}

	return record, filepath.ToSlash(filepath.Join(BackupsDirName, backupName)), nil
}

// ListBackups returns all snapshots sorted newest-first (never nil).
func ListBackups(defaultRoot string) ([]BackupRecord, error) {
	backupDir := BackupsRoot(defaultRoot)
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return make([]BackupRecord, 0), nil
		}
		return nil, err
	}

	records := make([]BackupRecord, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".bak") {
			continue
		}
		fullPath := filepath.Join(backupDir, name)
		metaPath := fullPath + ".meta.json"

		if rawMeta, err := os.ReadFile(metaPath); err == nil {
			var parsed BackupRecord
			if json.Unmarshal(rawMeta, &parsed) == nil && parsed.ID != "" {
				parsed.CanRestore = parsed.OriginalPath != ""
				records = append(records, parsed)
				continue
			}
		}

		info, err := os.Stat(fullPath)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		derivedName := strings.TrimSuffix(legacyPrefixRE.ReplaceAllString(name, ""), ".bak")
		if derivedName == "" {
			derivedName = name
		}
		records = append(records, BackupRecord{
			ID:           name,
			OriginalPath: "",
			RelPath:      name,
			FileName:     derivedName,
			Tool:         "legacy",
			SizeBytes:    info.Size(),
			CreatedAt:    info.ModTime().UTC().Format(time.RFC3339Nano),
			CanRestore:   false,
		})
	}

	slices.SortFunc(records, func(a, b BackupRecord) int {
		return cmp.Compare(b.CreatedAt, a.CreatedAt)
	})
	return records, nil
}

// PreviewBackup reads a backup snapshot and current file (validated by resolveSafe).
func PreviewBackup(
	backupID string,
	defaultRoot string,
	resolveSafe func(string) (string, error),
	redact func(string) string,
) (BackupPreview, error) {
	cleanID, err := sanitizeBackupID(backupID)
	if err != nil {
		return BackupPreview{}, err
	}
	backupPath := filepath.Join(BackupsRoot(defaultRoot), cleanID)
	metaPath := backupPath + ".meta.json"

	backupInfo, err := os.Stat(backupPath)
	if err != nil {
		return BackupPreview{}, fmt.Errorf("backup not found: %s", cleanID)
	}
	if backupInfo.Size() > maxBackupPreviewReadBytes {
		return BackupPreview{}, fmt.Errorf("backup too large to preview (%d bytes)", backupInfo.Size())
	}
	rawBackup, err := os.ReadFile(backupPath)
	if err != nil {
		return BackupPreview{}, fmt.Errorf("backup not found: %s", cleanID)
	}

	var record BackupRecord
	if rawMeta, err := os.ReadFile(metaPath); err == nil && json.Unmarshal(rawMeta, &record) == nil && record.ID != "" {
		record.CanRestore = record.OriginalPath != ""
	} else {
		info, _ := os.Stat(backupPath)
		var size int64
		var createdAt string
		if info != nil {
			size = info.Size()
			createdAt = info.ModTime().UTC().Format(time.RFC3339Nano)
		}
		record = BackupRecord{
			ID:             cleanID,
			RelPath:        cleanID,
			FileName:       cleanID,
			Tool:           "legacy",
			PreviousSHA256: SHA256Hex(rawBackup),
			SizeBytes:      size,
			CreatedAt:      createdAt,
			CanRestore:     false,
		}
	}

	var currentPtr *string
	currentExists := false
	if record.OriginalPath != "" && resolveSafe != nil {
		if safeTarget, err := resolveSafe(record.OriginalPath); err == nil {
			if currInfo, err := os.Stat(safeTarget); err == nil && !currInfo.IsDir() {
				currentExists = true
				if currInfo.Size() <= maxBackupPreviewReadBytes {
					if rawCurr, err := os.ReadFile(safeTarget); err == nil {
						s := string(rawCurr)
						currentPtr = &s
					}
				} else {
					s := fmt.Sprintf("(current file too large to preview: %d bytes)", currInfo.Size())
					currentPtr = &s
				}
			}
		}
	}

	backupText := string(rawBackup)
	if redact != nil {
		backupText = redact(backupText)
		if currentPtr != nil {
			redacted := redact(*currentPtr)
			currentPtr = &redacted
		}
	}

	truncated := false
	if runes := []rune(backupText); len(runes) > maxPreviewChars {
		truncated = true
		backupText = string(runes[:maxPreviewChars]) + "\n... (truncated)"
	}
	if currentPtr != nil {
		if runes := []rune(*currentPtr); len(runes) > maxPreviewChars {
			truncated = true
			cut := string(runes[:maxPreviewChars]) + "\n... (truncated)"
			currentPtr = &cut
		}
	}

	return BackupPreview{
		Record:         record,
		BackupContent:  backupText,
		CurrentContent: currentPtr,
		CurrentExists:  currentExists,
		Truncated:      truncated,
	}, nil
}

// RestoreBackup atomically restores a snapshot after saving a safety copy of the current file.
func RestoreBackup(
	backupID string,
	defaultRoot string,
	resolveSafe func(string) (string, error),
) (RestoreResult, error) {
	cleanID, err := sanitizeBackupID(backupID)
	if err != nil {
		return RestoreResult{}, err
	}
	backupPath := filepath.Join(BackupsRoot(defaultRoot), cleanID)
	metaPath := backupPath + ".meta.json"

	rawMeta, err := os.ReadFile(metaPath)
	if err != nil {
		return RestoreResult{}, fmt.Errorf("backup metadata missing for %s; cannot determine original path safely", cleanID)
	}
	var record BackupRecord
	if err := json.Unmarshal(rawMeta, &record); err != nil || record.OriginalPath == "" {
		return RestoreResult{}, fmt.Errorf("backup %s has no recorded original path", cleanID)
	}

	safeDest, err := resolveSafe(record.OriginalPath)
	if err != nil {
		return RestoreResult{}, err
	}

	backupContent, err := os.ReadFile(backupPath)
	if err != nil {
		return RestoreResult{}, fmt.Errorf("backup file missing: %s", cleanID)
	}

	var safetyPtr *string
	if current, err := os.ReadFile(safeDest); err == nil {
		if string(current) != string(backupContent) {
			if _, relPath, err := CreateBackupSnapshot(safeDest, current, defaultRoot, "backup_restore"); err == nil {
				safetyPtr = &relPath
			} else {
				return RestoreResult{}, err
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return RestoreResult{}, err
	}

	if err := AtomicWrite(safeDest, backupContent); err != nil {
		return RestoreResult{}, err
	}

	return RestoreResult{
		OK:           true,
		ID:           cleanID,
		RestoredPath: safeDest,
		SafetyBackup: safetyPtr,
	}, nil
}

// DeleteBackup removes a snapshot and its metadata sidecar.
func DeleteBackup(backupID, defaultRoot string) error {
	cleanID, err := sanitizeBackupID(backupID)
	if err != nil {
		return err
	}
	backupPath := filepath.Join(BackupsRoot(defaultRoot), cleanID)
	metaPath := backupPath + ".meta.json"

	info, err := os.Lstat(backupPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("backup not found: %s", cleanID)
		}
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("invalid backup entry: %s", cleanID)
	}

	if err := os.Remove(backupPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	_ = os.Remove(metaPath)
	return nil
}
