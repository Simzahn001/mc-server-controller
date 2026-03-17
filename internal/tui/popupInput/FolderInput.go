package popupInput

import (
	"log"
	"os"
	"strings"
)

type FolderInput struct {
	key    string
	prompt string
	result string
}

func CreateFolderInput(key, prompt string) FolderInput {
	return FolderInput{
		key:    key,
		prompt: prompt,
	}
}

func (f FolderInput) Key() string {
	return f.key
}

func (f FolderInput) Result() string {
	return f.result
}

func (f FolderInput) Prompt() string {
	return f.prompt
}

func (f FolderInput) UpdateResult(newResult string) InputScheme {
	f.result = newResult
	return f
}

func (f FolderInput) Valid() (bool, string) {

	log.Println("result Property: " + f.result)

	if f.result == "" {
		return false, "Pfad darf nicht leer sein."
	}

	info, err := os.Stat(f.result)
	if err != nil {
		if os.IsNotExist(err) {
			return false, "Pfad existiert nicht."
		}
		return false, "Fehler beim Prüfen des Pfades."
	}

	if !info.IsDir() {
		return false, "Der angegebene Pfad ist kein Ordner."
	}

	return true, ""

}

func (f FolderInput) Placeholder(input string) []string {

	// Split am letzten "/"
	lastSlash := strings.LastIndex(input, "/")
	var basePath, typedPart string

	if lastSlash == -1 {
		basePath = "."
		typedPart = input
	} else {
		basePath = input[:lastSlash]
		if basePath == "" {
			basePath = "/"
		}
		typedPart = input[lastSlash+1:]
	}

	entries, err := os.ReadDir(basePath)
	if err != nil {
		return nil
	}

	matches := []string{}
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), typedPart) {
			matches = append(matches, e.Name())
		}
	}

	return matches

}
