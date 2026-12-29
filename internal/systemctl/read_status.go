package systemctl

import (
	"github.com/digiconvent/install_on_debian/internal/systemctl/status"
	"github.com/digiconvent/install_on_debian/internal/utils"
)

func (u *Unit) ReadStatus() (status.Status, error) {
	output, err := utils.Execute("systemctl", "show", u.name+".service")
	if err != nil {
		return status.Status{}, err
	}
	return status.Parse(output), nil
}
