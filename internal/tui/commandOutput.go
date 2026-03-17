package tui

import (
	"mc-server-controller/internal/util"

	tea "github.com/charmbracelet/bubbletea"
)

type CommandOutputModel struct {
	resultMsgs    []util.ResultMsg
	Height, Width int
}

func CreateCommandOutputModel() CommandOutputModel {
	return CommandOutputModel{
		resultMsgs: []util.ResultMsg{},
		Height:     3,
	}
}

func (m CommandOutputModel) Init() tea.Msg {
	return nil
}

func (m CommandOutputModel) Update(msg tea.Msg) (CommandOutputModel, tea.Cmd) {

	switch msg := msg.(type) {
	case util.ResultMsg:
		m.resultMsgs = append(m.resultMsgs, msg)
	}
	return m, nil

}

func (m CommandOutputModel) View() string {
	var view string
	total := len(m.resultMsgs)

	for i := 0; i < m.Height; i++ {
		index := total - m.Height + i
		if index >= 0 {
			view += util.FormatResultMsg(m.resultMsgs[index])
		} else {
			view += "" // leere Zeile
		}
		view += "\n"
	}

	return view
}
