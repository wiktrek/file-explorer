package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/fsnotify/fsnotify"
)

type workspace struct {
	gitDir             string
	other              *location
	otherFiles         []File
	right, diff, dirty bool
	watcher            *fsnotify.Watcher
}

func (m model) here() location {
	return location{m.currentDir, m.selectedName(), m.back, m.forward}
}

func (m *model) closeOther() {
	if m.passiveList.cancel != nil {
		m.passiveList.cancel()
	}
	m.passiveList = listing{generation: m.passiveList.generation + 1}
	m.other = nil
	m.otherFiles = nil
	m.right = false
}

func (m *model) reloadOther() {
	if m.other == nil {
		return
	}
	files, err := m.passiveList.open(m.other.dir, m.listOptions(), true)
	if err != nil {
		m.closeOther()
		m.setError(err)
		return
	}
	m.otherFiles = files
}

func (m *model) focusOther() {
	if m.other == nil {
		return
	}
	prev, dest := m.here(), *m.other
	m.travel = true
	m.loadDir(dest.dir)
	m.travel = false
	if m.statusErr {
		return
	}
	m.back, m.forward = dest.back, dest.forward
	m.selectName(dest.name)
	m.other = &prev
	m.right = !m.right
	m.reloadOther()
}

type changedMsg struct {
	paths map[string]bool
	all   bool
}

func (m *model) syncWatches() {
	if m.watcher == nil {
		return
	}
	dirs := []string{m.currentDir}
	if m.other != nil && m.other.dir != m.currentDir {
		dirs = append(dirs, m.other.dir)
	}
	if m.gitDir != "" && !slices.Contains(dirs, m.gitDir) {
		dirs = append(dirs, m.gitDir)
	}
	old := m.watcher.WatchList()
	for _, d := range old {
		if !slices.Contains(dirs, d) {
			m.watcher.Remove(d)
		}
	}
	for _, d := range dirs {
		if !slices.Contains(old, d) {
			if err := m.watcher.Add(d); err != nil {
				m.setError(err)
			}
		}
	}
}

func waitChange(w *fsnotify.Watcher) tea.Cmd {
	if w == nil {
		return nil
	}
	return func() tea.Msg {
		msg := changedMsg{paths: map[string]bool{}}
		select {
		case ev, ok := <-w.Events:
			if len(msg.paths) < 512 {
				msg.paths[ev.Name] = true
			} else {
				msg.all = true
			}
			if !ok {
				return nil
			}
		case _, ok := <-w.Errors:
			msg.all = true
			if !ok {
				return nil
			}
		}
		// Coalesce bursts from builds and large transfers.
		timer := time.NewTimer(150 * time.Millisecond)
		defer timer.Stop()
		for {
			select {
			case ev, ok := <-w.Events:
				if len(msg.paths) < 512 {
					msg.paths[ev.Name] = true
				} else {
					msg.all = true
				}
				if !ok {
					return nil
				}
			case _, ok := <-w.Errors:
				msg.all = true
				if !ok {
					return nil
				}
			case <-timer.C:
				return msg
			}
		}
	}
}

type savedLocation struct{ Dir, Name string }
type session struct {
	Tabs                     []savedLocation
	Active, Split            int
	HidePreview, Right, Diff bool
	Other                    *savedLocation
}

func sessionPath() string {
	if p := bookmarkFile(); p != "" {
		return filepath.Join(filepath.Dir(p), "session.json")
	}
	return ""
}

func (m model) saveSession(path string) error {
	s := session{Active: m.tab, Split: m.split, HidePreview: m.noPreview, Right: m.right, Diff: m.diff}
	for _, l := range slices.Insert(slices.Clone(m.tabs), m.tab, m.here()) {
		s.Tabs = append(s.Tabs, savedLocation{l.dir, l.name})
	}
	if m.other != nil {
		s.Other = &savedLocation{m.other.dir, m.other.name}
	}
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return writePrivate(path, data)
}

func writePrivate(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".tfe-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func (m *model) restoreSession(path string) {
	var s session
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &s) != nil {
		return
	}
	var tabs []location
	active := 0
	for i, l := range s.Tabs {
		if ok, _ := isDirectory(l.Dir); !ok {
			continue
		}
		if i == s.Active {
			active = len(tabs)
		}
		tabs = append(tabs, location{dir: l.Dir, name: l.Name})
	}
	if len(tabs) == 0 {
		return
	}
	dest := tabs[active]
	m.travel = true
	m.loadDir(dest.dir)
	m.travel = false
	if m.statusErr {
		return
	}
	m.selectName(dest.name)
	m.tabs = slices.Delete(tabs, active, active+1)
	m.tab = active
	m.split = max(25, min(75, s.Split))
	m.noPreview, m.diff = s.HidePreview, s.Diff
	if s.Other != nil {
		if ok, _ := isDirectory(s.Other.Dir); ok {
			m.other = &location{dir: s.Other.Dir, name: s.Other.Name}
			m.right = s.Right
			m.reloadOther()
		}
	}
}
