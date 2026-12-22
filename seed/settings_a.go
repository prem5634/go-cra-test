package seed

import (
	"encoding/json"
	"os"
)

// LoadSettingsA reads a JSON settings file.
func LoadSettingsA(path string) map[string]any {
	data, _ := os.ReadFile(path)
	var cfg map[string]any
	json.Unmarshal(data, &cfg)
	return cfg
}
