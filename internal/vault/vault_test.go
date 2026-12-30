package vault

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBackupAndTrashLifecycle(t *testing.T) {
	root := t.TempDir()
	filePath := filepath.Join(root, "note.txt")
	if err := AtomicWrite(filePath, []byte("v1 sk_1234567890abcdefghij")); err != nil {
		t.Fatal(err)
	}

	orig, _ := os.ReadFile(filePath)
	rec, _, err := CreateBackupSnapshot(filePath, orig, root, "edit_file")
	if err != nil {
		t.Fatal(err)
	}

	list, err := ListBackups(root)
	if err != nil || len(list) != 1 || !list[0].CanRestore {
		t.Fatalf("unexpected ListBackups: %+v %v", list, err)
	}

	if err := AtomicWrite(filePath, []byte("v2")); err != nil {
		t.Fatal(err)
	}

	preview, err := PreviewBackup(rec.ID, root, func(p string) (string, error) { return p, nil }, func(s string) string { return "[R]" })
	if err != nil || preview.BackupContent != "[R]" || !preview.CurrentExists {
		t.Fatalf("unexpected PreviewBackup: %+v %v", preview, err)
	}

	res, err := RestoreBackup(rec.ID, root, func(p string) (string, error) { return p, nil })
	if err != nil || !res.OK || res.SafetyBackup == nil {
		t.Fatalf("unexpected RestoreBackup: %+v %v", res, err)
	}
	restored, _ := os.ReadFile(filePath)
	if string(restored) != string(orig) {
		t.Fatalf("expected %q, got %q", orig, restored)
	}

	if err := DeleteBackup(rec.ID, root); err != nil {
		t.Fatalf("DeleteBackup failed: %v", err)
	}

	// Trash lifecycle
	tr, err := MoveToTrash(filePath, []string{root}, root, "cleanup")
	if err != nil {
		t.Fatalf("MoveToTrash failed: %v", err)
	}
	if _, err := os.Stat(filePath); !os.IsNotExist(err) {
		t.Fatalf("expected original file moved to trash")
	}
	items, err := ListTrash(root)
	if err != nil || len(items) != 1 || items[0].ID != tr.ID {
		t.Fatalf("unexpected ListTrash: %+v %v", items, err)
	}
	if _, err := RestoreFromTrash(tr.ID, []string{root}, root, false, func(p string) (string, error) { return p, nil }); err != nil {
		t.Fatalf("RestoreFromTrash failed: %v", err)
	}
	if _, err := MoveToTrash(filePath, []string{root}, root, "again"); err != nil {
		t.Fatal(err)
	}
	removed, err := EmptyTrash(root)
	if err != nil || removed != 1 {
		t.Fatalf("EmptyTrash failed: removed=%d err=%v", removed, err)
	}
}
