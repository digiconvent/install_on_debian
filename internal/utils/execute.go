package utils

import (
	"fmt"
	"os/exec"
	"strings"
)

func Execute(command string, args ...string) (string, error) {
	output, err := exec.Command("sudo", append([]string{command}, args...)...).CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf("%s %s: %w: %s", command, strings.Join(args, " "), err, strings.TrimSpace(string(output)))
	}
	return string(output), nil
}
