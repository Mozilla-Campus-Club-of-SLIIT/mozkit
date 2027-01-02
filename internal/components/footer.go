package components

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/internal/assets"
)

type Screen int

const (
	ScreenScripts Screen = iota
	ScreenFinder
	ScreenPreview
	ScreenExecuting
)

func footerBindings(screen Screen) [][2]string {
	switch screen {
	case ScreenFinder:
		return [][2]string{
			{"↑/k", "up"},
			{"↓/j", "down"},
			{"enter", "preview"},
			{"esc", "back"},
			{"ctrl+c", "exit"},
		}
	case ScreenPreview:
		return [][2]string{
			{"↑/k", "up"},
			{"↓/j", "down"},
			{"enter", "execute"},
			{"ctrl+o", "overview"},
			{"esc", "back"},
			{"ctrl+c", "exit"},
		}
	case ScreenExecuting:
		return [][2]string{
			{"↑/k", "up"},
			{"↓/j", "down"},
			{"esc", "stop after current"},
			{"ctrl+c", "force quit"},
		}
	default:
		return [][2]string{
			{"↑/k", "up"},
			{"↓/j", "down"},
			{"enter", "preview"},
			{"+", "custom script"},
			{"ctrl+c", "exit"},
		}
	}
}

func Footer(screen Screen) string {
	var parts []string

	keyStyle := lipgloss.NewStyle().Foreground(assets.ColorMuted).Bold(true)
	actionStyle := lipgloss.NewStyle().Foreground(assets.ColorMuted)

	for _, binding := range footerBindings(screen) {
		keycap := keyStyle.Render(binding[0])
		action := actionStyle.Render(": " + binding[1])
		parts = append(parts, keycap+action)
	}
	return strings.Join(parts, "  ")
}
