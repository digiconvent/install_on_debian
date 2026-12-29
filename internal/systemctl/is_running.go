package systemctl

import "github.com/digiconvent/install_on_debian/internal/systemctl/status"

func (u *Unit) IsRunning() (bool, error) {
	current, err := u.ReadStatus()
	if err != nil {
		return false, err
	}
	return current.ActiveState == status.Active && current.SubState == status.Running, nil
}
