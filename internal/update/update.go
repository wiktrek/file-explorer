// Package update builds TFE from the project's main branch outside the user's checkout.
package update

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
)

const repository = "https://github.com/wiktrek/file-explorer.git"

func Revision() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" {
				return s.Value
			}
		}
	}
	return ""
}

func Run(check bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return err
	}
	return run(repository, exe, Revision(), check)
}

func command(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GIT_TERMINAL_PROMPT=0")
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", name, args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}

func run(repo, exe, current string, check bool) error {
	fmt.Println("Checking main at", repo)
	ref, err := command(os.TempDir(), "git", "ls-remote", "--exit-code", repo, "refs/heads/main")
	if err != nil {
		return err
	}
	revision, _, ok := strings.Cut(ref, "\t")
	if !ok || len(revision) < 12 {
		return fmt.Errorf("invalid Git revision")
	}
	short := revision[:12]
	if revision == current {
		fmt.Printf("Already up to date with main (%s).\n", short)
		return nil
	}
	if check {
		fmt.Printf("Latest main is %s. Run tfe update to install it.\n", short)
		return nil
	}
	tmp, err := os.MkdirTemp("", "tfe-source-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if _, err = command(tmp, "git", "clone", "--quiet", "--depth=1", "--branch", "main", "--single-branch", repo, "source"); err != nil {
		return err
	}
	src := filepath.Join(tmp, "source")
	head, err := command(src, "git", "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if head != revision {
		return fmt.Errorf("main changed during update, retry tfe update")
	}
	stage, err := os.MkdirTemp(filepath.Dir(exe), ".tfe-update-*")
	if err != nil {
		return fmt.Errorf("cannot stage update beside %s: %w", exe, err)
	}
	defer os.RemoveAll(stage)
	candidate := filepath.Join(stage, filepath.Base(exe))
	fmt.Println("Building TFE", short)
	if _, err = command(src, "go", "build", "-trimpath", "-buildvcs=true", "-ldflags", "-X main.version="+short, "-o", candidate, "."); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		// Windows cannot replace a running executable directly.
		old := exe + ".previous"
		if err = os.Rename(exe, old); err != nil {
			return err
		}
		if err = os.Rename(candidate, exe); err != nil {
			if rollback := os.Rename(old, exe); rollback != nil {
				return fmt.Errorf("%w (restore %s manually: %v)", err, old, rollback)
			}
			return err
		}
	} else if err = os.Rename(candidate, exe); err != nil {
		return err
	}
	fmt.Printf("Updated %s to %s.\n", exe, short)
	return nil
}
