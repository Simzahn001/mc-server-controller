package tui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type commandInputModel struct {
	textInput textinput.Model
	err       error
}

func CreateCommandInputModel() commandInputModel {
	model := textinput.New()
	model.Placeholder = "Command"
	model.Focus()
	model.CharLimit = 64

	return commandInputModel{
		textInput: model,
		err:       nil,
	}
}

func (m commandInputModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m commandInputModel) Update(msg tea.Msg) (commandInputModel, tea.Cmd) {
	var cmd tea.Cmd

	m.textInput, cmd = m.textInput.Update(msg)

	return m, cmd

}

func (m commandInputModel) View() string {
	return m.textInput.View()
}
