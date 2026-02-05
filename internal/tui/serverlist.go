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

type ServerListModel struct {
	List list.Model
}

func CreateServerListModel(servers []internal.Server) ServerListModel {
	var items []list.Item
	for _, s := range servers {
		items = append(items, item{name: s.Name, folder: s.Path})
	}

	m := ServerListModel{List: list.New(items, list.NewDefaultDelegate(), 0, 0)}
	m.List.Title = "Your Servers"
	m.List.SetShowHelp(false)

	return m
}

func (m ServerListModel) Init() tea.Cmd {
	return nil
}

func (m ServerListModel) Update(msg tea.Msg) (ServerListModel, tea.Cmd) {

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.List.SetSize(msg.Width-h, msg.Height-v)
	}

	var cmd tea.Cmd
	m.List, cmd = m.List.Update(msg)
	return m, cmd
}

func (m ServerListModel) View() string {
	return docStyle.Render(m.List.View())
}
