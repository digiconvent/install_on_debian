package helpers

import (
	"os"
	"os/user"
	"strconv"
	"syscall"
	"testing"
)

func ExpectOwnedBy(t *testing.T, name string, paths ...string) {
	t.Helper()
	account, err := user.Lookup(name)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			t.Error(err)
			continue
		}
		if owner := info.Sys().(*syscall.Stat_t).Uid; strconv.Itoa(int(owner)) != account.Uid {
			t.Errorf("expected %s to belong to %s, it belongs to uid %d", path, name, owner)
		}
	}
}
