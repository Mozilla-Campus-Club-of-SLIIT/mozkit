package tools

import (
	"context"
	"os/exec"
	"strings"
)

func RunBash(ctx context.Context, args []string, sudo *SudoSession) (string, error) {
	script := strings.Join(args, " ")

	var cmd *exec.Cmd
	if sudo != nil {
		c, err := sudo.CommandContext(ctx, "bash", "-c", script)
		if err != nil {
			return "", err
		}
		cmd = c
	} else {
		cmd = exec.CommandContext(ctx, "bash", "-c", script)
	}

	output, err := cmd.CombinedOutput()
	return string(output), err
}
