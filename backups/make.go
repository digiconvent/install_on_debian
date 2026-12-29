package backups

import (
	"os"
	"path/filepath"

	"github.com/digiconvent/install_on_debian/backups/internal/files"
)

func (f Folder) Make() error {
	partial := f.location + ".partial"
	if err := os.RemoveAll(partial); err != nil {
		return err
	}
	if err := os.Mkdir(partial, 0o700); err != nil {
		return err
	}
	for index, path := range f.paths {
		if err := files.CopyTree(path, filepath.Join(partial, copyName(index, path))); err != nil {
			return err
		}
	}
	return os.Rename(partial, f.location)
}
