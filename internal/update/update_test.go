package update

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestUpdateFromGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip(err)
	}
	repo := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		out, err := command(repo, "git", args...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0755); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-b", "main")
	commit := func() {
		git("add", ".")
		git("-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-m", "fixture")
	}
	write(filepath.Join(repo, "go.mod"), "module example.com/tfe\n\ngo 1.24\n")
	source := filepath.Join(repo, "main.go")
	write(source, "package main\nimport \"fmt\"\nvar version string\nfunc main(){fmt.Print(version)}\n")
	commit()
	head := git("rev-parse", "HEAD")
	exe := filepath.Join(t.TempDir(), "tfe.exe")
	write(exe, "old")
	if err := install(repo, exe, "", false, true, false); err != nil {
		t.Fatal(err)
	}
	git("tag", "v1.9.0")
	git("-c", "user.name=Test", "-c", "user.email=test@example.com", "tag", "-a", "v1.10.0", "-m", "release")
	write(source, "invalid program")
	commit()
	git("tag", "v2.0.0-rc.1")
	git("tag", "nightly")
	for _, test := range []struct {
		rev   string
		check bool
	}{{"", true}, {head, false}} {
		if err := run(repo, exe, test.rev, test.check); err != nil {
			t.Fatal(err)
		}
		if data, _ := os.ReadFile(exe); string(data) != "old" {
			t.Fatal("unexpected replacement")
		}
	}
	if err := run(repo, exe, "", false); err != nil {
		t.Fatal(err)
	}
	verify := func() {
		t.Helper()
		out, err := exec.Command(exe).Output()
		if err != nil || string(out) != "v1.10.0" {
			t.Fatal(string(out), err)
		}
	}
	verify()
	if err := rollback(exe); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(exe); string(data) != "old" {
		t.Fatal("rollback failed")
	}
	if err := install(repo, exe, head, false, true, true); err != nil {
		t.Fatal(err)
	}
	verify()
	if err := install(repo, exe, "local", false, false, true); err == nil {
		t.Fatal("dirty build replaced")
	}
	if err := run(repo, exe, head, false); err != nil {
		t.Fatal(err)
	}
	git("tag", "1.11.0")
	if err := run(repo, exe, head, false); err == nil {
		t.Fatal("broken build installed")
	}
	verify()
}
