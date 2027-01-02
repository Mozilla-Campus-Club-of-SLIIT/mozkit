package internal

import (
	"fmt"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/internal/assets"
	"github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/internal/components"
	"github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/internal/engine"
)

type Model struct {
	width   int
	height  int
	content components.Page
	stack   []engine.Item
	err     error
}

func NewModel() *Model {
	engineItems := engine.ScriptList()
	listItems := make([]list.Item, len(engineItems))
	for i, it := range engineItems {
		listItems[i] = it
	}
	menu := components.NewList(listItems, 0, 0)

	return &Model{
		content: components.ListPage{Model: menu},
	}
}

func (m *Model) Init() tea.Cmd {
	return tea.RequestBackgroundColor
}

func (m *Model) goHome() components.ListPage {
	homeItems := engine.ScriptList()
	listItems := make([]list.Item, len(homeItems))
	for i, it := range homeItems {
		listItems[i] = it
	}
	menu := components.NewList(listItems, 0, 0)
	return components.ListPage{Model: menu}
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		assets.SetBackground(msg.Color)
		assets.SetDarkBackground(msg.IsDark())

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyPressMsg:
		if m.err != nil {
			m.err = nil
		}

		switch msg.String() {
		case "ctrl+c":
			if page, ok := m.content.(components.ScriptPage); ok {
				page.StopExecution()
			}
			return m, tea.Quit
		case "+":
			if page, ok := m.content.(components.ListPage); ok {
				if page.Model.FilterState() == list.Filtering {
					break
				}
				finder, err := components.NewFinder(m.width, m.height)
				if err != nil {
					m.err = err
					break
				}
				m.content = finder
				return m, nil
			}

		case "enter":
			var item engine.Item
			var ok bool

			switch page := m.content.(type) {
			case components.ListPage:
				item, ok = page.Model.SelectedItem().(engine.Item)
			case components.FinderPage:
				item, ok = page.Model.SelectedItem().(engine.Item)
			}

			if ok {
				script, err := components.NewScript(item.Target, item.FromDisk, m.width, m.height)
				if err != nil {
					m.err = err
					m.content = m.goHome()
				} else {
					m.stack = append(m.stack, item)
					m.content = script
				}
			}

		case "esc":
			if page, ok := m.content.(components.ListPage); ok {
				if page.Model.FilterState() == list.Filtering {
					break
				}
				return m, nil
			} else if page, ok := m.content.(components.FinderPage); ok {
				if page.Model.FilterState() == list.Filtering {
					break
				}
				m.content = m.goHome()
			} else if page, ok := m.content.(components.ScriptPage); ok {
				if page.Prompting() || page.Running || page.Executed {
					break
				}
				if len(m.stack) > 0 {
					m.stack = m.stack[:len(m.stack)-1]
				}
				m.content = m.goHome()
			}
		}

	}
	var cmd tea.Cmd
	m.content, cmd = m.content.Update(msg)
	return m, cmd
}

func (m *Model) View() tea.View {
	content := sizeCheck(m.width, m.height, func() string {

		screen := m.currentScreen()
		var location []string
		for _, item := range m.stack {
			location = append(location, item.TitleStr)
		}
		if screen == components.ScreenExecuting {
			location = append(location, "exec")
		}
		header := components.Header(m.width, location...)
		footer := components.Footer(screen)

		var banner string
		if m.err != nil {
			banner = lipgloss.NewStyle().Foreground(assets.ColorAccent).Bold(true).Render(m.err.Error())
		}

		// m.height (total)
		// - 2 for the outer Padding(1) on top and bottom
		// - Height of Header
		// - Height of Footer
		// - 2 for the two "" strings we are adding to the layout!
		spaceBetweenUs := m.height - 4 - lipgloss.Height(header) - lipgloss.Height(footer)

		var content string
		if m.err != nil {
			// - 2 more for the "" strings surrounding the banner
			spaceBetweenUs -= 2 + lipgloss.Height(banner)

			m.content = m.content.SetSize(m.width, spaceBetweenUs)

			content = lipgloss.JoinVertical(
				lipgloss.Left,
				header,
				"",
				banner,
				"",
				m.content.View(),
				"",
				footer,
			)
		} else {
			m.content = m.content.SetSize(m.width, spaceBetweenUs)

			content = lipgloss.JoinVertical(
				lipgloss.Left,
				header,
				"",
				m.content.View(),
				"",
				footer,
			)
		}

		return lipgloss.NewStyle().
			Padding(1).
			Width(m.width).
			Height(m.height).
			Background(assets.ColorBackground).
			Render(content)
	})

	view := tea.NewView(content)
	view.AltScreen = true
	return view
}

func (m *Model) currentScreen() components.Screen {
	switch page := m.content.(type) {
	case components.FinderPage:
		return components.ScreenFinder
	case components.ScriptPage:
		if page.Running || page.Executed {
			return components.ScreenExecuting
		}
		return components.ScreenPreview
	default:
		return components.ScreenScripts
	}
}

func sizeCheck(width, height int, content func() string) string {
	const minWidth = 101
	const minHeight = 21

	if width <= minWidth-1 || height <= minHeight-1 {

		title := lipgloss.NewStyle().Foreground(assets.ColorForeground).Bold(true).Render("I needs a little more room to stretch my legs!")

		stats := lipgloss.NewStyle().Foreground(assets.ColorMuted).Align(lipgloss.Center).Render(
			fmt.Sprintf("What you gave me: %dx%d\nWhat I need(at least): %dx%d", width, height, minWidth, minHeight),
		)

		instruction := lipgloss.NewStyle().Foreground(assets.ColorAccent).Bold(true).Render("Could you please resize your terminal or decrease your font size?")

		contentBox := lipgloss.JoinVertical(
			lipgloss.Center,
			title,
			"",
			stats,
			"",
			instruction,
		)

		return lipgloss.NewStyle().
			Width(width).
			Height(height).
			Align(lipgloss.Center, lipgloss.Center).
			Render(contentBox)

	}

	return content()
}
