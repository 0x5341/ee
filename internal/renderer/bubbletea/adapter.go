package bubbletea

import (
	"context"
	"fmt"
	"os"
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
	editor                *engine.Editor
	err                   error
	width                 int
	height                int
	disableTerminalCursor bool
}

func newModel(editor *engine.Editor) model {
	return model{
		editor:                editor,
		disableTerminalCursor: os.Getenv("EE_DISABLE_TERM_CURSOR") == "1",
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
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
	width := m.width
	if width <= 0 {
		width = 80
	}
	height := m.height
	if height <= 0 {
		height = 24
	}

	if m.err != nil {
		view := tea.NewView(padOrTrimRight(fmt.Sprintf("error: %v", m.err), width))
		view.AltScreen = true
		return view
	}

	contentRows := height - 1
	if contentRows <= 0 {
		contentRows = 1
	}

	lines := m.renderBuffer(width, contentRows)
	cursorY, cursorX := m.cursorPosition(contentRows, width)

	pending := m.editor.PendingSequence()
	if pending != "" {
		popup := m.buildKeymapPopup(width, m.editor.Mode(), pending)
		overlayBottomRight(lines, popup)
	}

	status := m.renderStatusBar(width)
	content := strings.Join(lines, "\n") + "\n" + status

	view := tea.NewView(content)
	view.AltScreen = true
	if !m.disableTerminalCursor {
		cursor := tea.NewCursor(cursorX, cursorY)
		cursor.Shape = tea.CursorBar
		cursor.Blink = false
		view.Cursor = cursor
	}
	return view
}

func (m model) renderBuffer(width int, rows int) []string {
	editorLines := m.editor.Lines()
	if len(editorLines) == 0 {
		editorLines = []string{""}
	}

	lines := make([]string, rows)
	for i := 0; i < rows; i++ {
		if i < len(editorLines) {
			lines[i] = padOrTrimRight(editorLines[i], width)
			continue
		}
		lines[i] = strings.Repeat(" ", width)
	}

	if m.disableTerminalCursor {
		y, x := m.cursorPosition(rows, width)
		lines[y] = overlayRune(lines[y], x, '|')
	}
	return lines
}

func (m model) renderStatusBar(width int) string {
	line, col := m.editor.CursorLineCol()
	dirty := ""
	if m.editor.Dirty() {
		dirty = "*"
	}
	status := fmt.Sprintf(" %s  %d:%d  %s%s ", m.editor.Mode(), line, col, m.editor.DisplayFilePath(), dirty)
	return padOrTrimRight(status, width)
}

func (m model) cursorPosition(rows int, width int) (y int, x int) {
	line, col := m.editor.CursorLineCol()
	y = line - 1
	x = col - 1

	if y < 0 {
		y = 0
	}
	if x < 0 {
		x = 0
	}
	if y >= rows {
		y = rows - 1
	}
	if x >= width {
		x = width - 1
	}
	return y, x
}

func (m model) buildKeymapPopup(width int, mode engine.Mode, pending string) []string {
	entries := m.editor.KeymapEntries(mode)
	if len(entries) == 0 {
		return nil
	}

	lines := make([]string, 0, len(entries)+3)
	lines = append(lines, fmt.Sprintf("keymap [%s]", mode))
	lines = append(lines, "pending: "+pending)
	for _, entry := range entries {
		lines = append(lines, fmt.Sprintf("%s -> %s", entry.Sequence, entry.Description))
	}

	maxLine := 0
	for _, line := range lines {
		if len([]rune(line)) > maxLine {
			maxLine = len([]rune(line))
		}
	}
	if maxLine > width-2 {
		maxLine = width - 2
	}
	if maxLine < 1 {
		return nil
	}

	out := make([]string, 0, len(lines)+2)
	border := "+" + strings.Repeat("-", maxLine+2) + "+"
	out = append(out, border)
	for _, line := range lines {
		out = append(out, "| "+padOrTrimRight(line, maxLine)+" |")
	}
	out = append(out, border)
	return out
}

func overlayBottomRight(target []string, popup []string) {
	if len(target) == 0 || len(popup) == 0 {
		return
	}

	if len(popup) > len(target) {
		popup = popup[len(popup)-len(target):]
	}

	startY := len(target) - len(popup)
	for i := range popup {
		row := []rune(target[startY+i])
		overlay := []rune(popup[i])
		if len(overlay) > len(row) {
			overlay = overlay[len(overlay)-len(row):]
		}
		startX := len(row) - len(overlay)
		if startX < 0 {
			startX = 0
		}
		copy(row[startX:], overlay)
		target[startY+i] = string(row)
	}
}

func overlayRune(line string, index int, r rune) string {
	runes := []rune(line)
	if len(runes) == 0 {
		return line
	}
	if index < 0 {
		index = 0
	}
	if index >= len(runes) {
		index = len(runes) - 1
	}
	runes[index] = r
	return string(runes)
}

func padOrTrimRight(s string, width int) string {
	if width <= 0 {
		return ""
	}

	runes := []rune(s)
	if len(runes) > width {
		return string(runes[:width])
	}
	if len(runes) < width {
		return s + strings.Repeat(" ", width-len(runes))
	}
	return s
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
