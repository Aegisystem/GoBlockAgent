package utils

import (
	"os/exec"
)

func ExecWindows(cmd string) (string, error) {
	out, err := exec.Command("cmd", "/C", cmd).CombinedOutput()
	return string(out), err
}
