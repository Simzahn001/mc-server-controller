package commands

import (
	tea "github.com/charmbracelet/bubbletea"
)

func CreateCommands() []Command {

	var commands []Command

	commands = append(commands, Command{
		name:        "test",
		description: "this is a Command to test if it works",
		aliases:     nil,
		cmd: func() tea.Msg {
			return ResultMsg{
				ResultType: Successful,
				Output:     "This was a successful test!",
			}
		},
	})
	return commands
}
