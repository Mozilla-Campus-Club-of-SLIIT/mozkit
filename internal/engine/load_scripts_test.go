package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScriptList(t *testing.T) {
	items := ScriptList()

	if len(items) == 0 {
		t.Fatalf("expected at least one script, got 0")
	}

	t.Logf("Found %d scripts:", len(items))
	for i, item := range items {
		t.Logf("%d. %s (%s)", i+1, item.TitleStr, item.Target)
		if item.TitleStr == "" {
			t.Errorf("item %d has empty title", i)
		}
		if item.DescStr == "" {
			t.Errorf("item %d has empty description", i)
		}
		if item.Target == "" {
			t.Errorf("item %d has empty target", i)
		}
	}

	// Verify sorting by title
	for i := 1; i < len(items); i++ {
		prev := items[i-1].TitleStr
		curr := items[i].TitleStr
		if prev > curr {
			t.Errorf("items are not sorted by title: '%s' comes before '%s'", prev, curr)
		}
	}
}

func TestDiscoverScripts(t *testing.T) {
	paths, err := DiscoverScripts()
	if err != nil {
		t.Fatalf("discover failed: %v", err)
	}
	t.Logf("found %d toml files", len(paths))
	for _, p := range paths {
		t.Logf("  %s", p)
	}
}

func TestParseScriptValidActions(t *testing.T) {
	raw := []byte(`
title = "Test script"
description = "Test valid actions"

[[action]]
description = "Print hello"
tool = "bash"
arguments = ["echo", "hello"]

[[action]]
description = "Print goodbye"
tool = "bash"
arguments = ["echo", "goodbye"]
`)

	script, err := parseScript(raw, "test.toml")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(script.Actions) != 2 {
		t.Errorf("expected 2 actions, got %d", len(script.Actions))
	}
}

func TestParseScriptRejectsUnknownTool(t *testing.T) {
	raw := []byte(`
title = "Invalid script"
description = "Test unknown tool validation"

[[action]]
description = "Valid first action"
tool = "bash"
arguments = ["echo", "hello"]

[[action]]
description = "Invalid second action"
tool = "nonexistent"
arguments = ["hello"]
`)

	_, err := parseScript(raw, "invalid.toml")

	if err == nil {
		t.Fatal("expected an unknown tool error")
	}

	if !strings.Contains(err.Error(), "unknown tool") {
		t.Errorf("unexpected error: %v", err)
	}

	if !strings.Contains(err.Error(), "action 2") {
		t.Errorf("error should identify the invalid action: %v", err)
	}
}

func TestParseScriptRejectsMissingArguments(t *testing.T) {
	raw := []byte(`
title = "Invalid script"
description = "Test argument validation"

[[action]]
description = "Missing command"
tool = "bash"
arguments = []
`)

	_, err := parseScript(raw, "invalid.toml")

	if err == nil {
		t.Fatal("expected an argument validation error")
	}
}

func TestParseScriptDoesNotExecuteActions(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "executed.txt")

	raw := []byte(`
title = "Validation test"
description = "Ensure parsing does not execute actions"

[[action]]
description = "Create marker file"
tool = "bash"
arguments = ["touch -- \"$MOZKIT_TEST_MARKER\""]

[[action]]
description = "Invalid action"
tool = "nonexistent"
arguments = ["hello"]
`)

	t.Setenv("MOZKIT_TEST_MARKER", marker)

	_, err := parseScript(raw, "validation.toml")

	if err == nil {
		t.Fatal("expected script validation to fail")
	}

	_, err = os.Stat(marker)

	if !os.IsNotExist(err) {
		t.Fatalf("expected marker file not to exist, got: %v", err)
	}
}

func TestLoadScriptFromDiskRejectsUnknownTool(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.toml")

	raw := []byte(`
title = "Invalid script"
description = "Test disk script validation"

[[action]]
description = "Unknown tool"
tool = "nonexistent"
arguments = ["hello"]
`)

	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}

	_, err := LoadScriptFromDisk(path)

	if err == nil {
		t.Fatal("expected script validation error")
	}

	if !strings.Contains(err.Error(), "unknown tool") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestLoadScriptMissingFile(t *testing.T) {
	_, err := LoadScript("nonexistent-script.toml")

	if err == nil {
		t.Fatal("expected embedded script loading error")
	}
}
