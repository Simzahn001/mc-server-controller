package app

import (
	"log"
	"mc-server-controller/internal"
	"mc-server-controller/internal/commands"
	"mc-server-controller/internal/tui"
	"mc-server-controller/internal/tui/popupInput"
	"mc-server-controller/internal/util"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type MainModel struct {
	servers        tui.ServerListModel
	commandInput   tui.CommandInputModel
	commandOutput  tui.CommandOutputModel
	state          ApplicationState
	commandManager commands.CommandManager
	popupModel     tea.Model
	err            error
}

type ApplicationState int

const (
	Main = iota
	InputPopup
	Quitting
)

func CreateMainModel() MainModel {

	servers, err := internal.LoadServers("/home/mcserver/mc-server-controller/config/server.json")

	cm := commands.NewCommandManager()
	for _, command := range commands.CreateCommands() {
		successfully, _ := cm.AddCommand(command)
		if !successfully {
			log.Println("Command was not registered correctly")
		}
		//@TODO proper error & warning handling maybe load the commands on init...
	}

	return MainModel{
		servers:        tui.CreateServerListModel(servers),
		commandInput:   tui.CreateCommandInputModel(),
		commandOutput:  tui.CreateCommandOutputModel(),
		state:          Main,
		commandManager: cm,
		err:            err,
	}
}

func (m MainModel) Init() tea.Cmd {
	return nil
}

func (m MainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if keyMsg.Type == tea.KeyEsc || keyMsg.Type == tea.KeyCtrlQ {
			m.state = Quitting
			return m, tea.Quit
		}
	}

	switch m.state {
	case Main:
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.Type {
			case tea.KeyDown, tea.KeyUp, tea.KeyLeft, tea.KeyRight:
				var cmd tea.Cmd
				m.servers, cmd = m.servers.Update(msg)
				return m, cmd
			case tea.KeyEnter:
				input := m.commandInput.TextInput.Value()
				cmdCallback := m.commandManager.GetCallback(input)
				m.commandInput.TextInput.SetValue("")
				return m, cmdCallback

			default:
				var cmd tea.Cmd
				m.commandInput, cmd = m.commandInput.Update(msg)
				return m, cmd
			}
		case tea.WindowSizeMsg:

			m.servers.List.SetWidth(msg.Width)
			//7 for the input & 3 for the output...
			m.servers.List.SetHeight(msg.Height - 7 - 3)

		case util.ResultMsg:
			m.commandOutput, _ = m.commandOutput.Update(msg)
		case popupInput.PopupInputModel:
			m.popupModel = msg
			m.state = InputPopup
		}
	case InputPopup:
		var cmd tea.Cmd
		m.popupModel, cmd = m.popupModel.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m MainModel) View() string {
	switch m.state {
	case Quitting:
		return ""
	case InputPopup:
		return m.popupModel.View()
	default:
		return lipgloss.JoinVertical(
			lipgloss.Top,
			util.ServerlistStyle.Render(m.servers.View()),
			m.commandOutput.View(),
			util.CommandInputStyle.Render(m.commandInput.View()),
		)
	}

}
