package tools

import "testing"

func TestLookup(t *testing.T) {
	tool, found := Lookup("bash")

	if !found {
		t.Fatal("expected bash tool to be registered")
	}

	if tool.Run == nil {
		t.Fatal("expected bash tool to have a Run Function")
	}

}
