package user

import "path"

func Home(name string) string {
	return path.Join("/home", name)
}
