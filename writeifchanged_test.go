package atomicwrite

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteIfChanged_NewFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	changed, err := WriteIfChanged(path, []byte(`{"key":"value"}`))
	if err != nil {
		t.Fatalf("WriteIfChanged new file: %v", err)
	}

	if !changed {
		t.Error("expected changed=true for new file")
	}

	assertFileContent(t, path, `{"key":"value"}`)
}

func TestWriteIfChanged_SameContent(t *testing.T) {
	t.Parallel()

	path := tempFile(t, "unchanged")

	info, statErr := os.Stat(path)
	if statErr != nil {
		t.Fatalf("stat before: %v", statErr)
	}

	originalTime := info.ModTime()

	changed, err := WriteIfChanged(path, []byte("unchanged"))
	if err != nil {
		t.Fatalf("WriteIfChanged same content: %v", err)
	}

	if changed {
		t.Error("expected changed=false for identical content")
	}

	assertFileContent(t, path, "unchanged")

	updatedInfo, statErr := os.Stat(path)
	if statErr != nil {
		t.Fatalf("stat after: %v", statErr)
	}

	if !originalTime.Equal(updatedInfo.ModTime()) {
		t.Error("mtime should not change when content is skipped")
	}
}

func TestWriteIfChanged_DifferentContent(t *testing.T) {
	t.Parallel()

	path := tempFile(t, "old")

	changed, err := WriteIfChanged(path, []byte("new"))
	if err != nil {
		t.Fatalf("WriteIfChanged different content: %v", err)
	}

	if !changed {
		t.Error("expected changed=true for different content")
	}

	assertFileContent(t, path, "new")
}

func TestWriteIfChanged_EmptyFile_EmptyData(t *testing.T) {
	t.Parallel()

	path := tempFile(t, "")

	changed, err := WriteIfChanged(path, []byte{})
	if err != nil {
		t.Fatalf("WriteIfChanged empty: %v", err)
	}

	if changed {
		t.Error("expected changed=false for identical empty content")
	}
}

func TestWriteIfChanged_NewFile_EmptyData(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "empty.json")

	changed, err := WriteIfChanged(path, []byte{})
	if err != nil {
		t.Fatalf("WriteIfChanged new empty file: %v", err)
	}

	if !changed {
		t.Error("expected changed=true for new file even with empty data")
	}

	assertFileContent(t, path, "")
}

func TestWriteIfChanged_PreservesPermissions(t *testing.T) {
	t.Parallel()

	path := tempFile(t, "original")

	err := os.Chmod(path, 0o600)
	if err != nil {
		t.Fatalf("chmod: %v", err)
	}

	changed, writeErr := WriteIfChanged(path, []byte("updated"))
	if writeErr != nil {
		t.Fatalf("WriteIfChanged: %v", writeErr)
	}

	if !changed {
		t.Error("expected changed=true for different content")
	}

	info, statErr := os.Stat(path)
	if statErr != nil {
		t.Fatalf("stat: %v", statErr)
	}

	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("permissions = %o, want 0o600", perm)
	}
}

func TestWriteIfChanged_LeavesNoLeftoverFiles(t *testing.T) {
	t.Parallel()

	path := tempFile(t, "original")

	changed, err := WriteIfChanged(path, []byte("updated"))
	if err != nil {
		t.Fatalf("WriteIfChanged: %v", err)
	}

	if !changed {
		t.Error("expected changed=true for different content")
	}

	tmpMatches, globErr := filepath.Glob(filepath.Join(filepath.Dir(path), "*.tmp"))
	if globErr != nil {
		t.Fatalf("glob: %v", globErr)
	}

	if len(tmpMatches) > 0 {
		t.Errorf("expected no temp files after write, found: %v", tmpMatches)
	}
}

func TestWriteIfChangedWithPerm_NewFileSetsPerm(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "generated-config")

	changed, err := WriteIfChangedWithPerm(path, []byte("token=secret"), 0o600)
	if err != nil {
		t.Fatalf("WriteIfChangedWithPerm new file: %v", err)
	}

	if !changed {
		t.Error("expected changed=true for new file")
	}

	assertFileContent(t, path, "token=secret")

	info, statErr := os.Stat(path)
	if statErr != nil {
		t.Fatalf("stat: %v", statErr)
	}

	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("perm = %o, want 600", got)
	}
}

func TestWriteIfChangedWithPerm_NewFileIntoMissingParentDir(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "cache", "generated", "file.json")

	changed, err := WriteIfChangedWithPerm(path, []byte("hello"), 0o600)
	if err != nil {
		t.Fatalf("WriteIfChangedWithPerm into a missing parent dir: %v", err)
	}

	if !changed {
		t.Error("expected changed=true for new file")
	}

	assertFileContent(t, path, "hello")
}

func TestWriteIfChangedWithPerm_OverridesExistingPermOnChange(t *testing.T) {
	t.Parallel()

	path := tempFile(t, "old")

	changed, err := WriteIfChangedWithPerm(path, []byte("new"), 0o600)
	if err != nil {
		t.Fatalf("WriteIfChangedWithPerm: %v", err)
	}

	if !changed {
		t.Error("expected changed=true for different content")
	}

	assertFileContent(t, path, "new")

	info, statErr := os.Stat(path)
	if statErr != nil {
		t.Fatalf("stat: %v", statErr)
	}

	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("perm = %o, want 600 (explicit perm takes precedence)", got)
	}
}

func TestWriteIfChangedWithPerm_SkippedWriteDoesNotChmod(t *testing.T) {
	t.Parallel()

	path := tempFile(t, "unchanged")

	chmodErr := os.Chmod(path, 0o600)
	if chmodErr != nil {
		t.Fatalf("chmod: %v", chmodErr)
	}

	info, statErr := os.Stat(path)
	if statErr != nil {
		t.Fatalf("stat before: %v", statErr)
	}

	originalTime := info.ModTime()

	changed, writeErr := WriteIfChangedWithPerm(path, []byte("unchanged"), 0o644)
	if writeErr != nil {
		t.Fatalf("WriteIfChangedWithPerm: %v", writeErr)
	}

	if changed {
		t.Error("expected changed=false for identical content")
	}

	updatedInfo, statErr := os.Stat(path)
	if statErr != nil {
		t.Fatalf("stat after: %v", statErr)
	}

	if got := updatedInfo.Mode().Perm(); got != 0o600 {
		t.Errorf("perm = %o, want 600 (a skipped write must not chmod)", got)
	}

	if !originalTime.Equal(updatedInfo.ModTime()) {
		t.Error("mtime should not change when content is skipped")
	}
}

func TestWriteVerifiedWithPerm_RejectsConcurrentModification(t *testing.T) {
	t.Parallel()

	path := tempFile(t, "original")

	fingerprint := FingerprintFromBytes([]byte("original"))

	modifiedErr := os.WriteFile(path, []byte("modified"), 0o644)
	if modifiedErr != nil {
		t.Fatalf("modify file: %v", modifiedErr)
	}

	writeErr := writeVerifiedWithPerm(path, []byte("updated"), 0o600, fingerprint)
	if writeErr == nil {
		t.Fatal("expected error for concurrent modification, got nil")
	}

	if !errors.Is(writeErr, ErrConcurrentModification) {
		t.Errorf("expected ErrConcurrentModification, got: %v", writeErr)
	}

	assertFileContent(t, path, "modified")

	tmpMatches, globErr := filepath.Glob(filepath.Join(filepath.Dir(path), "testfile.*.tmp"))
	if globErr != nil {
		t.Fatalf("glob: %v", globErr)
	}

	if len(tmpMatches) > 0 {
		t.Errorf("temp files should be cleaned up on error, found: %v", tmpMatches)
	}
}
