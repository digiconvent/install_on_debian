package status_test

import (
	"testing"

	"github.com/digiconvent/install_on_debian/internal/systemctl/status"
)

func TestParse_ReadsTheFieldsOfSystemctlShow(t *testing.T) {
	output := "Type=simple\nMainPID=4242\nActiveState=active\nSubState=running\nLoadState=loaded\nUnitFileState=disabled\nResult=success\nDescription=a=b\n"
	expected := status.Status{
		ActiveState:   status.Active,
		SubState:      status.Running,
		LoadState:     "loaded",
		UnitFileState: "disabled",
		Result:        "success",
		MainPid:       4242,
	}
	if got := status.Parse(output); got != expected {
		t.Errorf("expected %+v, got %+v", expected, got)
	}
}

func TestParse_LeavesMissingFieldsEmpty(t *testing.T) {
	if got := status.Parse("LoadState=not-found\n"); got != (status.Status{LoadState: "not-found"}) {
		t.Errorf("expected only the load state, got %+v", got)
	}
}
