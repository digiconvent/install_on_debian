package helpers

import (
	"testing"
	"time"

	"github.com/digiconvent/install_on_debian"
	"github.com/digiconvent/install_on_debian/internal/utils"
)

func WaitUntilRunning(t *testing.T, name string, installer install_on_debian.Installer) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		running, err := installer.IsRunning()
		if err != nil {
			t.Fatal(err)
		}
		if running {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	journal, _ := utils.Execute("journalctl", "-u", name, "--no-pager", "-n", "20")
	t.Fatalf("expected %s to be running within 10 seconds, its journal:\n%s", name, journal)
}
