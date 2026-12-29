package user

import "os/user"

func Exists(name string) bool {
	_, err := user.Lookup(name)
	return err == nil
}
