package main

import (
	"errors"
	"fmt"
	"log"
	"mc-server-controller/internal/app"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {

	file, err := os.OpenFile("mcservercontroller.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		errors.New("could not load logfile")
		return
	}
	log.SetOutput(file)

	m := app.CreateMainModel()
	p := tea.NewProgram(m)

	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
