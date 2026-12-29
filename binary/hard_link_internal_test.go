package binary

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), 0o755); err != nil {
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

func TestHardLink_ReplacesTheInstalledBinaryWithoutLeavingATemporaryFile(t *testing.T) {
	folder := t.TempDir()
	source, target := filepath.Join(folder, "upgrade"), filepath.Join(folder, "main")
	writeFile(t, source, "new binary")
	writeFile(t, target, "old binary")
	if err := hardLink(source, target); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectContents(t, target, "new binary")
	if _, err := os.Stat(target + ".new"); !os.IsNotExist(err) {
		t.Errorf("expected no temporary file, got %v", err)
	}
}

func TestHardLink_PlacesAFirstBinary(t *testing.T) {
	folder := t.TempDir()
	source, target := filepath.Join(folder, "upgrade"), filepath.Join(folder, "main")
	writeFile(t, source, "new binary")
	if err := hardLink(source, target); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectContents(t, target, "new binary")
}

func TestHardLink_IsHarmlessWhenTheBinaryIsAlreadyLinked(t *testing.T) {
	folder := t.TempDir()
	source, target := filepath.Join(folder, "upgrade"), filepath.Join(folder, "main")
	writeFile(t, source, "same binary")
	if err := hardLink(source, target); err != nil {
		t.Fatal(err)
	}
	if err := hardLink(source, target); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectContents(t, target, "same binary")
	if _, err := os.Stat(target + ".new"); !os.IsNotExist(err) {
		t.Errorf("expected no temporary file, got %v", err)
	}
}

func TestHardLink_LeavesTheInstalledBinaryWhenTheSourceIsMissing(t *testing.T) {
	folder := t.TempDir()
	target := filepath.Join(folder, "main")
	writeFile(t, target, "old binary")
	if err := hardLink(filepath.Join(folder, "missing"), target); err == nil {
		t.Fatal("expected an error")
	}
	expectContents(t, target, "old binary")
}

func TestPath_PointsIntoTheServiceUsersHome(t *testing.T) {
	if got := Path("digiconvent"); got != "/home/digiconvent/main" {
		t.Errorf("expected /home/digiconvent/main, got %s", got)
	}
}
