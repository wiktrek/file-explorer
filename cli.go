package main

import (
	"flag"
	"fmt"
	"os"
	"runtime/debug"

	tea "github.com/charmbracelet/bubbletea"
)

var version string

func main() {
	show := flag.Bool("version", false, "print TFE version")
	cwd := flag.String("cwd-file", "", "write final directory to this file on exit")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "TFE — Terminal File Explorer\nUsage: tfe [options] [directory]\nPress ? for searchable shortcuts.\n  --help     show this help")
		fmt.Fprintln(flag.CommandLine.Output(), "  --version  print TFE version\n  --cwd-file FILE  write final directory on exit")
	}
	flag.Parse()
	if *show {
		if version == "" {
			version = "dev"
			if b, ok := debug.ReadBuildInfo(); ok {
				if b.Main.Version != "" && b.Main.Version != "(devel)" {
					version = b.Main.Version
				} else {
					for _, s := range b.Settings {
						if s.Key == "vcs.revision" {
							version += "+" + s.Value[:min(10, len(s.Value))]
						}
					}
				}
			}
		}
		fmt.Println("TFE", version)
		return
	}
	if flag.NArg() > 1 {
		flag.Usage()
		os.Exit(2)
	}
	cfg := loadConfig()
	if flag.NArg() == 1 {
		cfg.defaultPath = flag.Arg(0)
	}
	applyTheme(cfg.Theme)
	m := initialModel(cfg)
	if m.currentDir == "" {
		fmt.Fprintln(os.Stderr, m.status)
		os.Exit(1)
	}
	final, err := tea.NewProgram(m, tea.WithAltScreen(), tea.WithOutput(output)).Run()
	if err == nil && *cwd != "" {
		err = os.WriteFile(*cwd, []byte(final.(model).currentDir), 0600)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
