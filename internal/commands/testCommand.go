package commands

import tea "github.com/charmbracelet/bubbletea"

type TestCommand struct{}

func (c TestCommand) Name() string {
	return "test"
}

func (c TestCommand) Description() string {
	return "this is a Command to test if it works"
}

func (c TestCommand) Aliases() []string {
	return nil
}

func (c TestCommand) Execute() tea.Msg {
	return ResultMsg{
		ResultType: Successful,
		Output:     "This was a successful test!",
	}
}
