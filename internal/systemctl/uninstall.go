package systemctl

import (
	"os"

	"github.com/digiconvent/install_on_debian/internal/systemctl/unit_file"
)

func (u *Unit) Uninstall() error {
	if err := os.Remove(unit_file.Path(u.name)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return u.reload()
}
