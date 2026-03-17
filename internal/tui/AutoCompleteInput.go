package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type AutoCompleteInput struct {
	TextInput   textinput.Model
	Suggestions func(string) []string
}

func CreateAutoCompleteInput() AutoCompleteInput {
	ti := textinput.New()
	ti.Prompt = "> "
	ti.Width = 64

	return AutoCompleteInput{
		TextInput: ti,
	}
}

func (a AutoCompleteInput) Init() tea.Cmd {
	return nil
}

func (a AutoCompleteInput) Update(msg tea.Msg) (AutoCompleteInput, tea.Cmd) {
	var cmd tea.Cmd
	a.TextInput, cmd = a.TextInput.Update(msg)
	return a, cmd

}

func (a AutoCompleteInput) View() string {

	// 1. TextInput rendern
	inputView := a.TextInput.View()

	// 2. Untere Liste rendern
	matches := []string{}
	if a.Suggestions != nil {
		matches = a.Suggestions(a.TextInput.Value())
	}

	if len(matches) == 0 {
		return inputView
	}

	var b strings.Builder
	b.WriteString(inputView)
	b.WriteString("\n")

	for _, m := range matches {
		line := "  " + lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Render(m)
		b.WriteString(line + "\n")
	}

	return b.String()

}
