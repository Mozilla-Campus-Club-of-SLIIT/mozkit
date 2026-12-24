package tools

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLookup(t *testing.T) {
	tool, found := Lookup("bash")

	if !found {
		t.Fatal("expected bash tool to be registered")
	}

	if tool.Run == nil {
		t.Fatal("expected bash tool to have a Run Function")
	}

	_, found = Lookup("nonexistent")

	if found {
		t.Fatal("unexpected tool found in registry")
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		tool    string
		args    []string
		sudo    bool
		wantErr bool
	}{
		{
			name: "valid bash command",
			tool: "bash",
			args: []string{"echo", "hello"},
		},
		{
			name: "valid bash command with sudo",
			tool: "bash",
			args: []string{"echo", "hello"},
			sudo: true,
		},
		{
			name:    "unknown tool",
			tool:    "nonexistent",
			args:    []string{"hello"},
			wantErr: true,
		},
		{
			name:    "missing tool name",
			tool:    "",
			args:    []string{"hello"},
			wantErr: true,
		},
		{
			name:    "missing arguments",
			tool:    "bash",
			args:    []string{},
			wantErr: true,
		},
		{
			name:    "empty command",
			tool:    "bash",
			args:    []string{"   "},
			wantErr: true,
		},
		{
			name: "multiple bash arguments",
			tool: "bash",
			args: []string{"echo", "one", "two", "three"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.tool, tt.args, tt.sudo)

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}

		})
	}
}

func TestRunBashThroughRegistry(t *testing.T) {
	output, err := Run(
		"bash", []string{"echo", "Hello Mozkit!"}, nil,
	)

	if err != nil {
		t.Fatalf("unexpected execution error: %v", err)
	}

	if strings.TrimSpace(output) != "Hello Mozkit!" {
		t.Errorf("unexpected output: %q", output)
	}
}

func TestRunUnknownTool(t *testing.T) {
	_, err := Run(
		"nonexistent", []string{"echo", "hello"}, nil,
	)

	if err == nil {
		t.Fatal("expected an unknown tool error")
	}
}

func TestRunCustomTool(t *testing.T) {
	called := false

	registry["test-tool"] = Tool{
		Arguments: []Argument{
			{Name: "message"},
		},

		MinArgs:     1,
		MaxArgs:     1,
		SupportSudo: false,

		Run: func(args []string, _ *SudoSession) (string, error) {
			called = true
			return args[0], nil
		},
	}

	t.Cleanup(func() {
		delete(registry, "test-tool")
	})

	output, err := Run(
		"test-tool", []string{"Hello from another tool"}, nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !called {
		t.Fatal("expected the custom tool to be executed")
	}

	if output != "Hello from another tool" {
		t.Errorf("unexpected output: %q", output)
	}
}

func TestToolRestrictions(t *testing.T) {
	registry["restricted-tool"] = Tool{
		MinArgs:     1,
		MaxArgs:     1,
		SupportSudo: false,

		Run: func(args []string, _ *SudoSession) (string, error) {
			t.Error("invalid action should not execute")
			return "", nil
		},
	}

	t.Cleanup(func() { delete(registry, "restricted-tool") })

	_, err := Run(
		"restricted-tool", []string{"one", "two"}, nil,
	)

	if err == nil {
		t.Error("expected too many arguments error")
	}

	err = Validate(
		"restricted-tool", []string{"one"}, true,
	)

	if err == nil {
		t.Error("expected unsupported sudo error")
	}
}

func TestRunExpandsPathArguments(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	registry["path-test-tool"] = Tool{
		Arguments: []Argument{
			{Name: "path", IsPath: true},
			{Name: "content", IsPath: false},
		},

		MinArgs:     2,
		MaxArgs:     2,
		SupportSudo: false,

		Run: func(args []string, _ *SudoSession) (string, error) {
			expectedPath := filepath.Join(home, "notes.txt")

			if args[0] != expectedPath {
				t.Errorf("path = %q, want %q", args[0], expectedPath)
			}

			if args[1] != "~/hello" {
				t.Errorf("content was unexpectedly modified: %q", args[1])
			}

			return args[0], nil
		},
	}

	t.Cleanup(func() {
		delete(registry, "path-test-tool")
	})

	args := []string{"~/notes.txt", "~/hello"}

	_, err := Run("path-test-tool", args, nil)

	if err != nil {
		t.Fatal(err)
	}

	if args[0] != "~/notes.txt" {
		t.Errorf("original arguments were modified: %v", args)
	}
}

func TestValidateDoesNotExecuteTool(t *testing.T) {
	called := false

	registry["validation-test-tool"] = Tool{
		MinArgs: 1,
		MaxArgs: 1,

		Run: func(args []string, _ *SudoSession) (string, error) {
			called = true
			return "", nil
		},
	}

	t.Cleanup(func() {
		delete(registry, "validation-test-tool")
	})

	err := Validate("validation-test-tool", []string{"hello"}, false)

	if err != nil {
		t.Fatal(err)
	}

	if called {
		t.Fatal("Validate must not execute the tool")
	}
}
