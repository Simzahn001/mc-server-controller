package main

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"mc-server-controller/internal/tui"
	"os"
)

func main() {

	m := tui.CreateMainModel()
	p := tea.NewProgram(m)

	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
