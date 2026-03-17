package tui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type CommandInputModel struct {
	TextInput textinput.Model
	err       error
}

func CreateCommandInputModel() CommandInputModel {
	model := textinput.New()
	model.Placeholder = "test"
	model.Focus()
	model.CharLimit = 64
	model.Width = 64

	return CommandInputModel{
		TextInput: model,
		err:       nil,
	}
}

func (m CommandInputModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m CommandInputModel) Update(msg tea.Msg) (CommandInputModel, tea.Cmd) {
	var cmd tea.Cmd

	m.TextInput, cmd = m.TextInput.Update(msg)

	return m, cmd

}

func (m CommandInputModel) View() string {
	return m.TextInput.View()
}
