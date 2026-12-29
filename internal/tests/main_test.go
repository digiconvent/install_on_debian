package install_on_debian_test

import (
	"os"
	"slices"
	"testing"

	"github.com/digiconvent/install_on_debian/internal/tests/helpers"
)

func TestMain(m *testing.M) {
	if slices.Contains(os.Args[1:], "--mode=serve") {
		helpers.ServeUntilStopped()
	}
	os.Exit(m.Run())
}
