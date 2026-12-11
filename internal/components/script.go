package components

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/internal/assets"
	"github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/internal/engine"
	"github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/internal/engine/sudo"
)

var (
	descStyle = lipgloss.NewStyle().Foreground(assets.ColorAccent).Bold(true)
	cmdStyle  = lipgloss.NewStyle().Foreground(assets.ColorForeground)
	outStyle  = lipgloss.NewStyle().Foreground(assets.ColorMuted)
	errStyle  = lipgloss.NewStyle().Foreground(assets.ColorAccent)
)

type bashOutputMsg struct {
	Index  int
	Output string
	Err    error
}

type sudoNeededMsg struct {
	Index int
}

type sudoAuthMsg struct {
	Err error
}

type ScriptPage struct {
	Model       viewport.Model
	Script      engine.Script
	EnterCount  int
	Confirmed   bool
	Running     bool
	Executed    bool
	actionIndex int
	outputBuf   string
	width       int
	height      int

	sudo      *sudo.Session
	prompting bool
	verifying bool
	pwInput   textinput.Model
	pwErr     string
}

func (p ScriptPage) SetSize(width, height int) Page {
	p.width = width
	p.height = height
	p.Model.SetWidth(width)
	p.Model.SetHeight(height)
	return p
}

func (p ScriptPage) Prompting() bool {
	return p.prompting
}

func (p ScriptPage) Update(msg tea.Msg) (Page, tea.Cmd) {
	var cmd tea.Cmd

	if p.prompting {
		return p.updatePrompt(msg)
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		k := msg.String()
		if (p.Running || p.Executed) && (k == "q" || k == "esc") {
			return p, nil
		}
		if !p.Confirmed && !p.Running {
			if k == "enter" {
				p.EnterCount++
				if p.EnterCount >= 3 {
					p.Confirmed = true
				}
			}
		}

	case sudoNeededMsg:
		p.actionIndex = msg.Index
		p.prompting = true
		p.pwErr = ""
		p.pwInput.Reset()
		return p, p.pwInput.Focus()

	case bashOutputMsg:
		p.appendResult(msg.Index, msg.Output, msg.Err)

		next := msg.Index + 1
		if next < len(p.Script.Actions) {
			p.actionIndex = next
			return p, p.runAction(next)
		}
		p.Executed = true
		p.Running = false
	}

	if p.Confirmed && !p.Running && !p.Executed {
		p.Running = true
		p.actionIndex = 0
		p.Model.LeftGutterFunc = func(info viewport.GutterContext) string {
			if info.Soft {
				return "     │ "
			}
			if info.Index >= info.TotalLines {
				return "   ~ │ "
			}
			return fmt.Sprintf("%4d │ ", info.Index+1)
		}
		return p, p.runAction(0)
	}

	p.Model, cmd = p.Model.Update(msg)
	return p, cmd
}

func (p ScriptPage) updatePrompt(msg tea.Msg) (Page, tea.Cmd) {
	switch msg := msg.(type) {
	case sudoAuthMsg:
		p.verifying = false
		if msg.Err != nil {
			p.pwErr = msg.Err.Error()
			return p, nil
		}
		p.prompting = false
		p.pwErr = ""
		p.pwInput.Blur()
		return p, p.runAction(p.actionIndex)

	case tea.KeyPressMsg:
		if p.verifying {
			return p, nil
		}
		switch msg.String() {
		case "esc":
			p.prompting = false
			p.pwInput.Reset()
			p.pwInput.Blur()
			p.appendResult(p.actionIndex, "", errors.New("cancelled: no sudo password given, script stopped"))
			p.Executed = true
			p.Running = false
			return p, nil
		case "enter":
			password := p.pwInput.Value()
			p.pwInput.Reset()
			p.pwErr = ""
			p.verifying = true
			session := p.sudo
			return p, func() tea.Msg {
				return sudoAuthMsg{Err: session.Authenticate(password)}
			}
		}
	}

	var cmd tea.Cmd
	p.pwInput, cmd = p.pwInput.Update(msg)
	return p, cmd
}

func (p *ScriptPage) appendResult(index int, output string, err error) {
	action := p.Script.Actions[index]
	p.outputBuf += descStyle.Render("# "+action.Description) + "\n"
	prompt := "$ "
	if action.NeedsPrivilege() {
		prompt = "# sudo "
	}
	p.outputBuf += cmdStyle.Render(prompt+strings.Join(action.Arguments, " ")) + "\n"
	if err != nil {
		p.outputBuf += errStyle.Render(fmt.Sprintf("(error: %v)", err)) + "\n"
	}
	if len(output) > 0 {
		p.outputBuf += outStyle.Render(output)
		if output[len(output)-1] != '\n' {
			p.outputBuf += "\n"
		}
	}
	if index < len(p.Script.Actions)-1 {
		p.outputBuf += "\n"
	}

	p.Model.SetContent(p.outputBuf)
}

func (p ScriptPage) runAction(index int) tea.Cmd {
	action := p.Script.Actions[index]
	session := p.sudo
	return func() tea.Msg {
		line := strings.Join(action.Arguments, " ")

		var cmd *exec.Cmd
		if action.NeedsPrivilege() {
			var err error
			cmd, err = session.Command("bash", "-c", line)
			if errors.Is(err, sudo.ErrPasswordRequired) {
				return sudoNeededMsg{Index: index}
			}
			if err != nil {
				return bashOutputMsg{Index: index, Err: err}
			}
		} else {
			cmd = exec.Command("bash", "-c", line)
		}

		output, err := cmd.CombinedOutput()
		return bashOutputMsg{
			Index:  index,
			Output: string(output),
			Err:    err,
		}
	}
}

func (p ScriptPage) View() string {
	if p.prompting {
		return p.promptView()
	}

	if p.Running || p.Executed {
		return p.Model.View()
	}

	var content string

	if p.Confirmed {
		content = "running..."
	} else {
		content = lipgloss.NewStyle().Foreground(assets.ColorForeground).Bold(true).Render(
			"Hey! This script is going to run the following actions. Do you want to continue?\nKeep in mind that there is no undo, and it cannot be stopped in the middle.",
		)

		content += "\n\n"

		content += lipgloss.NewStyle().Foreground(assets.ColorAccent).Bold(true).Render(
			fmt.Sprintf("Press ENTER 3 times to continue (%d/3) | Press ESC to go back", p.EnterCount),
		)

		content += "\n\n"

		content += "Actions:\n"
		for i, action := range p.Script.Actions {
			content += fmt.Sprintf("\t%d. %s\n", i+1, action.Description)
		}
	}

	p.Model.SetContent(content)
	return p.Model.View()
}

func (p ScriptPage) promptView() string {
	title := lipgloss.NewStyle().Foreground(assets.ColorForeground).Bold(true).Render("Root access needed")
	reason := lipgloss.NewStyle().Foreground(assets.ColorMuted).Render(
		fmt.Sprintf("%q needs elevated rights.\nEnter your sudo password. It is kept in memory for this run only.",
			p.Script.Actions[p.actionIndex].Description),
	)

	status := lipgloss.NewStyle().Foreground(assets.ColorMuted).Render("ENTER to confirm | ESC to cancel the script")
	if p.verifying {
		status = lipgloss.NewStyle().Foreground(assets.ColorMuted).Render("checking...")
	} else if p.pwErr != "" {
		status = errStyle.Bold(true).Render(p.pwErr)
	}

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(assets.ColorAccent).
		Padding(1, 2).
		Width(min(64, p.width)).
		Render(lipgloss.JoinVertical(lipgloss.Left, title, "", reason, "", p.pwInput.View(), "", status))

	return lipgloss.Place(p.width, p.height, lipgloss.Center, lipgloss.Center, box)
}

func NewScript(target string, fromDisk bool, width, height int, session *sudo.Session) (ScriptPage, error) {
	var script engine.Script
	if fromDisk {
		s, err := engine.LoadScriptFromDisk(target)
		if err != nil {
			return ScriptPage{}, err
		}
		script = s
	} else {
		script = engine.LoadScript(target)
	}

	vp := viewport.New(viewport.WithWidth(width), viewport.WithHeight(height))

	pw := textinput.New()
	pw.Prompt = "> "
	pw.Placeholder = "password"
	pw.EchoMode = textinput.EchoPassword
	pw.EchoCharacter = '•'

	return ScriptPage{
		Model:      vp,
		Script:     script,
		EnterCount: -1,
		Confirmed:  false,
		width:      width,
		height:     height,
		sudo:       session,
		pwInput:    pw,
	}, nil
}
