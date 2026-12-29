package user

import (
	"os"

	"github.com/digiconvent/install_on_debian/internal/utils"
)

func (a *Account) Delete() error {
	if _, err := utils.Execute("userdel", "-r", a.name); err != nil {
		return err
	}
	if err := os.Remove(a.sudoersFile()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
