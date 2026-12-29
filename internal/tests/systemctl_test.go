package install_on_debian_test

import (
	"strings"
	"testing"

	"github.com/digiconvent/install_on_debian/binary"
	"github.com/digiconvent/install_on_debian/internal/systemctl"
	"github.com/digiconvent/install_on_debian/internal/systemctl/unit_file"
	"github.com/digiconvent/install_on_debian/internal/tests/helpers"
	"github.com/digiconvent/install_on_debian/internal/user"
)

func TestGet_ReportsAMissingSystemctl(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := systemctl.Get("anything"); err == nil {
		t.Fatal("expected an error when systemctl cannot be found")
	}
}

func TestUnitFile_AlwaysRestartsAndMayBindLowPorts(t *testing.T) {
	name := helpers.RandomName()
	account, err := user.CreateOrGet(name)
	if err != nil {
		t.Fatal(err)
	}
	defer account.Delete()
	if err := binary.New(name).HardLinkToHome(); err != nil {
		t.Fatal(err)
	}
	contents, err := unit_file.Contents(name)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"Restart=always", "RestartSec=5", "AmbientCapabilities=CAP_NET_BIND_SERVICE"} {
		if !strings.Contains(contents, "\n"+line+"\n") {
			t.Errorf("expected the unit to contain %q", line)
		}
	}
}

func TestUnit_InstallsAndUninstallsTheServiceFile(t *testing.T) {
	name := helpers.RandomName()
	account, err := user.CreateOrGet(name)
	if err != nil {
		t.Fatal(err)
	}
	defer account.Delete()
	if err := binary.New(name).HardLinkToHome(); err != nil {
		t.Fatal(err)
	}
	unit, err := systemctl.Get(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := unit.Install(); err != nil {
		t.Fatal(err)
	}
	if !unit.IsInstalled() {
		t.Error("expected the service file to exist")
	}
	if err := unit.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if unit.IsInstalled() {
		t.Error("expected the service file to be gone")
	}
	current, err := unit.ReadStatus()
	if err != nil {
		t.Fatal(err)
	}
	if current.LoadState != "not-found" {
		t.Errorf("expected systemd to have forgotten the unit after the reload, got %q", current.LoadState)
	}
}
