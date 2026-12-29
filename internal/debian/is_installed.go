package debian

import "github.com/digiconvent/install_on_debian/internal/systemctl"

func (b *Binary) IsInstalled() bool {
	unit, err := systemctl.Get(b.name)
	if err != nil {
		return false
	}
	return unit.IsInstalled()
}
