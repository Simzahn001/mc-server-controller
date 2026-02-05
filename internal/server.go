package internal

import (
	"encoding/json"
	"os"
)

type Server struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	MinRAM string `json:"minRAM"`
	MaxRAM string `json:"maxRAM"`
}

// LoadServers parses all the servers from a json file. This is normally called upon startup to load all the servers,
// the application saved the last time.
func LoadServers(path string) ([]Server, error) {

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var servers []Server
	err = json.Unmarshal(data, &servers)
	return servers, err

}
