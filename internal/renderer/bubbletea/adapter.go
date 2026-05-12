package bubbletea

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/0x5341/ee/internal/engine"
)

type Adapter struct {
	editor *engine.Editor
}

func NewAdapter(editor *engine.Editor) *Adapter {
	return &Adapter{
		editor: editor,
	}
}

func (a *Adapter) Run(ctx context.Context) error {
	program := tea.NewProgram(newModel(a.editor), tea.WithContext(ctx))
	_, err := program.Run()
	return err
}

type model struct {
	editor *engine.Editor
	err    error
}

func newModel(editor *engine.Editor) model {
	return model{
		editor: editor,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if err := m.handleKey(msg); err != nil {
			m.err = err
			return m, tea.Quit
		}
		if m.editor.ShouldQuit() {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	if m.err != nil {
		view := tea.NewView(fmt.Sprintf("error: %v\n", m.err))
		view.AltScreen = true
		return view
	}

	lines := m.editor.Lines()
	if len(lines) == 0 {
		lines = []string{""}
	}
	content := strings.Join(lines, "\n")

	line, col := m.editor.CursorLineCol()
	status := fmt.Sprintf("\n-- %s | %d:%d --", m.editor.Mode(), line, col)
	view := tea.NewView(content + status)
	view.AltScreen = true
	return view
}

func (m model) handleKey(msg tea.KeyPressMsg) error {
	key := msg.String()

	var event engine.KeyEvent
	switch key {
	case "esc":
		event = engine.KeyEvent{Type: engine.KeyEsc}
	case "ctrl+q":
		event = engine.KeyEvent{Type: engine.KeyCtrlQ}
	case "backspace":
		event = engine.KeyEvent{Type: engine.KeyBackspace}
	case "enter":
		event = engine.KeyEvent{Type: engine.KeyEnter}
	case "left":
		event = engine.KeyEvent{Type: engine.KeyLeft}
	case "right":
		event = engine.KeyEvent{Type: engine.KeyRight}
	case "up":
		event = engine.KeyEvent{Type: engine.KeyUp}
	case "down":
		event = engine.KeyEvent{Type: engine.KeyDown}
	default:
		if msg.Text == "" {
			return nil
		}
		for _, r := range msg.Text {
			if err := m.editor.HandleKey(engine.KeyEvent{
				Type: engine.KeyRune,
				Rune: r,
			}); err != nil {
				return err
			}
		}
		return nil
	}

	return m.editor.HandleKey(event)
}
