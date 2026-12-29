package systemctl

import (
	"errors"
	"os"

	"github.com/digiconvent/install_on_debian/internal/systemctl/unit_file"
	"github.com/digiconvent/install_on_debian/internal/user"
)

func (u *Unit) Install() error {
	if os.Geteuid() != 0 {
		return errors.New("installing a service needs root permissions")
	}
	if !user.Exists(u.name) {
		return errors.New("the service user " + u.name + " does not exist")
	}
	contents, err := unit_file.Contents(u.name)
	if err != nil {
		return err
	}
	if err := os.WriteFile(unit_file.Path(u.name), []byte(contents), 0o644); err != nil {
		return err
	}
	return u.reload()
}
