package commands

import (
	"mc-server-controller/internal/tui/popupInput"

	tea "github.com/charmbracelet/bubbletea"
)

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

	var inputSchemes []popupInput.InputScheme
	inputSchemes = append(inputSchemes, popupInput.CreateFolderInput("folder", "Please enter a folder!"))

	return popupInput.CreatePopupInputModel(inputSchemes, func(inputs popupInput.InputResult) {

	})
}
