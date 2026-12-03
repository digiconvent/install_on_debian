package install_on_debian_test

import (
	"testing"

	"github.com/digiconvent/install_on_debian"
)

func TestNewBinaryReturnsAnInstaller(t *testing.T) {
	var installer install_on_debian.Installer = install_on_debian.NewBinary(randSeq(10))

	if installer.IsInstalled() {
		t.Error("expected a binary with a random name not to be installed")
	}
}
