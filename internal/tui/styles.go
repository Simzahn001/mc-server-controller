package tui

import "github.com/charmbracelet/lipgloss"

var (
	// MODELS
	ServerlistStyle   = lipgloss.NewStyle().Padding(1, 2)
	CommandInputStyle = lipgloss.NewStyle().Padding(1, 10)

	// COMMAND OUTPUT
	commandNotFoundStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(1))
	normalStyle          = lipgloss.NewStyle().Foreground(lipgloss.Color(0))
	infoStyle            = lipgloss.NewStyle().Foreground(lipgloss.Color(238))
	warningStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color(3))
	ErrorStyle           = lipgloss.NewStyle().Foreground(lipgloss.Color(9)).Bold(true)
	sucessfulStyle       = normalStyle
)
