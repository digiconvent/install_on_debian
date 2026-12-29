package systemctl

import "github.com/digiconvent/install_on_debian/internal/utils"

func (u *Unit) Stop() error {
	_, err := utils.Execute("systemctl", "stop", u.name)
	return err
}
