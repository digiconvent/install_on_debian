package user

import "github.com/digiconvent/install_on_debian/internal/utils"

func CreateOrGet(name string) (*Account, error) {
	account := &Account{name: name}
	if Exists(name) {
		return account, nil
	}
	if _, err := utils.Execute("useradd", "--create-home", name); err != nil {
		return nil, err
	}
	if err := account.grantServiceControl(); err != nil {
		return nil, err
	}
	return account, nil
}
