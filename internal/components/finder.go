package components

import (
	"path/filepath"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/internal/engine"
)

type FinderPage struct {
	Model list.Model
}

func (p FinderPage) SetSize(width, height int) Page {
	p.Model.SetSize(width, height)
	return p
}

func (p FinderPage) Update(msg tea.Msg) (Page, tea.Cmd) {
	var cmd tea.Cmd
	p.Model, cmd = p.Model.Update(msg)
	return p, cmd
}

func (p FinderPage) View() string {
	return p.Model.View()
}

func NewFinder(width, height int) (FinderPage, error) {
	paths, err := engine.DiscoverScripts()
	if err != nil {
		return FinderPage{}, err
	}

	items := make([]list.Item, 0, len(paths))
	for _, path := range paths {
		items = append(items, engine.Item{
			TitleStr: filepath.Base(path),
			DescStr:  path,
			Target:   path,
			FromDisk: true,
		})
	}

	return FinderPage{Model: NewList(items, width, height)}, nil
}
