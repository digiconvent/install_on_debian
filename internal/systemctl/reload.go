package systemctl

import "github.com/digiconvent/install_on_debian/internal/utils"

func (u *Unit) reload() error {
	_, err := utils.Execute("systemctl", "daemon-reload")
	return err
}
