package install_on_debian_test

import (
	"os"
	"testing"

	"github.com/digiconvent/install_on_debian/internal/tests/helpers"
	"github.com/digiconvent/install_on_debian/internal/user"
)

func TestCreateOrGet_CreatesTheAccountWithItsServiceRightsAndDeleteRemovesThem(t *testing.T) {
	name := helpers.RandomName()
	account, err := user.CreateOrGet(name)
	if err != nil {
		t.Fatal(err)
	}
	if !user.Exists(name) {
		t.Error("expected the account to exist")
	}
	if _, err := os.Stat("/etc/sudoers.d/" + name); err != nil {
		t.Errorf("expected the sudoers rule: %v", err)
	}
	if _, err := os.Stat(user.Home(name)); err != nil {
		t.Errorf("expected the home folder: %v", err)
	}
	if err := account.Delete(); err != nil {
		t.Fatal(err)
	}
	if user.Exists(name) {
		t.Error("expected the account to be gone")
	}
	if _, err := os.Stat("/etc/sudoers.d/" + name); !os.IsNotExist(err) {
		t.Errorf("expected the sudoers rule to be gone, got %v", err)
	}
	if _, err := os.Stat(user.Home(name)); !os.IsNotExist(err) {
		t.Errorf("expected the home folder to be gone, got %v", err)
	}
}
