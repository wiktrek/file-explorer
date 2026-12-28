package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

func applyTheme(theme string) {
	switch theme {
	case "mono":
		titleStyle = lipgloss.NewStyle().Bold(true).Reverse(true)
		dirStyle = lipgloss.NewStyle().Bold(true)
		labelStyle = dirStyle
		dimStyle = lipgloss.NewStyle().Faint(true)
		paneStyle = paneStyle.UnsetBorderForeground()
	case "", "terminal":
		return
	default:
		c := lipgloss.Color(theme)
		titleStyle = titleStyle.Background(c)
		dirStyle = dirStyle.Foreground(c)
		labelStyle = labelStyle.Foreground(c)
		paneStyle = paneStyle.BorderForeground(c)
	}
}

func gitOutput(dir string, args ...string) []string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"--no-optional-locks", "-c", "core.fsmonitor=false", "-C", dir}, args...)...)
	data, e := cmd.Output()
	if e != nil {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(data), "\x00"), "\x00")
}

func ignoredPaths(dir string, on, recursive bool) map[string]bool {
	if !on {
		return nil
	}
	paths := map[string]bool{".git": true}
	for _, p := range gitOutput(dir, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory", "--", ".") {
		p = filepath.FromSlash(strings.TrimSuffix(p, "/"))
		if recursive || filepath.Base(p) == p {
			paths[p] = true
		}
	}
	return paths
}

func (m *model) metadata() {
	m.free = available(m.currentDir)
	m.git = nil
	m.gitGen++
}

type gitMsg struct {
	gen  int
	tags map[string]string
}

func gitTags(dir string) map[string]string {
	tags := map[string]string{}
	prefix := ""
	if lines := gitOutput(dir, "rev-parse", "--show-prefix"); len(lines) > 0 {
		prefix = strings.TrimSuffix(lines[0], "\n")
	} else {
		return nil
	}
	for _, line := range gitOutput(dir, "status", "--short", "-z", "--no-renames", "--", ".") {
		if len(line) < 4 {
			continue
		}
		name := filepath.FromSlash(strings.TrimPrefix(strings.TrimSuffix(line[3:], "/"), prefix))
		tag := strings.TrimSpace(line[:2])
		tags[name] = tag
		if first, _, ok := strings.Cut(name, string(filepath.Separator)); ok {
			tags[first] = tag
		}
	}
	return tags
}

func (m model) summary() string {
	s := fmt.Sprintf("%d items", len(m.files))
	var size int64
	if len(m.marks) > 0 {
		for p := range m.marks {
			if f, e := os.Lstat(p); e == nil && !f.IsDir() {
				size += f.Size()
			}
		}
		s += fmt.Sprintf(" · %d marked (%s)", len(m.marks), formatSize(size))
	} else if f, ok := m.selected(); ok && !f.isDir {
		if info, e := os.Lstat(filepath.Join(m.currentDir, f.path)); e == nil {
			s += " · " + formatSize(info.Size())
		}
	}
	if m.free != "" {
		s += " · " + m.free + " free"
	}
	if m.config.Ignore {
		s += " · gitignore"
	}
	return s
}

func grep(ctx context.Context, id int, root, q string, hidden, ignore bool) searchResultMsg {
	r := searchResultMsg{id: id}
	args := []string{"--files-with-matches", "--null", "--smart-case", "--no-config", "--glob", "!.git"}
	if hidden {
		args = append(args, "--hidden")
	}
	if !ignore {
		args = append(args, "--no-ignore")
	}
	cmd := exec.CommandContext(ctx, "rg", append(args, "--", q, ".")...)
	cmd.Dir = root
	data, e := cmd.Output()
	if e != nil && cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 1 {
		return r
	}
	if e != nil {
		r.err = e
		if ex, ok := e.(*exec.ExitError); ok {
			r.err = fmt.Errorf("rg: %s", strings.TrimSpace(string(ex.Stderr)))
		}
		return r
	}
	for _, b := range bytes.Split(data, []byte{0}) {
		if len(b) == 0 {
			continue
		}
		if len(r.files) >= maxSearchResults {
			r.truncated = true
			break
		}
		p := filepath.Clean(string(b))
		r.files = append(r.files, File{path: p, icon: getIcon(filepath.Base(p), false)})
	}
	return r
}
