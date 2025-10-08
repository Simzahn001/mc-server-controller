package main

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"log"
	"mc-server-controller/internal"
	"mc-server-controller/internal/tui"
	"os"
)

func main() {
	testCreateTextInput()
}

func testCreateServerList() {
	servers, err := internal.LoadServers("/home/mcserver/mc-server-controller/config/server.json")

	if err != nil {
		log.Fatal(err)
		return
	}

	m := tui.CreateModel(servers)

	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}

}

func testCreateTextInput() {
	m := tui.CreateCommandInputModel()

	p := tea.NewProgram(m)

	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
