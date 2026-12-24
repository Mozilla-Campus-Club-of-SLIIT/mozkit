package tools

import "fmt"

type Argument struct {
	Name   string
	IsPath bool
}

type Tool struct {
	Arguments []Argument
	MinArgs   int
	MaxArgs   int

	SupportSudo bool

	Validate func(args []string) error

	Run func(args []string, sudo *SudoSession) (string, error)
}

var registry = map[string]Tool{
	"bash": bashTool,
}

func Lookup(name string) (Tool, bool) {
	tool, found := registry[name]
	return tool, found
}

func Validate(name string, args []string, sudo bool) error {
	tool, found := Lookup(name)

	if !found {
		return fmt.Errorf("unknown tool %q", name)
	}

	if len(args) < tool.MinArgs {
		return fmt.Errorf(
			"tool %q expects at most %d arguments, got %d", name, tool.MaxArgs, len(args),
		)
	}

	if tool.MaxArgs >= 0 && len(args) > tool.MaxArgs {
		return fmt.Errorf(
			"tool %q expects at most %d arguments, got %d", name, tool.MaxArgs, len(args),
		)
	}

	if sudo && !tool.SupportSudo {
		return fmt.Errorf(
			"tool %q does not support sudo", name,
		)
	}

	if tool.Validate != nil {
		if err := tool.Validate(args); err != nil {
			return fmt.Errorf("tool %q: %w", name, err)
		}
	}

	return nil
}

func Run(name string, args []string, sudo *SudoSession) (string, error) {
	if err := Validate(name, args, sudo != nil); err != nil {
		return "", err
	}

	tool, _ := Lookup(name)

	return tool.Run(args, sudo)
}
