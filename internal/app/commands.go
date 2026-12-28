package app

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/wiktrek/file-explorer/internal/config"
	"github.com/wiktrek/file-explorer/internal/update"
)

func utility(name string, args []string) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Println(usage)
		return nil
	}
	if name == "completion" {
		if len(args) != 1 || completions[args[0]] == "" {
			return fmt.Errorf("usage: tfe completion bash|zsh|fish")
		}
		fmt.Println(completions[args[0]])
		return nil
	}
	if name == "clean" {
		if len(args) == 0 {
			fmt.Print("Clear folder counts and undo history? [y/N] ")
			var reply string
			if _, e := fmt.Scanln(&reply); e != nil || !strings.EqualFold(reply, "y") {
				return nil
			}
		} else if len(args) != 1 || args[0] != "--yes" {
			return fmt.Errorf("usage: tfe clean [--yes]")
		}
		err := withHistory(historyPath(), func(h *historyData) error {
			*h = historyData{Epoch: time.Now().UnixNano(), Visits: map[string]int{}}
			return nil
		})
		if err == nil {
			fmt.Println("Cleared folder counts and undo history. Preview caches live only in memory.")
		}
		return err
	}
	if len(args) > 0 {
		return fmt.Errorf("usage: tfe %s", name)
	}
	switch name {
	case "rollback":
		return update.Rollback()
	case "doctor":
		return doctor()
	case "history":
		var m model
		if historyPath() == "" {
			return fmt.Errorf("history location unavailable")
		}
		if err := m.readHistory(historyPath()); err != nil {
			return err
		}
		m.pruneVisits()
		if len(m.visits) == 0 {
			fmt.Println("No folder visits recorded.")
		}
		for _, p := range m.frequent() {
			fmt.Printf("%6d×  %s\n", m.visits[p], sanitizeLine(p))
		}
	case "config":
		paths := configPaths()
		if len(paths) < 2 {
			return fmt.Errorf("user config directory unavailable")
		}
		path := paths[1]
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err == nil {
			_, err = f.WriteString("{}\n")
			ce := f.Close()
			if err != nil {
				return err
			}
			if ce != nil {
				return ce
			}
		} else if !os.IsExist(err) {
			return err
		}
		cmd := editorCommand(path)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}
	return nil
}

func doctor() error {
	bad := false
	report := func(label string, err error) {
		if err != nil {
			fmt.Printf("FAIL  %s — %v\n", label, err)
			bad = true
		} else {
			fmt.Println("OK   ", label)
		}
	}
	fmt.Printf("TFE on %s/%s\n", runtime.GOOS, runtime.GOARCH)
	for _, cmd := range []string{"git", "go"} {
		path, e := exec.LookPath(cmd)
		report(cmd+" "+path, e)
	}
	if _, e := exec.LookPath("rg"); e != nil {
		fmt.Println("Optional ripgrep missing. Content search requires rg.")
	}
	paths := configPaths()
	if len(paths) < 2 {
		report("user config", fmt.Errorf("directory unavailable"))
	}
	for _, path := range paths {
		data, e := os.ReadFile(path)
		if os.IsNotExist(e) {
			fmt.Println("Not present (optional):", path)
			continue
		}
		if e == nil {
			var cfg config.Settings
			e = json.Unmarshal(data, &cfg)
		}
		report(path, e)
	}
	exe, e := os.Executable()
	if e == nil {
		e = probeDir(filepath.Dir(exe))
	}
	report("update directory "+filepath.Dir(exe), e)
	if len(paths) > 1 {
		report("settings directory", probeDir(filepath.Dir(paths[1])))
	}
	if bad {
		return fmt.Errorf("one or more checks failed")
	}
	return nil
}
func probeDir(dir string) error {
	for {
		_, err := os.Stat(dir)
		if !os.IsNotExist(err) || filepath.Dir(dir) == dir {
			break
		}
		dir = filepath.Dir(dir)
	}
	f, err := os.CreateTemp(dir, ".tfe-probe-*")
	if err != nil {
		return err
	}
	f.Close()
	return os.Remove(f.Name())
}

const commandNames = "open restore update rollback version help doctor config history clean completion"

var completions = map[string]string{
	"bash": `_tfe_complete() {
 local cur="${COMP_WORDS[COMP_CWORD]}"
 local words=""
 if (( COMP_CWORD == 1 )); then words="` + commandNames + ` --help --restore --version --update --cwd-file"
 elif (( COMP_CWORD == 2 )); then
 case "${COMP_WORDS[1]}" in
 update) words="--check --force";;
 clean) words="--yes";;
 completion) words="bash zsh fish";;
 help) words="` + commandNames + `";;
 esac
 fi
 COMPREPLY=( $(compgen -W "$words" -- "$cur") )
}
complete -o plusdirs -F _tfe_complete tfe`,
	"zsh": `_tfe_complete() {
 if (( CURRENT == 2 )); then
 compadd -- ` + commandNames + ` --help --restore --version --update --cwd-file
 _files -/
 elif (( CURRENT == 3 )); then
 case "$words[2]" in
 update) compadd -- --check --force ;;
 clean) compadd -- --yes ;;
 completion) compadd -- bash zsh fish ;;
 help) compadd -- ` + commandNames + ` ;;
 *) _files -/ ;;
 esac
 fi
}
compdef _tfe_complete tfe`,
	"fish": `complete -c tfe -n '__fish_use_subcommand' -a '` + commandNames + `'
complete -c tfe -n '__fish_seen_subcommand_from help' -a '` + commandNames + `'
complete -c tfe -n '__fish_seen_subcommand_from update' -l check
complete -c tfe -n '__fish_seen_subcommand_from update' -l force
complete -c tfe -n '__fish_seen_subcommand_from clean' -l yes
complete -c tfe -n '__fish_seen_subcommand_from completion' -a 'bash zsh fish'
complete -c tfe -l help -s h
complete -c tfe -l version
complete -c tfe -l restore
complete -c tfe -l update
complete -c tfe -l cwd-file -r`,
}
