package components

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/internal/engine/tools"
)

func TestEscStopsAfterCurrentAction(t *testing.T) {
	cancelled := false
	page := ScriptPage{
		Model:   viewport.New(),
		Running: true,
		cancel: func() {
			cancelled = true
		},
		sudo: tools.NewSudoSession(),
	}

	updated, _ := page.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	stopping, ok := updated.(ScriptPage)
	if !ok {
		t.Fatalf("Update() returned %T, want ScriptPage", updated)
	}
	if !stopping.Running || !stopping.stopping {
		t.Fatal("Esc should keep the page running until the current action completes")
	}
	if cancelled {
		t.Fatal("Esc should not cancel the current action")
	}
	if got := stopping.Model.GetContent(); !strings.Contains(got, "Stopping after the current action") {
		t.Fatalf("stopping status = %q, want a message that the current action will finish first", got)
	}

	updated, _ = stopping.Update(bashOutputMsg{})
	preview, ok := updated.(ScriptPage)
	if !ok {
		t.Fatalf("Update() returned %T, want ScriptPage", updated)
	}
	if preview.Running || preview.stopping {
		t.Fatal("the page should return to preview after the current action completes")
	}
	if !cancelled {
		t.Fatal("the completed action context should be cleaned up")
	}
}
