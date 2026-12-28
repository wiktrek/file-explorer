package app

import (
	"cmp"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

type historyData struct {
	Epoch  int64
	Undo   [][]change
	Visits map[string]int
}

func (m *model) pushUndo(batch []change) {
	if len(batch) == 0 {
		return
	}
	for _, c := range batch {
		if c.InfoPath == "" && c.Original != "" {
			m.relocateVisits(c.Original, c.Path)
		}
	}
	m.undo = append(m.undo, batch)
	if len(m.undo) > 50 {
		m.undo = m.undo[len(m.undo)-50:]
	}
}
func historyPath() string {
	if p := sessionPath(); p != "" {
		return filepath.Join(filepath.Dir(p), "history.json")
	}
	return ""
}
func (m *model) readHistory(path string) error {
	data, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	var h historyData
	if e = json.Unmarshal(data, &h); e != nil {
		return e
	}
	m.shared.base = h
	m.undo = slices.Clone(h.Undo)
	if h.Visits != nil {
		m.visits = maps.Clone(h.Visits)
	}
	return nil
}
func (m model) writeHistory(path string) error {
	data, e := json.Marshal(historyData{Undo: m.undo, Visits: m.visits})
	if e != nil {
		return e
	}
	return writePrivate(path, data)
}
func (m model) frequent() []string {
	var dirs []string
	for dir := range m.visits {
		if dir != m.currentDir {
			dirs = append(dirs, dir)
		}
	}
	slices.SortFunc(dirs, func(a, b string) int {
		if n := cmp.Compare(m.visits[b], m.visits[a]); n != 0 {
			return n
		}
		return cmp.Compare(a, b)
	})
	return dirs
}
