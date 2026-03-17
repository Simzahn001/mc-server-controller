package popupInput

import (
	"errors"
	"mc-server-controller/internal/tui"
	"mc-server-controller/internal/util"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type PopupInputModel struct {
	TextInput           tui.AutoCompleteInput
	err                 error
	requiredInputs      []InputScheme
	callback            func(result InputResult)
	currentInput        int
	isInputInvalid      bool
	invalidInputWarning string
}

func CreatePopupInputModel(requiredInputs []InputScheme, callback func(result InputResult)) PopupInputModel {

	ti := tui.CreateAutoCompleteInput()
	ti.TextInput.Focus()
	ti.Suggestions = requiredInputs[0].Placeholder

	return PopupInputModel{
		TextInput:      ti,
		err:            nil,
		requiredInputs: requiredInputs,
		callback:       callback,
		currentInput:   0,
	}
}

func (model PopupInputModel) Init() tea.Cmd {
	return nil
}

func (model PopupInputModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if keyMsg.Type == tea.KeyEnter {
			model.TextInput.TextInput.SetValue("")
			if model.currentInput+1 >= len(model.requiredInputs) {
				model.callback(createInputResult(model.requiredInputs))
				return model, cmd
			}
			model.currentInput++
			model.TextInput.Suggestions = model.requiredInputs[model.currentInput].Placeholder
			return model, cmd
		}
	}
	model.TextInput, cmd = model.TextInput.Update(msg)
	model.requiredInputs[model.currentInput] = model.requiredInputs[model.currentInput].UpdateResult(model.TextInput.TextInput.Value())
	model.isInputInvalid, model.invalidInputWarning = model.requiredInputs[model.currentInput].Valid()

	return model, cmd
}

func (model PopupInputModel) View() string {
	currentScheme := model.requiredInputs[model.currentInput]

	return lipgloss.JoinVertical(
		lipgloss.Top,
		util.PromptStyle.Render(currentScheme.Prompt()),
		util.InvalidInputStyle.Render(model.invalidInputWarning),
		util.TextFieldStyle.Render(model.TextInput.View()),
	)

}

type InputScheme interface {
	Key() string
	Prompt() string
	UpdateResult(newResult string) InputScheme
	Valid() (bool, string)
	Placeholder(string) []string
	Result() string
}

type InputResult struct {
	results map[string]any
}

func createInputResult(inputschemes []InputScheme) InputResult {

	result := InputResult{
		results: map[string]any{},
	}
	for _, inputscheme := range inputschemes {
		result.results[inputscheme.Key()] = inputscheme.Result()
	}
	return result

}

func (i InputResult) Get(key string) (any, error) {
	result := i.results[key]
	if result == nil {
		return nil, errors.New("key is not valid")
	}
	return result, nil
}

func (i InputResult) GetFolder(key string) (*os.File, error) {
	file, err := os.Open(key)
	if err != nil {
		return file, errors.New("key is not valid for a folder")
	}
	return file, nil
}
