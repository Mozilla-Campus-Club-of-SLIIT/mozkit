package tools

import (
	"os/exec"
	"strings"
)

func RunBash(args []string, sudo *SudoSession) (string, error) {
	script := strings.Join(args, " ")

	var cmd *exec.Cmd
	if sudo != nil {
		c, err := sudo.Command("bash", "-c", script)
		if err != nil {
			return "", err
		}
		cmd = c
	} else {
		cmd = exec.Command("bash", "-c", script)
	}

	output, err := cmd.CombinedOutput()
	return string(output), err
}
