package commands

import (
	tea "github.com/charmbracelet/bubbletea"
)

type AddServerCommand struct{}

func (com AddServerCommand) Name() string {
	return "addserver"
}

func (com AddServerCommand) Description() string {
	return "You can add more servers to the server list with this command"
}

func (com AddServerCommand) Aliases() []string {
	return []string{"as"}
}

func (com AddServerCommand) Execute() tea.Msg {
	return ResultMsg{
		ResultType: Error,
		Output:     "This does not work yet!",
	}
}
