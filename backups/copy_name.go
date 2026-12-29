package backups

import (
	"path/filepath"
	"strconv"
)

func copyName(index int, path string) string {
	return strconv.Itoa(index) + "-" + filepath.Base(path)
}
