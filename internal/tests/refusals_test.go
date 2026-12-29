package install_on_debian_test

import (
	"testing"

	"github.com/digiconvent/install_on_debian"
	"github.com/digiconvent/install_on_debian/internal/tests/helpers"
)

func TestIsInstalled_IsFalseForAServiceThatWasNeverInstalled(t *testing.T) {
	if install_on_debian.NewBinary(helpers.RandomName()).IsInstalled() {
		t.Error("expected a binary with a random name not to be installed")
	}
}

func TestStart_ReportsAServiceThatIsNotInstalled(t *testing.T) {
	if err := install_on_debian.NewBinary(helpers.RandomName()).Start(); err == nil {
		t.Fatal("expected an error when starting a service that is not installed")
	}
}

func TestTakeOwnershipOf_ReportsAServiceUserThatDoesNotExist(t *testing.T) {
	if err := install_on_debian.NewBinary(helpers.RandomName()).TakeOwnershipOf(t.TempDir()); err == nil {
		t.Fatal("expected an error when the service user does not exist")
	}
}
