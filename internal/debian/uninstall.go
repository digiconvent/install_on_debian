package debian

import (
	"github.com/digiconvent/install_on_debian/internal/systemctl"
	"github.com/digiconvent/install_on_debian/internal/user"
)

func (b *Binary) Uninstall() error {
	unit, err := systemctl.Get(b.name)
	if err != nil {
		return err
	}
	running, err := unit.IsRunning()
	if err != nil {
		return err
	}
	if running {
		if err := unit.Stop(); err != nil {
			return err
		}
	}
	if err := unit.Uninstall(); err != nil {
		return err
	}
	if !user.Exists(b.name) {
		return nil
	}
	account, err := user.CreateOrGet(b.name)
	if err != nil {
		return err
	}
	return account.Delete()
}
