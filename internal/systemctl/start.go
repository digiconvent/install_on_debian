package systemctl

import "github.com/digiconvent/install_on_debian/internal/utils"

func (u *Unit) Start() error {
	_, err := utils.Execute("systemctl", "start", u.name)
	return err
}
