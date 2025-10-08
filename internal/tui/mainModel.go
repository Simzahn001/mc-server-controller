package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"mc-server-controller/internal"
)

type mainModel struct {
	servers      serverListModel
	commandInput commandInputModel
	err          error
}

func CreateMainModel() mainModel {
	servers, err := internal.LoadServers("/home/mcserver/mc-server-controller/config/server.json")

	return mainModel{
		servers:      CreateServerListModel(servers),
		commandInput: CreateCommandInputModel(),
		err:          err,
	}
}

func (m mainModel) Init() tea.Cmd {
	return nil
}

func (m mainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEsc, tea.KeyCtrlC, tea.KeyCtrlQ:
			return m, tea.Quit
		case tea.KeyDown, tea.KeyUp, tea.KeyLeft, tea.KeyRight:
			var cmd tea.Cmd
			m.servers, cmd = m.servers.Update(msg)
			return m, cmd
		default:
			var cmd tea.Cmd
			m.commandInput, cmd = m.commandInput.Update(msg)
			return m, cmd
		}
	case tea.WindowSizeMsg:

		m.servers.list.SetWidth(msg.Width)
		m.servers.list.SetHeight(msg.Height - 3)

	}
	return m, nil
}

func (m mainModel) View() string {
	return lipgloss.JoinVertical(
		lipgloss.Top,
		m.servers.View(),
		m.commandInput.View(),
	)
}
