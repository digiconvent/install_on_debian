package install_on_debian_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/digiconvent/install_on_debian/backups"
)

type installation struct {
	home, binary, data string
	backups            backups.Folder
}

func newInstallation(t *testing.T) installation {
	home := t.TempDir()
	i := installation{home: home, binary: filepath.Join(home, "main"), data: filepath.Join(home, "data")}
	i.backups = backups.NewFolder(filepath.Join(home, "upgrade-backup"), i.binary, i.data)
	write(t, i.binary, "old binary", 0o755)
	write(t, filepath.Join(i.data, "iam", "iam.db"), "old rows", 0o600)
	if err := os.Symlink("iam", filepath.Join(i.data, "current")); err != nil {
		t.Fatal(err)
	}
	return i
}

func write(t *testing.T, path, contents string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), mode); err != nil {
		t.Fatal(err)
	}
}

func expectContents(t *testing.T, path, contents string) {
	t.Helper()
	read, err := os.ReadFile(path)
	if err != nil || string(read) != contents {
		t.Errorf("expected %s to contain %q, got %q (%v)", path, contents, read, err)
	}
}

func TestFolder_RestoresTheBinaryAndTheDataAsTheyWereBeforeTheUpgrade(t *testing.T) {
	i := newInstallation(t)
	if err := i.backups.Make(); err != nil {
		t.Fatalf("backing up failed: %v", err)
	}
	if !i.backups.Exist() {
		t.Fatal("expected the backups to exist")
	}
	write(t, i.binary, "new binary", 0o755)
	write(t, filepath.Join(i.data, "iam", "iam.db"), "migrated rows", 0o600)
	write(t, filepath.Join(i.data, "sys", "sys.db"), "new package", 0o600)
	if err := i.backups.Restore(); err != nil {
		t.Fatalf("restoring failed: %v", err)
	}
	expectContents(t, i.binary, "old binary")
	expectContents(t, filepath.Join(i.data, "iam", "iam.db"), "old rows")
	expectContents(t, filepath.Join(i.data, "current", "iam.db"), "old rows")
	if _, err := os.Stat(filepath.Join(i.data, "sys")); !os.IsNotExist(err) {
		t.Errorf("expected the new package's data to be gone, got %v", err)
	}
	if info, err := os.Stat(i.binary); err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("expected the binary to stay executable, got %v (%v)", info, err)
	}
}

func TestFolder_DeletesTheBackupsAndAnyPartialOnes(t *testing.T) {
	i := newInstallation(t)
	if err := i.backups.Make(); err != nil {
		t.Fatalf("backing up failed: %v", err)
	}
	write(t, filepath.Join(i.backups.Location()+".partial", "leftover"), "half", 0o600)
	if err := i.backups.Delete(); err != nil {
		t.Fatalf("deleting failed: %v", err)
	}
	if i.backups.Exist() {
		t.Error("expected the backups to be gone")
	}
	if _, err := os.Stat(i.backups.Location() + ".partial"); !os.IsNotExist(err) {
		t.Errorf("expected the partial backups to be gone, got %v", err)
	}
}

func TestFolder_FinishesADeleteThatWasInterrupted(t *testing.T) {
	i := newInstallation(t)
	write(t, filepath.Join(i.backups.Location()+".deleting", "1-data", "iam", "iam.db"), "half deleted", 0o600)
	if i.backups.Exist() {
		t.Fatal("expected half deleted backups not to count as backups")
	}
	if err := i.backups.Make(); err != nil {
		t.Fatalf("backing up failed: %v", err)
	}
	if err := i.backups.Delete(); err != nil {
		t.Fatalf("deleting failed: %v", err)
	}
	if _, err := os.Stat(i.backups.Location() + ".deleting"); !os.IsNotExist(err) {
		t.Errorf("expected the half deleted backups to be gone, got %v", err)
	}
	if i.backups.Exist() {
		t.Error("expected the backups to be gone")
	}
}

func TestFolder_DeletesNothingWithoutBackups(t *testing.T) {
	if err := newInstallation(t).backups.Delete(); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestFolder_LeavesNoBackupsWhenBackingUpFails(t *testing.T) {
	i := newInstallation(t)
	if err := os.Remove(i.binary); err != nil {
		t.Fatal(err)
	}
	if err := i.backups.Make(); err == nil {
		t.Fatal("expected backing up a missing binary to fail")
	}
	if i.backups.Exist() {
		t.Error("expected no backups after a failed backup")
	}
}

func TestFolder_HasRoomForASmallInstallation(t *testing.T) {
	if err := newInstallation(t).backups.HaveRoom(); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestFolder_ReportsAMissingDataFolderWhenMeasuring(t *testing.T) {
	i := newInstallation(t)
	if err := os.RemoveAll(i.data); err != nil {
		t.Fatal(err)
	}
	if err := i.backups.HaveRoom(); err == nil {
		t.Error("expected an error for a missing data folder")
	}
}

func TestFolder_ReportsMissingBackupsWhenRestoring(t *testing.T) {
	if err := newInstallation(t).backups.Restore(); err == nil {
		t.Error("expected an error without backups")
	}
}
