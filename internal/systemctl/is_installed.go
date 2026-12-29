package systemctl

import (
	"github.com/digiconvent/install_on_debian/internal/systemctl/unit_file"
	"github.com/digiconvent/install_on_debian/internal/utils"
)

func (u *Unit) IsInstalled() bool {
	return utils.FileExists(unit_file.Path(u.name))
}
