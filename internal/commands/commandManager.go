package commands

import (
	"errors"

	tea "github.com/charmbracelet/bubbletea"
)

type CommandManager struct {
	commands []Command
}

func NewCommandManager() CommandManager {
	return CommandManager{
		commands: []Command{},
	}
}

// AddCommand adds a Command to the Command manager. Returns true if the Command was added successfully. Returns an
// error if another Command with the same name already exists. If an alias is already used, the alias is removed from
// this Command and the Command is still being added to the CommandManager. In this case, true and a error will be
// returned.
func (manager *CommandManager) AddCommand(command Command) (bool, error) {
	if exists, _ := manager.getCommand(command.Name()); exists {
		err := errors.New("The name " + command.Name() + " is already in use")
		return false, err
	}
	for _, alias := range command.Aliases() {
		if exists, _ := manager.getCommand(alias); exists {
			err := errors.New("The alias " + alias + "is already in use")
			return true, err
		}
	}
	manager.commands = append(manager.commands, command)
	return true, nil
}

// getCommand returns the Command associated with the input string. Returns true if a fitting Command has been found.
// Otherwise, returns false and an empty Command.
func (manager CommandManager) getCommand(input string) (bool, Command) {
	for _, command := range manager.commands {
		if command.Name() == input {
			return true, command
		}
		for _, alias := range command.Aliases() {
			if alias == input {
				return true, command
			}
		}
	}
	return false, nil
}

func (manager CommandManager) GetCallback(input string) func() tea.Msg {
	successful, com := manager.getCommand(input)
	if !successful {
		return func() tea.Msg {
			return ResultMsg{
				ResultType: CommandNotFound,
				Output:     input,
			}
		}
	}
	return com.Execute
}

type Command interface {
	Name() string
	Description() string
	Aliases() []string
	Execute() tea.Msg
}

func CreateCommands() []Command {
	return []Command{
		TestCommand{},
		// Weitere Commands hier hinzufügen
	}
}

type CommandResultType int

const (
	CommandNotFound = iota
	Normal
	Info
	Warning
	Error
	Successful
)

type ResultMsg struct {
	ResultType CommandResultType
	Output     string
}
