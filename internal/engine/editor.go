package engine

import (
	"errors"
	"os"
	"path/filepath"
)

var ErrNoFilePath = errors.New("no file path set")

type Config struct {
	Leader rune
}

type Editor struct {
	state         State
	filePath      string
	leader        rune
	leaderPending bool
	shouldQuit    bool
}

func New(cfg Config) (*Editor, error) {
	leader := cfg.Leader
	if leader == 0 {
		leader = ' '
	}
	if leader == '\n' || leader == '\r' {
		return nil, errors.New("leader key cannot be a newline")
	}

	return &Editor{
		state:  NewState(),
		leader: leader,
	}, nil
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

func (e *Editor) Text() string {
	return e.state.Text()
}

func (e *Editor) FilePath() string {
	return e.filePath
}

func (e *Editor) HandleKey(event KeyEvent) error {
	switch e.state.Mode {
	case ModeInsert:
		e.handleInsertModeKey(event)
	case ModeEdit:
		e.handleEditModeKey(event)
	case ModeUI:
		e.handleUIModeKey(event)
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
	e.leaderPending = false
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

func (e *Editor) handleInsertModeKey(event KeyEvent) {
	switch event.Type {
	case KeyEsc:
		e.state.Mode = ModeEdit
		e.leaderPending = false
	case KeyRune:
		e.state.InsertRune(event.Rune)
	case KeyEnter:
		e.state.InsertRune('\n')
	case KeyBackspace:
		e.state.Backspace()
	case KeyLeft:
		e.state.MoveLeft()
	case KeyRight:
		e.state.MoveRight()
	case KeyUp:
		e.state.MoveUp()
	case KeyDown:
		e.state.MoveDown()
	}
}

func (e *Editor) handleEditModeKey(event KeyEvent) {
	if event.Type == KeyRune {
		if e.leaderPending {
			e.leaderPending = false
			if event.Rune == 'u' {
				e.state.Mode = ModeUI
			}
			return
		}

		if event.Rune == 'i' {
			e.state.Mode = ModeInsert
			return
		}
		if event.Rune == e.leader {
			e.leaderPending = true
			return
		}
	}

	switch event.Type {
	case KeyLeft:
		e.state.MoveLeft()
	case KeyRight:
		e.state.MoveRight()
	case KeyUp:
		e.state.MoveUp()
	case KeyDown:
		e.state.MoveDown()
	}
}

func (e *Editor) handleUIModeKey(event KeyEvent) {
	switch event.Type {
	case KeyCtrlQ:
		e.shouldQuit = true
	case KeyEsc:
		e.state.Mode = ModeEdit
	}
}
