package tui

import (
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"mc-server-controller/internal"
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

type item struct {
	name, folder string
}

func (i item) Title() string       { return i.name }
func (i item) Description() string { return i.folder }
func (i item) FilterValue() string { return i.name }

type serverListModel struct {
	list list.Model
}

func (m serverListModel) Init() tea.Cmd {
	return nil
}

func (m serverListModel) Update(msg tea.Msg) (serverListModel, tea.Cmd) {

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m serverListModel) View() string {
	return docStyle.Render(m.list.View())
}

func CreateServerListModel(servers []internal.Server) serverListModel {
	var items []list.Item
	for _, s := range servers {
		items = append(items, item{name: s.Name, folder: s.Path})
	}

	m := serverListModel{list: list.New(items, list.NewDefaultDelegate(), 0, 0)}
	m.list.Title = "Your Servers"

	return m
}
