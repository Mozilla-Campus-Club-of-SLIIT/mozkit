package tools

import (
	"context"
	"fmt"
)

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

	Run func(ctx context.Context, args []string, sudo *SudoSession) (string, error)
}

var registry = map[string]Tool{
	"bash": bashTool,
}

func Lookup(name string) (Tool, bool) {
	tool, found := registry[name]
	return tool, found
}

func prepare(name string, args []string, sudo bool) (Tool, []string, error) {
	tool, found := Lookup(name)

	if !found {
		return Tool{}, nil, fmt.Errorf("unknown tool %q", name)
	}

	if tool.Run == nil {
		return Tool{}, nil, fmt.Errorf("tool %q has no execution function", name)
	}

	if len(args) < tool.MinArgs {
		return Tool{}, nil, fmt.Errorf("tool %q expects at least %d arguments, got %d", name, tool.MinArgs, len(args))
	}

	if tool.MaxArgs >= 0 && len(args) > tool.MaxArgs {
		return Tool{}, nil, fmt.Errorf("tool %q expects at most %d arguments, got %d", name, tool.MaxArgs, len(args))
	}

	if sudo && !tool.SupportSudo {
		return Tool{}, nil, fmt.Errorf("tool %q does not support sudo", name)
	}

	// Copy the arguments so that the original script arguments are not modified.
	prepared := make([]string, len(args))
	copy(prepared, args)

	// Expand arguments declared as filesystem paths.
	for i, argument := range tool.Arguments {
		if i >= len(prepared) {
			break
		}

		if !argument.IsPath {
			continue
		}

		if prepared[i] == "" {
			return Tool{}, nil, fmt.Errorf("tool %q: argument %q cannot be empty", name, argument.Name)
		}

		expanded, err := ExpandHome(prepared[i])
		if err != nil {
			return Tool{}, nil, fmt.Errorf("tool %q: cannot expand argument %q: %w", name, argument.Name, err)
		}

		prepared[i] = expanded
	}

	// Run any additional tool-specific validation.
	if tool.Validate != nil {
		if err := tool.Validate(prepared); err != nil {
			return Tool{}, nil, fmt.Errorf(
				"tool %q: %w", name, err,
			)
		}
	}

	return tool, prepared, nil
}

func Validate(name string, args []string, sudo bool) error {
	_, _, err := prepare(name, args, sudo)
	return err
}

func Run(ctx context.Context, name string, args []string, sudo *SudoSession) (string, error) {
	tool, prepared, err := prepare(name, args, sudo != nil)
	if err != nil {
		return "", err
	}

	return tool.Run(ctx, prepared, sudo)
}
