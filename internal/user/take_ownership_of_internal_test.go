package user

import (
	"os"
	"os/user"
	"path/filepath"
	"testing"
)

func currentAccount(t *testing.T) *Account {
	t.Helper()
	current, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	return &Account{name: current.Username}
}

func TestTakeOwnershipOf_WalksTheWholeFolder(t *testing.T) {
	folder := t.TempDir()
	if err := os.MkdirAll(filepath.Join(folder, "iam"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "iam", "iam.db"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := currentAccount(t).TakeOwnershipOf(folder); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestTakeOwnershipOf_ReportsAMissingPath(t *testing.T) {
	if err := currentAccount(t).TakeOwnershipOf(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("expected a missing path to be reported")
	}
}

func TestTakeOwnershipOf_ReportsAnUnknownUser(t *testing.T) {
	if err := (&Account{name: "no-such-user-for-install-on-debian"}).TakeOwnershipOf(t.TempDir()); err == nil {
		t.Error("expected an unknown user to be reported")
	}
}

func TestHome_PointsIntoHome(t *testing.T) {
	if got := Home("digiconvent"); got != "/home/digiconvent" {
		t.Errorf("expected /home/digiconvent, got %s", got)
	}
}
