package backups

import (
	"os"
	"path/filepath"

	"github.com/digiconvent/install_on_debian/backups/internal/files"
)

func (f Folder) Restore() error {
	for index, path := range f.paths {
		restoring := path + ".restoring"
		if err := os.RemoveAll(restoring); err != nil {
			return err
		}
		if err := files.CopyTree(filepath.Join(f.location, copyName(index, path)), restoring); err != nil {
			return err
		}
		if err := os.RemoveAll(path); err != nil {
			return err
		}
		if err := os.Rename(restoring, path); err != nil {
			return err
		}
	}
	return nil
}
