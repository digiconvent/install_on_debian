package debian

import (
	"errors"

	"github.com/digiconvent/install_on_debian/internal/user"
)

func (b *Binary) TakeOwnershipOf(path string) error {
	if !user.Exists(b.name) {
		return errors.New("the service user " + b.name + " does not exist")
	}
	account, err := user.CreateOrGet(b.name)
	if err != nil {
		return err
	}
	return account.TakeOwnershipOf(path)
}
