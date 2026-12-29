package debian

import "github.com/digiconvent/install_on_debian/internal/systemctl"

func (b *Binary) Start() error {
	unit, err := systemctl.Get(b.name)
	if err != nil {
		return err
	}
	return unit.Start()
}
