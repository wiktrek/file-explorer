package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gofrs/flock"
)

type historyState struct {
	path string
	base historyData
}
type saveTick time.Time

func saveTimer() tea.Cmd {
	return tea.Tick(15*time.Second, func(t time.Time) tea.Msg { return saveTick(t) })
}

func withHistory(path string, fn func(*historyData) error) error {
	if path == "" {
		return fmt.Errorf("history location unavailable")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	lock := flock.New(path + ".lock")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	ok, err := lock.TryLockContext(ctx, 20*time.Millisecond)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("history busy")
	}
	defer lock.Unlock()
	data, err := os.ReadFile(path)
	h := historyData{Visits: map[string]int{}}
	if err == nil {
		if err = json.Unmarshal(data, &h); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if h.Visits == nil {
		h.Visits = map[string]int{}
	}
	if err := fn(&h); err != nil {
		return err
	}
	previous := data
	data, err = json.Marshal(h)
	if err != nil {
		return err
	}
	if bytes.Equal(previous, data) {
		return nil
	}
	return writePrivate(path, data)
}

func batchKey(batch []change) string { b, _ := json.Marshal(batch); return string(b) }
func batchSet(groups [][]change) map[string]bool {
	keys := map[string]bool{}
	for _, g := range groups {
		keys[batchKey(g)] = true
	}
	return keys
}
func (m *model) saveShared() error {
	base := m.shared.base
	var merged historyData
	err := withHistory(m.shared.path, func(h *historyData) error {
		if h.Epoch == base.Epoch {
			for dir, n := range m.visits {
				h.Visits[dir] += n - base.Visits[dir]
			}
			for dir, n := range base.Visits {
				if _, ok := m.visits[dir]; !ok {
					h.Visits[dir] -= n
				}
				if h.Visits[dir] <= 0 {
					delete(h.Visits, dir)
				}
			}
			old, local := batchSet(base.Undo), batchSet(m.undo)
			h.Undo = slices.DeleteFunc(h.Undo, func(batch []change) bool { k := batchKey(batch); return old[k] && !local[k] })
			for _, batch := range m.undo {
				if !old[batchKey(batch)] {
					h.Undo = append(h.Undo, batch)
				}
			}
			if len(h.Undo) > 50 {
				h.Undo = h.Undo[len(h.Undo)-50:]
			}
		}
		merged = *h
		return nil
	})
	if err == nil {
		m.shared.base = merged
		m.visits = maps.Clone(merged.Visits)
		m.undo = slices.Clone(merged.Undo)
	}
	return err
}
func (m *model) relocateVisits(from, to string) {
	if from == "" || from == to {
		return
	}
	for dir, n := range maps.Clone(m.visits) {
		if !isInside(dir, from) {
			continue
		}
		rel, err := filepath.Rel(from, dir)
		if err != nil {
			continue
		}
		delete(m.visits, dir)
		m.visits[filepath.Join(to, rel)] += n
	}
}
func (m *model) pruneVisits() {
	for dir := range m.visits {
		st, err := os.Stat(dir)
		if os.IsNotExist(err) || err == nil && !st.IsDir() {
			delete(m.visits, dir)
		}
	}
}
