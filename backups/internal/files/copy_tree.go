package files

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func CopyTree(source, target string) error {
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		destination := filepath.Join(target, relative)
		info, err := entry.Info()
		if err != nil {
			return err
		}
		switch {
		case entry.IsDir():
			if err := os.Mkdir(destination, info.Mode().Perm()); err != nil {
				return err
			}
			return MatchOwner(destination, info)
		case entry.Type().IsRegular():
			return CopyFile(path, destination)
		case entry.Type()&fs.ModeSymlink != 0:
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			if err := os.Symlink(link, destination); err != nil {
				return err
			}
			return MatchOwner(destination, info)
		}
		return fmt.Errorf("cannot copy %s: not a file, folder or link", path)
	})
}
