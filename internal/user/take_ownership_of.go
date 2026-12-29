package user

import (
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
)

func (a *Account) TakeOwnershipOf(path string) error {
	account, err := user.Lookup(a.name)
	if err != nil {
		return err
	}
	uid, err := strconv.Atoi(account.Uid)
	if err != nil {
		return err
	}
	gid, err := strconv.Atoi(account.Gid)
	if err != nil {
		return err
	}
	return filepath.WalkDir(path, func(entry string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		return os.Lchown(entry, uid, gid)
	})
}
