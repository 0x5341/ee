package engine

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

var ErrNoFilePath = errors.New("no file path set")

type Config struct {
	Leader rune
}

type Editor struct {
	state           State
	filePath        string
	leader          rune
	shouldQuit      bool
	bindings        map[Mode][]Binding
	pendingSequence []KeyEvent
	pendingLabels   []string
}

func New(cfg Config) (*Editor, error) {
	leader := cfg.Leader
	if leader == 0 {
		leader = ' '
	}
	if leader == '\n' || leader == '\r' {
		return nil, errors.New("leader key cannot be a newline")
	}

	editor := &Editor{
		state:    NewState(),
		leader:   leader,
		bindings: map[Mode][]Binding{},
	}

	if err := editor.registerDefaultBindings(); err != nil {
		return nil, err
	}
	return editor, nil
}

func (e *Editor) Mode() Mode {
	return e.state.Mode
}

func (e *Editor) Lines() []string {
	return e.state.Lines()
}

func (e *Editor) CursorLineCol() (line int, col int) {
	return e.state.CursorLineCol()
}

func (e *Editor) ShouldQuit() bool {
	return e.shouldQuit
}

func (e *Editor) Dirty() bool {
	return e.state.Dirty
}

func (e *Editor) Text() string {
	return e.state.Text()
}

func (e *Editor) FilePath() string {
	return e.filePath
}

func (e *Editor) HandleKey(event KeyEvent) error {
	handled, err := e.handleModeBinding(event)
	if err != nil {
		return err
	}
	if handled {
		return nil
	}

	e.clearPendingSequence()

	if e.state.Mode == ModeInsert && event.Type == KeyRune {
		e.state.InsertRune(event.Rune)
	}
	return nil
}

func (e *Editor) Open(path string) error {
	cleanPath := filepath.Clean(path)
	data, err := os.ReadFile(cleanPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			e.filePath = cleanPath
			e.state.SetText("")
			e.state.Mode = ModeInsert
			return nil
		}
		return err
	}

	e.filePath = cleanPath
	e.state.SetText(string(data))
	e.state.Mode = ModeInsert
	e.clearPendingSequence()
	e.shouldQuit = false
	return nil
}

func (e *Editor) Save() error {
	if e.filePath == "" {
		return ErrNoFilePath
	}
	if err := os.WriteFile(e.filePath, []byte(e.state.Text()), 0o644); err != nil {
		return err
	}
	e.state.Dirty = false
	return nil
}

func (e *Editor) SaveAs(path string) error {
	e.filePath = filepath.Clean(path)
	return e.Save()
}

func (e *Editor) DisplayFilePath() string {
	if strings.TrimSpace(e.filePath) == "" {
		return "[No Name]"
	}
	return e.filePath
}

func (e *Editor) RegisterKeyBinding(binding Binding) error {
	return addBinding(e.bindings, binding)
}

func (e *Editor) KeymapEntries(mode Mode) []KeymapEntry {
	return keymapEntries(e.bindings[mode], e.leader)
}

func (e *Editor) PendingSequence() string {
	return strings.Join(e.pendingLabels, " ")
}

func (e *Editor) handleModeBinding(event KeyEvent) (bool, error) {
	bindings := e.bindings[e.state.Mode]
	if len(bindings) == 0 {
		return false, nil
	}

	candidate := make([]KeyEvent, 0, len(e.pendingSequence)+1)
	candidate = append(candidate, e.pendingSequence...)
	candidate = append(candidate, event)

	var prefixBinding *Binding
	var exactBinding *Binding
	for i := range bindings {
		binding := &bindings[i]
		if !binding.matchesPrefix(candidate) {
			continue
		}
		if prefixBinding == nil {
			prefixBinding = binding
		}
		if len(binding.Sequence) == len(candidate) {
			exactBinding = binding
			break
		}
	}

	if exactBinding != nil {
		e.clearPendingSequence()
		if err := exactBinding.Handler(e); err != nil {
			return false, err
		}
		e.clearPendingSequence()
		return true, nil
	}

	if prefixBinding != nil {
		e.pendingSequence = candidate
		e.pendingLabels = prefixBinding.labelsUntil(len(candidate), e.leader)
		return true, nil
	}

	return false, nil
}

func (e *Editor) clearPendingSequence() {
	if len(e.pendingSequence) == 0 && len(e.pendingLabels) == 0 {
		return
	}
	e.pendingSequence = nil
	e.pendingLabels = nil
}

func (e *Editor) registerDefaultBindings() error {
	for _, binding := range defaultBindings(e.leader) {
		if err := e.RegisterKeyBinding(binding); err != nil {
			return err
		}
	}
	return nil
}
