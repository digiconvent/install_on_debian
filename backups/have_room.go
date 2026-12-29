package backups

import (
	"fmt"
	"path/filepath"

	"github.com/digiconvent/install_on_debian/backups/internal/files"
)

func (f Folder) HaveRoom() error {
	installed, err := files.SizeOf(f.paths...)
	if err != nil {
		return err
	}
	free, err := files.FreeSpace(filepath.Dir(f.location))
	if err != nil {
		return err
	}
	if needed := 2 * installed; free < needed {
		return fmt.Errorf("%d bytes are needed for the backups and a restore, only %d are free", needed, free)
	}
	return nil
}
