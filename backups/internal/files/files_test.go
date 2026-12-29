package files_test

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/digiconvent/install_on_debian/backups/internal/files"
)

func TestSizeOf_AddsUpEveryFileUnderEveryPath(t *testing.T) {
	folder := t.TempDir()
	os.WriteFile(filepath.Join(folder, "a"), make([]byte, 3), 0o600)
	os.Mkdir(filepath.Join(folder, "nested"), 0o700)
	os.WriteFile(filepath.Join(folder, "nested", "b"), make([]byte, 4), 0o600)
	size, err := files.SizeOf(filepath.Join(folder, "a"), filepath.Join(folder, "nested"))
	if err != nil || size != 7 {
		t.Errorf("expected 7 bytes, got %d (%v)", size, err)
	}
}

func TestFreeSpace_ReadsTheFileSystem(t *testing.T) {
	if free, err := files.FreeSpace(t.TempDir()); err != nil || free == 0 {
		t.Errorf("expected free space, got %d (%v)", free, err)
	}
	if _, err := files.FreeSpace(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("expected an error for a missing path")
	}
}

func TestCopyFile_RefusesAMissingSource(t *testing.T) {
	folder := t.TempDir()
	if err := files.CopyFile(filepath.Join(folder, "missing"), filepath.Join(folder, "copy")); err == nil {
		t.Error("expected an error for a missing source")
	}
}

func TestCopyFile_RefusesAMissingTargetFolder(t *testing.T) {
	folder := t.TempDir()
	os.WriteFile(filepath.Join(folder, "a"), []byte("a"), 0o600)
	if err := files.CopyFile(filepath.Join(folder, "a"), filepath.Join(folder, "missing", "a")); err == nil {
		t.Error("expected an error for a missing target folder")
	}
}

func TestCopyTree_RefusesWhatIsNotAFileFolderOrLink(t *testing.T) {
	folder := t.TempDir()
	source := filepath.Join(folder, "source")
	os.Mkdir(source, 0o700)
	if err := syscall.Mkfifo(filepath.Join(source, "pipe"), 0o600); err != nil {
		t.Skip("no fifo support")
	}
	if err := files.CopyTree(source, filepath.Join(folder, "target")); err == nil {
		t.Error("expected an error for a pipe")
	}
}

func TestCopyTree_RefusesAnExistingTarget(t *testing.T) {
	folder := t.TempDir()
	if err := files.CopyTree(folder, folder); err == nil {
		t.Error("expected an error when the target exists")
	}
}
