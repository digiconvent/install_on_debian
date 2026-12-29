package install_on_debian_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/digiconvent/install_on_debian"
	"github.com/digiconvent/install_on_debian/binary"
	"github.com/digiconvent/install_on_debian/internal/systemctl"
	"github.com/digiconvent/install_on_debian/internal/systemctl/status"
	"github.com/digiconvent/install_on_debian/internal/tests/helpers"
	"github.com/digiconvent/install_on_debian/internal/user"
)

func TestInstallOnDebian_RunsTheServiceUntilItIsUninstalled(t *testing.T) {
	name := helpers.RandomName()
	installer := install_on_debian.NewBinary(name)
	prepared := filepath.Join(user.Home(name), "data", "iam")
	if err := os.MkdirAll(prepared, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := installer.Install(); err != nil {
		t.Fatal(err)
	}
	helpers.WaitUntilRunning(t, name, installer)
	helpers.ExpectOwnedBy(t, name, user.Home(name), prepared)
	expectTheRunningBinaryAt(t, binary.Path(name))

	time.Sleep(2 * time.Second)
	unit, err := systemctl.Get(name)
	if err != nil {
		t.Fatal(err)
	}
	current, err := unit.ReadStatus()
	if err != nil {
		t.Fatal(err)
	}
	if current.ActiveState != status.Active || current.SubState != status.Running {
		t.Errorf("expected the service to stay active and running, got %s/%s", current.ActiveState, current.SubState)
	}
	if current.MainPid == 0 {
		t.Error("expected the service to have a main process")
	}

	if err := installer.Stop(); err != nil {
		t.Fatal(err)
	}
	if running, _ := installer.IsRunning(); running {
		t.Error("expected the service to be stopped")
	}
	if err := installer.Start(); err != nil {
		t.Fatal(err)
	}
	helpers.WaitUntilRunning(t, name, installer)

	data := filepath.Join(t.TempDir(), "data")
	if err := os.MkdirAll(filepath.Join(data, "iam"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := installer.TakeOwnershipOf(data); err != nil {
		t.Fatal(err)
	}
	helpers.ExpectOwnedBy(t, name, data, filepath.Join(data, "iam"))

	if err := installer.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if installer.IsInstalled() {
		t.Error("expected the service to be gone after uninstalling")
	}
	if running, _ := installer.IsRunning(); running {
		t.Error("expected the service to be stopped after uninstalling")
	}
	if user.Exists(name) {
		t.Error("expected the service user to be deleted after uninstalling")
	}
}

func expectTheRunningBinaryAt(t *testing.T, path string) {
	t.Helper()
	running, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	linked, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.Stat(running)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(linked, source) {
		t.Errorf("expected %s to be a hard link to %s", path, running)
	}
}
