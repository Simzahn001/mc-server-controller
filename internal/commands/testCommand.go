package commands

import tea "github.com/charmbracelet/bubbletea"

type TestCommand struct{}

func (com TestCommand) Name() string {
	return "test"
}

func (com TestCommand) Description() string {
	return "this is a Command to test if it works"
}

func (com TestCommand) Aliases() []string {
	return nil
}

func (com TestCommand) Execute() tea.Msg {
	return ResultMsg{
		ResultType: Successful,
		Output:     "This was a successful test!",
	}
}
