package backups

import (
	"errors"
	"io/fs"
	"os"
)

func (f Folder) Delete() error {
	deleting := f.location + ".deleting"
	if err := os.RemoveAll(deleting); err != nil {
		return err
	}
	if err := os.Rename(f.location, deleting); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.RemoveAll(f.location + ".partial"); err != nil {
		return err
	}
	return os.RemoveAll(deleting)
}
