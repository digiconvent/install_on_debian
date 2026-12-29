package install_on_debian

import "github.com/digiconvent/install_on_debian/internal/debian"

type Installer interface {
	Install() error
	Uninstall() error
	IsInstalled() bool
	IsRunning() (bool, error)
	Start() error
	Stop() error
	TakeOwnershipOf(path string) error
}

func NewBinary(name string) Installer {
	return debian.NewBinary(name)
}
