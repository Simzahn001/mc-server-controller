package tui

import (
	"mc-server-controller/internal/commands"

	tea "github.com/charmbracelet/bubbletea"
)

type CommandOutputModel struct {
	resultMsgs    []commands.ResultMsg
	Height, Width int
}

func CreateCommandOutputModel() CommandOutputModel {
	return CommandOutputModel{
		resultMsgs: []commands.ResultMsg{},
		Height:     3,
	}
}

func (m CommandOutputModel) Init() tea.Msg {
	return nil
}

func (m CommandOutputModel) Update(msg tea.Msg) (CommandOutputModel, tea.Cmd) {

	switch msg := msg.(type) {
	case commands.ResultMsg:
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
			view += FormatResultMsg(m.resultMsgs[index])
		} else {
			view += "" // leere Zeile
		}
		view += "\n"
	}

	return view
}

func FormatResultMsg(msg commands.ResultMsg) string {
	switch msg.ResultType {
	case commands.CommandNotFound:
		return commandNotFoundStyle.Render("❔ The command " + msg.Output + " does not exist...")
	case commands.Normal:
		return normalStyle.Render("  " + msg.Output)
	case commands.Info:
		return infoStyle.Render("  " + msg.Output)
	case commands.Warning:
		return warningStyle.Render("⚠️ " + msg.Output)
	case commands.Error:
		return ErrorStyle.Render("🛑 " + msg.Output)
	case commands.Successful:
		return sucessfulStyle.Render("✔️ " + msg.Output) //maybe use this one instead ✅?
	default:
		return normalStyle.Render("  " + msg.Output)
	}
}
