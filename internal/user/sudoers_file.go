package user

import "path"

func (a *Account) sudoersFile() string {
	return path.Join("/etc/sudoers.d", a.name)
}
