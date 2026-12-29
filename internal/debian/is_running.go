package debian

import "github.com/digiconvent/install_on_debian/internal/systemctl"

func (b *Binary) IsRunning() (bool, error) {
	unit, err := systemctl.Get(b.name)
	if err != nil {
		return false, err
	}
	return unit.IsRunning()
}
