package app

import settings "github.com/wiktrek/file-explorer/internal/config"

type preferences = settings.Preferences
type Config struct {
	preferences
	defaultPath                    string
	hidePath, keybinds, showHidden bool
}

func configPaths() []string { return settings.Paths() }
func loadConfig() Config {
	c := settings.Load()
	return Config{c.Preferences, c.DefaultPath, c.HidePath, c.Keybinds, c.ShowHidden}
}
