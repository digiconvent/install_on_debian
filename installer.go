package install_on_debian

import (
	"github.com/digiconvent/install_on_debian/systemctl"
)

type Installer interface {
	Install() (systemctl.StartedService, error)
	Uninstall() error
	IsInstalled() bool
	IsRunning() (bool, error)
}
