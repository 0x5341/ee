package engine

import "strings"

type State struct {
	Mode   Mode
	Buffer []rune
	Cursor int
	Dirty  bool
}

func NewState() State {
	return State{
		Mode:   ModeInsert,
		Buffer: []rune{},
		Cursor: 0,
		Dirty:  false,
	}
}

func (s *State) SetText(text string) {
	s.Buffer = []rune(text)
	if s.Cursor > len(s.Buffer) {
		s.Cursor = len(s.Buffer)
	}
	s.Dirty = false
}

func (s State) Text() string {
	return string(s.Buffer)
}

func (s State) Lines() []string {
	lines := strings.Split(s.Text(), "\n")
	if len(lines) == 0 {
		return []string{""}
	}
	return lines
}

func (s *State) InsertRune(r rune) {
	if s.Cursor < 0 {
		s.Cursor = 0
	}
	if s.Cursor > len(s.Buffer) {
		s.Cursor = len(s.Buffer)
	}

	s.Buffer = append(s.Buffer[:s.Cursor], append([]rune{r}, s.Buffer[s.Cursor:]...)...)
	s.Cursor++
	s.Dirty = true
}

func (s *State) Backspace() {
	if s.Cursor == 0 || len(s.Buffer) == 0 {
		return
	}
	start := s.Cursor - 1
	s.Buffer = append(s.Buffer[:start], s.Buffer[s.Cursor:]...)
	s.Cursor--
	s.Dirty = true
}

func (s *State) MoveLeft() {
	if s.Cursor > 0 {
		s.Cursor--
	}
}

func (s *State) MoveRight() {
	if s.Cursor < len(s.Buffer) {
		s.Cursor++
	}
}

func (s *State) MoveUp() {
	line, col := s.cursorLineColZeroBased()
	if line == 0 {
		return
	}
	s.Cursor = s.lineColToIndex(line-1, col)
}

func (s *State) MoveDown() {
	line, col := s.cursorLineColZeroBased()
	lines := s.lineRuneSlices()
	if line >= len(lines)-1 {
		return
	}
	s.Cursor = s.lineColToIndex(line+1, col)
}

func (s State) CursorLineCol() (line int, col int) {
	line, col = s.cursorLineColZeroBased()
	return line + 1, col + 1
}

func (s State) cursorLineColZeroBased() (line int, col int) {
	if s.Cursor < 0 {
		return 0, 0
	}
	if s.Cursor > len(s.Buffer) {
		return 0, 0
	}

	line = 0
	col = 0
	for i := 0; i < s.Cursor; i++ {
		if s.Buffer[i] == '\n' {
			line++
			col = 0
			continue
		}
		col++
	}
	return line, col
}

func (s State) lineRuneSlices() [][]rune {
	lines := [][]rune{{}}
	for _, r := range s.Buffer {
		if r == '\n' {
			lines = append(lines, []rune{})
			continue
		}
		lines[len(lines)-1] = append(lines[len(lines)-1], r)
	}
	return lines
}

func (s State) lineColToIndex(line, col int) int {
	lines := s.lineRuneSlices()
	if line < 0 {
		return 0
	}
	if line >= len(lines) {
		return len(s.Buffer)
	}

	if col < 0 {
		col = 0
	}
	if col > len(lines[line]) {
		col = len(lines[line])
	}

	index := 0
	for i := 0; i < line; i++ {
		index += len(lines[i]) + 1
	}
	index += col
	if index > len(s.Buffer) {
		return len(s.Buffer)
	}
	return index
}
