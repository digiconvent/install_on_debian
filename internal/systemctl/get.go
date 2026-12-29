package systemctl

import (
	"errors"
	"os/exec"
)

func Get(name string) (*Unit, error) {
	if _, err := exec.LookPath("systemctl"); err != nil {
		return nil, errors.New("systemctl is not installed")
	}
	return &Unit{name: name}, nil
}
