package components

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/internal/assets"
	"github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/internal/engine"
	"github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/internal/engine/tools"
)

var (
	descStyle = lipgloss.NewStyle().Foreground(assets.ColorAccent).Bold(true)
	cmdStyle  = lipgloss.NewStyle().Foreground(assets.ColorForeground)
	outStyle  = lipgloss.NewStyle().Foreground(assets.ColorMuted)
	errStyle  = lipgloss.NewStyle().Foreground(assets.ColorAccent)
)

type toolOutputMsg struct {
	Index  int
	Output string
	Err    error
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
	Overview    bool
	actionIndex int
	outputBuf   string

	sudo       *tools.SudoSession
	cancel     context.CancelFunc
	stopping   bool
	prompting  bool
	checking   bool
	pwInput    textinput.Model
	pwErr      string
	pendingIdx int
}

func (p ScriptPage) Prompting() bool {
	return p.prompting
}

func (p ScriptPage) SetSize(width, height int) Page {
	p.Model.SetWidth(width)
	p.Model.SetHeight(height)
	return p
}

func (p ScriptPage) Update(msg tea.Msg) (Page, tea.Cmd) {
	var cmd tea.Cmd

	if p.prompting {
		return p.updatePrompt(msg)
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		k := msg.String()
		if k == "esc" {
			if p.Running {
				if p.cancel == nil {
					return p.returnToPreview(), nil
				}
				p.stopping = true
				p.Model.SetContent(p.outputBuf + "\n" + errStyle.Render(
					"Stopping after the current action... (ctrl+c to force quit)",
				))
				return p, nil
			}
			if p.Executed {
				return p.returnToPreview(), nil
			}
		}
		if !p.Running && !p.Executed {
			if k == "ctrl+o" {
				p.Overview = !p.Overview
				return p, nil
			}
			if k == "enter" {
				p.EnterCount++
				if p.EnterCount >= 3 {
					p.Confirmed = true
				}
			}
		}

	case toolOutputMsg:
		if p.stopping {
			if p.cancel != nil {
				p.cancel()
				p.cancel = nil
			}
			return p.returnToPreview(), nil
		}
		if p.cancel != nil {
			p.cancel()
			p.cancel = nil
		}
		p.appendResult(msg.Index, msg.Output, msg.Err)

		next := msg.Index + 1
		if next < len(p.Script.Actions) {
			return p.startAction(next)
		}
		p.finish()
	}

	if p.Confirmed && !p.Running && !p.Executed {
		p.outputBuf = ""
		p.Model.SetContent("")
		p.Running = true
		p.Model.LeftGutterFunc = func(info viewport.GutterContext) string {
			if info.Soft {
				return "     │ "
			}
			if info.Index >= info.TotalLines {
				return "   ~ │ "
			}
			return fmt.Sprintf("%4d │ ", info.Index+1)
		}
		return p.startAction(0)
	}

	p.Model, cmd = p.Model.Update(msg)
	return p, cmd
}

func (p ScriptPage) updatePrompt(msg tea.Msg) (Page, tea.Cmd) {
	switch msg := msg.(type) {
	case sudoAuthMsg:
		if !p.prompting {
			return p, nil
		}
		p.checking = false
		if msg.Err != nil {
			p.pwErr = msg.Err.Error()
			return p, p.pwInput.Focus()
		}
		p.prompting = false
		p.pwErr = ""
		p.pwInput.Blur()
		return p.runAction(p.pendingIdx)

	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return p.returnToPreview(), nil
		case "enter":
			if p.checking {
				return p, nil
			}
			password := p.pwInput.Value()
			p.pwInput.Reset()
			if password == "" {
				p.pwErr = "password cannot be empty"
				return p, nil
			}
			p.checking = true
			p.pwErr = ""
			p.pwInput.Blur()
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

func (p ScriptPage) startAction(index int) (Page, tea.Cmd) {
	p.actionIndex = index
	if p.Script.Actions[index].Sudo {
		need, err := p.sudo.NeedsPassword()
		if err != nil {
			p.appendResult(index, "", err)
			p.finish()
			return p, nil
		}
		if need {
			p.prompting = true
			p.pendingIdx = index
			p.pwErr = ""
			p.pwInput.Reset()
			return p, p.pwInput.Focus()
		}
	}
	return p.runAction(index)
}

func (p *ScriptPage) appendResult(index int, output string, err error) {
	action := p.Script.Actions[index]
	p.outputBuf += descStyle.Render("# "+action.Description) + "\n"
	cmdLine := strings.Join(action.Arguments, " ")
	if action.Tool != "bash" {
		cmdLine = fmt.Sprintf("%s %q", action.Tool, action.Arguments)
	}
	if action.Sudo {
		cmdLine = "sudo " + cmdLine
	}
	p.outputBuf += cmdStyle.Render("$ "+cmdLine) + "\n"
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

func (p *ScriptPage) finish() {
	p.Executed = true
	p.Running = false
	p.stopping = false
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
	p.sudo.Clear()
}

func (p ScriptPage) returnToPreview() ScriptPage {
	p.Running = false
	p.Executed = false
	p.Confirmed = false
	p.EnterCount = 0
	p.actionIndex = 0
	p.stopping = false
	p.prompting = false
	p.checking = false
	p.pwErr = ""
	p.pwInput.Reset()
	p.pwInput.Blur()
	p.Model.SetContent("")
	p.sudo.Clear()
	return p
}

func (p ScriptPage) StopExecution() {
	if p.cancel != nil {
		p.cancel()
	}
	p.sudo.Clear()
}

func (p ScriptPage) runAction(index int) (Page, tea.Cmd) {
	action := p.Script.Actions[index]
	var session *tools.SudoSession
	if action.Sudo {
		session = p.sudo
	}
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	return p, func() tea.Msg {
		output, err := tools.Run(ctx, action.Tool, action.Arguments, session)
		return toolOutputMsg{
			Index:  index,
			Output: output,
			Err:    err,
		}
	}
}

func (p ScriptPage) promptView() string {
	title := lipgloss.NewStyle().Foreground(assets.ColorForeground).Bold(true).Render(
		"Administrator rights needed",
	)
	action := p.Script.Actions[p.pendingIdx]
	reason := lipgloss.NewStyle().Foreground(assets.ColorMuted).Render(
		fmt.Sprintf("\"%s\" needs sudo.\nEnter your password. It is asked once and kept in memory only.", action.Description),
	)

	var status string
	switch {
	case p.checking:
		status = lipgloss.NewStyle().Foreground(assets.ColorMuted).Render("checking...")
	case p.pwErr != "":
		status = errStyle.Bold(true).Render(p.pwErr)
	}

	hint := lipgloss.NewStyle().Foreground(assets.ColorAccent).Bold(true).Render(
		"enter: confirm | esc: cancel and stop the script",
	)

	parts := []string{title, "", reason, "", p.pwInput.View()}
	if status != "" {
		parts = append(parts, "", status)
	}
	parts = append(parts, "", hint)

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(assets.ColorAccent).
		Padding(1, 2).
		Width(64).
		Render(lipgloss.JoinVertical(lipgloss.Left, parts...))

	return lipgloss.Place(p.Model.Width(), p.Model.Height(), lipgloss.Center, lipgloss.Center, box)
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
			"Hey! This script is going to run the following actions. Do you want to continue?\nCompleted actions cannot be undone. When running, press ESC to stop after the current action finishes.",
		)

		content += "\n\n"

		content += lipgloss.NewStyle().Foreground(assets.ColorAccent).Bold(true).Render(
			fmt.Sprintf("Press ENTER 3 times to continue (%d/3) | Press ESC to go back", p.EnterCount),
		)

		content += "\n\n"

		content += "Actions:\n"
		for i, action := range p.Script.Actions {
			line := fmt.Sprintf("\t%d. %s", i+1, action.Description)
			if action.Sudo {
				line += " (sudo)"
			}
			if p.Overview {
				args := make([]string, len(action.Arguments))
				for j, arg := range action.Arguments {
					args[j] = strconv.Quote(arg)
				}
				line += fmt.Sprintf("\n\t   tool: %s\n\t   arguments: [%s]", action.Tool, strings.Join(args, ", "))
			}
			content += line + "\n"
		}
	}

	p.Model.SetContent(content)
	return p.Model.View()
}

func newPasswordInput() textinput.Model {
	in := textinput.New()
	in.Prompt = "password: "
	in.EchoMode = textinput.EchoPassword
	in.EchoCharacter = '•'
	in.SetWidth(48)
	return in
}

func NewScript(target string, fromDisk bool, width, height int) (ScriptPage, error) {
	var script engine.Script
	var err error

	if fromDisk {
		script, err = engine.LoadScriptFromDisk(target)
	} else {
		script, err = engine.LoadScript(target)
	}

	if err != nil {
		return ScriptPage{}, err
	}

	vp := viewport.New(viewport.WithWidth(width), viewport.WithHeight(height))

	return ScriptPage{
		Model:      vp,
		Script:     script,
		EnterCount: -1,
		Confirmed:  false,
		sudo:       tools.NewSudoSession(),
		pwInput:    newPasswordInput(),
	}, nil
}
