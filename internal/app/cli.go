package app

import (
	"flag"
	"fmt"
	"os"
	"runtime/debug"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/fsnotify/fsnotify"

	"github.com/wiktrek/file-explorer/internal/update"
)

const usage = `TFE — Terminal File Explorer

Usage: tfe [options] [directory]
       tfe <command>

Commands:
  open [directory]   Browse a folder
  restore            Resume the last session
  update [--check | --force]  Check or install the latest stable tag
  rollback           Restore the previous executable
  doctor             Check settings, permissions and dependencies
  config             Open user configuration in your editor
  history            List folders by open count
  clean [--yes]      Clear folder counts and undo history
  completion SHELL   Print completion script for bash, zsh or fish
  version            Print the installed version
  help [command]     Show help

Options:
  --help, -h         Show help
  --version          Print the installed version
  --restore          Resume the last session
  --update           Install the latest stable GitHub tag
  --cwd-file FILE    Write the final directory on exit

Use tfe ./update to browse a folder named update. Press ? in TFE for shortcuts.`

func Run(version string) {
	restore := flag.Bool("restore", false, "restore last session")
	show := flag.Bool("version", false, "print TFE version")
	upgrade := flag.Bool("update", false, "update from GitHub")
	force := flag.Bool("force", false, "force reinstall")
	check := flag.Bool("check", false, "check for updates")
	cwd := flag.String("cwd-file", "", "write final directory to this file on exit")
	flag.Usage = func() { fmt.Fprintln(flag.CommandLine.Output(), usage) }
	flag.Parse()
	args := flag.Args()
	if len(args) > 0 && flag.NFlag() == 0 && os.Args[1] != "--" {
		name := args[0]
		switch name {
		case "config", "doctor", "history", "rollback", "completion", "clean":
			if err := utility(name, args[1:]); err != nil {
				fmt.Fprintln(os.Stderr, "tfe "+name+":", err)
				os.Exit(1)
			}
			return
		case "help":
			if len(args) > 1 && args[1] == "update" {
				updateHelp()
			} else {
				fmt.Println(usage)
			}
			return
		case "open", "restore", "version", "update":
			args = args[1:]
			if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
				if name == "update" {
					updateHelp()
				} else {
					fmt.Println(usage)
				}
				return
			}
			switch name {
			case "restore":
				*restore = true
			case "version":
				*show = true
			case "update":
				*upgrade = true
				if len(args) == 1 && args[0] == "--force" {
					*force = true
					args = nil
				}
				if len(args) == 1 && args[0] == "--check" {
					*check = true
					args = nil
				}
			}
			if name != "open" && len(args) != 0 {
				flag.Usage()
				os.Exit(2)
			}
		}
	}
	if *force && *check || (*check || *force) && !*upgrade || *upgrade && (*show || *restore || len(args) > 0) {
		flag.Usage()
		os.Exit(2)
	}
	if *upgrade {
		if err := update.Run(*check, *force); err != nil {
			fmt.Fprintln(os.Stderr, "tfe update:", err)
			os.Exit(1)
		}
		return
	}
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
	if len(args) > 1 {
		flag.Usage()
		os.Exit(2)
	}
	cfg := loadConfig()
	if len(args) == 1 {
		cfg.defaultPath = args[0]
	}
	applyTheme(cfg.Theme)
	m := initialModel(cfg)
	if m.currentDir == "" {
		fmt.Fprintln(os.Stderr, m.status)
		os.Exit(1)
	}
	if *restore && len(args) == 0 {
		m.restoreSession(sessionPath())
	}
	// Count only the folder displayed after startup or session restoration.
	m.visits = map[string]int{}
	history := historyPath()
	if history != "" {
		if e := m.readHistory(history); e != nil {
			fmt.Fprintln(os.Stderr, e)
			history = ""
		}
	}
	m.shared.path = history
	m.visits[m.currentDir]++
	if w, e := fsnotify.NewWatcher(); e == nil {
		defer w.Close()
		m.watcher = w
		m.syncWatches()
	} else {
		m.setError(e)
	}
	final, err := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion(), tea.WithOutput(output)).Run()
	if err == nil && history != "" {
		last := final.(model)
		if e := last.saveShared(); e != nil {
			fmt.Fprintln(os.Stderr, e)
		}
	}
	if err == nil && sessionPath() != "" {
		if e := final.(model).saveSession(sessionPath()); e != nil {
			fmt.Fprintln(os.Stderr, e)
		}
	}
	if err == nil && *cwd != "" {
		err = os.WriteFile(*cwd, []byte(final.(model).currentDir), 0600)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func updateHelp() {
	fmt.Println(`Usage: tfe update [--check | --force]
Fetch the highest stable version tag (v1.2.3 or 1.2.3) from github.com/wiktrek/file-explorer and rebuild this executable.
Requires Git and Go. Use --check to compare revisions without installing.
Use --force to replace a local build or rebuild the latest stable tag.`)
}
