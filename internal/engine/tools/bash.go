package tools

import (
	"fmt"
	"os/exec"
	"strings"
)

var bashTool = Tool{
	Arguments: []Argument{
		{Name: "command and shell arguments"},
	},
	MinArgs:     1,
	MaxArgs:     -1,
	SupportSudo: true,

	Validate: func(args []string) error {
		if strings.TrimSpace(strings.Join(args, "")) == "" {
			return fmt.Errorf("command cannot be empty")
		}

		return nil
	},

	Run: RunBash,
}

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
