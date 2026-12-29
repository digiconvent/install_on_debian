package files

import (
	"io/fs"
	"path/filepath"
)

func SizeOf(paths ...string) (uint64, error) {
	var total uint64
	for _, root := range paths {
		err := filepath.WalkDir(root, func(_ string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			total += uint64(info.Size())
			return nil
		})
		if err != nil {
			return 0, err
		}
	}
	return total, nil
}
