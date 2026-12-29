package debian

import (
	"github.com/digiconvent/install_on_debian/binary"
	"github.com/digiconvent/install_on_debian/internal/systemctl"
	"github.com/digiconvent/install_on_debian/internal/user"
)

func (b *Binary) Install() error {
	account, err := user.CreateOrGet(b.name)
	if err != nil {
		return err
	}
	unit, err := systemctl.Get(b.name)
	if err != nil {
		return err
	}
	if err := binary.New(b.name).HardLinkToHome(); err != nil {
		return err
	}
	if err := account.TakeOwnershipOf(user.Home(b.name)); err != nil {
		return err
	}
	if !unit.IsInstalled() {
		if err := unit.Install(); err != nil {
			return err
		}
	}
	return unit.Start()
}
