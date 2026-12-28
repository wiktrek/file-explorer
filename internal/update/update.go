// Package update builds TFE from stable Git tags outside the user's checkout.
package update

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"golang.org/x/mod/semver"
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

func Run(check, force bool) error {
	exe, err := executable()
	if err != nil {
		return err
	}
	dirty := false
	if b, ok := debug.ReadBuildInfo(); ok {
		for _, v := range b.Settings {
			if v.Key == "vcs.modified" && v.Value == "true" {
				dirty = true
			}
		}
	}
	if dirty {
		fmt.Fprintln(os.Stderr, "Warning: installed build includes local changes. Replacing it discards those changes from the executable.")
	}
	return install(repository, exe, Revision(), check, force, dirty)
}
func executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

func command(dir, name string, args ...string) (string, error) {
	timeout := 45 * time.Second
	if name == "go" {
		timeout = 5 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = 2 * time.Second
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH, "GOWORK=off", "GIT_TERMINAL_PROMPT=0")
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return "", fmt.Errorf("%s %s timed out after %s", name, args[0], timeout)
	}
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", name, args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}

// Annotated tags advertise both a tag object and a peeled commit (^{}).
// Compare complete stable versions numerically, preferring v-prefixed ties.
func latestTag(refs string) (string, string) {
	commits := map[string]string{}
	var best, version string
	for line := range strings.SplitSeq(refs, "\n") {
		hash, ref, ok := strings.Cut(line, "\t")
		if !ok || !strings.HasPrefix(ref, "refs/tags/") {
			continue
		}
		name, peeled := strings.CutSuffix(strings.TrimPrefix(ref, "refs/tags/"), "^{}")
		v := "v" + strings.TrimPrefix(name, "v")
		if !semver.IsValid(v) || semver.Canonical(v) != v || semver.Prerelease(v) != "" {
			continue
		}
		if peeled || commits[name] == "" {
			commits[name] = hash
		}
		if cmp := semver.Compare(v, version); cmp > 0 || cmp == 0 && name == v {
			best, version = name, v
		}
	}
	return best, commits[best]
}

func run(repo, exe, current string, check bool) error {
	return install(repo, exe, current, check, false, false)
}
func install(repo, exe, current string, check, force, dirty bool) error {
	fmt.Println("Checking stable tags at", repo)
	refs, err := command(os.TempDir(), "git", "ls-remote", "--tags", repo)
	if err != nil {
		return err
	}
	tag, revision := latestTag(refs)
	if tag == "" {
		fmt.Println("No stable version tags found. Installation unchanged.")
		return nil
	}
	if revision == current && !force {
		fmt.Printf("Already up to date (%s).\n", tag)
		return nil
	}
	if check {
		fmt.Printf("Latest stable tag is %s. Run tfe update to install it.\n", tag)
		return nil
	}
	if dirty && !force {
		return fmt.Errorf("local build retained. Use tfe update --force to replace it")
	}
	tmp, err := os.MkdirTemp("", "tfe-source-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if _, err = command(tmp, "git", "clone", "--quiet", "--branch", tag, "--single-branch", repo, "source"); err != nil {
		return err
	}
	src := filepath.Join(tmp, "source")
	head, err := command(src, "git", "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if head != revision {
		return fmt.Errorf("release tag changed during update, retry tfe update")
	}
	if current != "" && current != head {
		if _, e := command(src, "git", "merge-base", "--is-ancestor", current, head); e != nil {
			if !force {
				return fmt.Errorf("installed revision is ahead of the latest tag or unrelated. Use tfe update --force to replace it")
			}
			fmt.Fprintln(os.Stderr, "Warning: replacing a newer or unrelated build")
		}
	}
	stage, err := os.MkdirTemp(filepath.Dir(exe), ".tfe-update-*")
	if err != nil {
		return fmt.Errorf("cannot stage update beside %s: %w", exe, err)
	}
	defer os.RemoveAll(stage)
	candidate := filepath.Join(stage, filepath.Base(exe))
	fmt.Println("Building TFE", tag)
	if _, err = command(src, "go", "build", "-trimpath", "-buildvcs=true", "-ldflags", "-X main.version="+tag, "-o", candidate, "."); err != nil {
		return err
	}
	if err = replace(exe, candidate, stage); err != nil {
		return err
	}
	fmt.Printf("Updated %s to %s. Run tfe rollback to undo.\n", exe, tag)
	return nil
}

func replace(exe, candidate, stage string) error {
	backup := exe + ".previous"
	if runtime.GOOS == "windows" {
		if err := os.Rename(exe, backup); err != nil {
			return err
		}
		if err := os.Rename(candidate, exe); err != nil {
			if restore := os.Rename(backup, exe); restore != nil {
				return fmt.Errorf("%w; restore %s manually: %v", err, backup, restore)
			}
			return err
		}
		return nil
	}
	saved := filepath.Join(stage, "previous")
	if err := os.Link(exe, saved); err != nil {
		return err
	}
	if err := os.Rename(saved, backup); err != nil {
		return err
	}
	return os.Rename(candidate, exe)
}

func Rollback() error {
	exe, err := executable()
	if err != nil {
		return err
	}
	return rollback(exe)
}
func rollback(exe string) error {
	backup := exe + ".previous"
	info, err := os.Lstat(backup)
	if os.IsNotExist(err) {
		return fmt.Errorf("no previous build saved by tfe update")
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("invalid backup %s", backup)
	}
	stage, err := os.MkdirTemp(filepath.Dir(exe), ".tfe-rollback-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	candidate := filepath.Join(stage, filepath.Base(exe))
	if err = os.Link(backup, candidate); err != nil {
		return err
	}
	if err = replace(exe, candidate, stage); err != nil {
		return err
	}
	fmt.Println("Restored previous TFE build.")
	return nil
}
