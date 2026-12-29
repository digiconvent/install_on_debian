package binary

import (
	"path"

	"github.com/digiconvent/install_on_debian/internal/user"
)

func Path(name string) string {
	return path.Join(user.Home(name), "main")
}
