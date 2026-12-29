package files

import (
	"io"
	"os"
	"path/filepath"
)

func CopyFile(source, target string) error {
	info, err := os.Stat(source)
	if err != nil {
		return err
	}
	from, err := os.Open(source)
	if err != nil {
		return err
	}
	defer from.Close()
	to, err := os.CreateTemp(filepath.Dir(target), "."+filepath.Base(target)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(to.Name())
	if _, err := io.Copy(to, from); err != nil {
		to.Close()
		return err
	}
	if err := to.Sync(); err != nil {
		to.Close()
		return err
	}
	if err := to.Close(); err != nil {
		return err
	}
	if err := os.Chmod(to.Name(), info.Mode().Perm()); err != nil {
		return err
	}
	if err := MatchOwner(to.Name(), info); err != nil {
		return err
	}
	return os.Rename(to.Name(), target)
}
