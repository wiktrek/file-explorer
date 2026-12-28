package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Preferences struct {
	Theme                string
	MaxExtractBytes      int64
	MaxExtractEntries    int
	Columns, Ignore, Git bool
	Bindings             map[string]string
	Commands             map[string][]string
}
type Settings struct {
	Preferences
	DefaultPath string
	HidePath    bool
	Keybinds    bool
	ShowHidden  bool
}

// Paths returns where config.json is looked up, in order
func Paths() []string {
	paths := []string{"config.json"}
	if dir, err := os.UserConfigDir(); err == nil {
		paths = append(paths, filepath.Join(dir, "tfe", "config.json"))
	}
	return paths
}

func Load() Settings {
	// defaults for when there is no config file (or a field is missing)
	config := Settings{Preferences: Preferences{Git: true}, Keybinds: true, ShowHidden: true}
	for _, p := range Paths() {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if err := json.NewDecoder(bytes.NewBuffer(b)).Decode(&config); err != nil {
			fmt.Fprintf(os.Stderr, "invalid config %s: %v\n", p, err)
		}
		break
	}
	if st, err := os.Stat(config.DefaultPath); err != nil || !st.IsDir() {
		config.DefaultPath, _ = os.Getwd()
	}
	if abs, err := filepath.Abs(config.DefaultPath); err == nil {
		config.DefaultPath = abs
	}
	config.Commands = nil
	config.Bindings = nil
	if paths := Paths(); len(paths) > 1 {
		if data, e := os.ReadFile(paths[1]); e == nil {
			var trusted Preferences
			if json.Unmarshal(data, &trusted) == nil {
				config.Commands = trusted.Commands
				config.Bindings = trusted.Bindings
			}
		}
	}
	return config
}
