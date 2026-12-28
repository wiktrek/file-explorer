package app

import (
	"context"
	"time"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
)

type keybind struct {
	keys        string
	description string
}

type File struct {
	icon string
	// path is relative to model.currentDir (recursive search results can be nested)
	path   string
	isDir  bool
	isLink bool
	// size and modTime are only filled in when sorting by them
	size    int64
	modTime time.Time
}

var keybinds = []keybind{
	{keys: "q", description: "quit"},
	{keys: "enter", description: "open"},
	{keys: "esc", description: "back"},
	{keys: "e", description: "edit here"},
	{keys: "o", description: "$EDITOR"},
	{keys: "O", description: "open with app"},
	{keys: "/", description: "search"},
	{keys: "ctrl+f", description: "search subfolders"},
	{keys: "space", description: "mark"},
	{keys: "n", description: "new (end with / for folder)"},
	{keys: "f2/r", description: "rename"},
	{keys: "d", description: "trash"},
	{keys: "D", description: "delete forever"},
	{keys: "ctrl+c/y", description: "copy"},
	{keys: "ctrl+x/m", description: "cut"},
	{keys: "ctrl+v/p", description: "paste"},
	{keys: "c", description: "copy path"},
	{keys: "s/S", description: "sort/reverse"},
	{keys: ".", description: "hidden files"},
}

type viewState string

const (
	viewDefault       viewState = "default"
	viewConfirmDelete viewState = "confirm"
	viewRename        viewState = "rename"
	viewNew           viewState = "new"
	viewEditor        viewState = "editor"
)

type sortMode int

const (
	sortName sortMode = iota
	sortSize
	sortModified
)

func (s sortMode) String() string {
	return [...]string{"name", "size", "modified"}[s]
}

type listOptions struct {
	columns, ignore bool
	showHidden      bool
	sortBy          sortMode
	reverse         bool
}

type Clipboard struct {
	// absolute paths
	paths []string
	cut   bool
}

type model struct {
	extras
	activeList, passiveList listing
	files                   []File
	cursor                  int
	offset                  int
	currentDir              string
	config                  Config
	sortBy                  sortMode
	reverse                 bool
	viewState               viewState

	// input is shared by search, rename and new
	input     textinput.Model
	search    string
	searching bool
	recursive bool
	// searchID lets us drop results of searches that are already outdated
	searchID     int
	cancelSearch context.CancelFunc

	// marks holds the absolute paths of marked files
	marks     map[string]bool
	clipboard Clipboard

	// deleteTargets are the absolute paths the delete dialog asks about
	deleteTargets   []string
	deletePermanent bool
	// confirmYes is the selected button in the delete dialog
	confirmYes bool

	// op is the running copy/move/delete, nil when idle
	op *operation
	// quitArmed is set after the first q while an operation is running
	quitArmed bool

	previews       map[string]*preview
	previewGen     int
	previewLoading string

	editor       textarea.Model
	editorPath   string
	editorFormat editorFile
	editorDirty  bool
	// editorQuit is set after the first esc with unsaved changes
	editorQuit bool
	// editorOverwrite is set after a save was refused because the file changed on disk
	editorOverwrite bool

	status    string
	statusErr bool
	height    int
	width     int
}

func (m model) listOptions() listOptions {
	return listOptions{columns: m.config.Columns, ignore: m.config.Ignore, showHidden: m.config.showHidden, sortBy: m.sortBy, reverse: m.reverse}
}
