package backups

import "os"

func (f Folder) Exist() bool {
	_, err := os.Stat(f.location)
	return err == nil
}
