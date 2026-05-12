package engine

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type BindingHandler func(*Editor) error

type KeyStroke struct {
	Type  KeyType
	Rune  rune
	Label string
}

type Binding struct {
	Mode        Mode
	Sequence    []KeyStroke
	Description string
	Handler     BindingHandler
}

type KeymapEntry struct {
	Sequence    string
	Description string
}

func (b Binding) validate() error {
	if b.Mode == "" {
		return errors.New("binding mode is required")
	}
	if len(b.Sequence) == 0 {
		return errors.New("binding sequence is required")
	}
	if b.Handler == nil {
		return errors.New("binding handler is required")
	}
	for i := range b.Sequence {
		if b.Sequence[i].Type == KeyRune && b.Sequence[i].Rune == 0 {
			return fmt.Errorf("binding sequence index %d has empty rune", i)
		}
	}
	return nil
}

func (b Binding) matchesPrefix(events []KeyEvent) bool {
	if len(events) > len(b.Sequence) {
		return false
	}
	for i := range events {
		if !b.Sequence[i].matches(events[i]) {
			return false
		}
	}
	return true
}

func (b Binding) labelsUntil(length int, leader rune) []string {
	if length <= 0 {
		return nil
	}
	if length > len(b.Sequence) {
		length = len(b.Sequence)
	}

	labels := make([]string, 0, length)
	for _, stroke := range b.Sequence[:length] {
		labels = append(labels, stroke.displayLabel(leader))
	}
	return labels
}

func (b Binding) displaySequence(leader rune) string {
	labels := b.labelsUntil(len(b.Sequence), leader)
	return strings.Join(labels, " ")
}

func (s KeyStroke) matches(event KeyEvent) bool {
	if s.Type != event.Type {
		return false
	}
	if s.Type != KeyRune {
		return true
	}
	return s.Rune == event.Rune
}

func (s KeyStroke) displayLabel(leader rune) string {
	if s.Label != "" {
		return s.Label
	}

	switch s.Type {
	case KeyEsc:
		return "<esc>"
	case KeyCtrlQ:
		return "<ctrl-q>"
	case KeyBackspace:
		return "<backspace>"
	case KeyEnter:
		return "<enter>"
	case KeyLeft:
		return "<left>"
	case KeyRight:
		return "<right>"
	case KeyUp:
		return "<up>"
	case KeyDown:
		return "<down>"
	case KeyRune:
		if s.Rune == leader {
			return "<leader>"
		}
		if s.Rune == ' ' {
			return "<space>"
		}
		return string(s.Rune)
	default:
		return "<unknown>"
	}
}

func runeKey(r rune) KeyStroke {
	return KeyStroke{
		Type: KeyRune,
		Rune: r,
	}
}

func key(typeID KeyType) KeyStroke {
	return KeyStroke{
		Type: typeID,
	}
}

func defaultBindings(leader rune) []Binding {
	return []Binding{
		{
			Mode:        ModeInsert,
			Sequence:    []KeyStroke{key(KeyEsc)},
			Description: "switch to edit mode",
			Handler: func(e *Editor) error {
				e.state.Mode = ModeEdit
				return nil
			},
		},
		{
			Mode:        ModeInsert,
			Sequence:    []KeyStroke{key(KeyBackspace)},
			Description: "delete previous character",
			Handler: func(e *Editor) error {
				e.state.Backspace()
				return nil
			},
		},
		{
			Mode:        ModeInsert,
			Sequence:    []KeyStroke{key(KeyEnter)},
			Description: "insert newline",
			Handler: func(e *Editor) error {
				e.state.InsertRune('\n')
				return nil
			},
		},
		{
			Mode:        ModeInsert,
			Sequence:    []KeyStroke{key(KeyLeft)},
			Description: "move cursor left",
			Handler: func(e *Editor) error {
				e.state.MoveLeft()
				return nil
			},
		},
		{
			Mode:        ModeInsert,
			Sequence:    []KeyStroke{key(KeyRight)},
			Description: "move cursor right",
			Handler: func(e *Editor) error {
				e.state.MoveRight()
				return nil
			},
		},
		{
			Mode:        ModeInsert,
			Sequence:    []KeyStroke{key(KeyUp)},
			Description: "move cursor up",
			Handler: func(e *Editor) error {
				e.state.MoveUp()
				return nil
			},
		},
		{
			Mode:        ModeInsert,
			Sequence:    []KeyStroke{key(KeyDown)},
			Description: "move cursor down",
			Handler: func(e *Editor) error {
				e.state.MoveDown()
				return nil
			},
		},
		{
			Mode:        ModeEdit,
			Sequence:    []KeyStroke{runeKey('i')},
			Description: "switch to insert mode",
			Handler: func(e *Editor) error {
				e.state.Mode = ModeInsert
				return nil
			},
		},
		{
			Mode: ModeEdit,
			Sequence: []KeyStroke{
				{Type: KeyRune, Rune: leader, Label: "<leader>"},
				runeKey('u'),
			},
			Description: "switch to ui mode",
			Handler: func(e *Editor) error {
				e.state.Mode = ModeUI
				return nil
			},
		},
		{
			Mode:        ModeEdit,
			Sequence:    []KeyStroke{key(KeyLeft)},
			Description: "move cursor left",
			Handler: func(e *Editor) error {
				e.state.MoveLeft()
				return nil
			},
		},
		{
			Mode:        ModeEdit,
			Sequence:    []KeyStroke{key(KeyRight)},
			Description: "move cursor right",
			Handler: func(e *Editor) error {
				e.state.MoveRight()
				return nil
			},
		},
		{
			Mode:        ModeEdit,
			Sequence:    []KeyStroke{key(KeyUp)},
			Description: "move cursor up",
			Handler: func(e *Editor) error {
				e.state.MoveUp()
				return nil
			},
		},
		{
			Mode:        ModeEdit,
			Sequence:    []KeyStroke{key(KeyDown)},
			Description: "move cursor down",
			Handler: func(e *Editor) error {
				e.state.MoveDown()
				return nil
			},
		},
		{
			Mode:        ModeUI,
			Sequence:    []KeyStroke{key(KeyCtrlQ)},
			Description: "quit editor",
			Handler: func(e *Editor) error {
				e.shouldQuit = true
				return nil
			},
		},
		{
			Mode:        ModeUI,
			Sequence:    []KeyStroke{key(KeyEsc)},
			Description: "switch to edit mode",
			Handler: func(e *Editor) error {
				e.state.Mode = ModeEdit
				return nil
			},
		},
	}
}

func sameSequence(left []KeyStroke, right []KeyStroke) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i].Type != right[i].Type {
			return false
		}
		if left[i].Type == KeyRune && left[i].Rune != right[i].Rune {
			return false
		}
	}
	return true
}

func addBinding(bindings map[Mode][]Binding, binding Binding) error {
	if err := binding.validate(); err != nil {
		return err
	}

	existing := bindings[binding.Mode]
	for i := range existing {
		if sameSequence(existing[i].Sequence, binding.Sequence) {
			return fmt.Errorf("duplicate binding sequence in mode %q: %s", binding.Mode, binding.displaySequence(0))
		}
	}
	bindings[binding.Mode] = append(bindings[binding.Mode], binding)
	return nil
}

func keymapEntries(bindings []Binding, leader rune) []KeymapEntry {
	entries := make([]KeymapEntry, 0, len(bindings))
	for _, binding := range bindings {
		entries = append(entries, KeymapEntry{
			Sequence:    binding.displaySequence(leader),
			Description: binding.Description,
		})
	}

	slices.SortStableFunc(entries, func(a, b KeymapEntry) int {
		if a.Sequence == b.Sequence {
			switch {
			case a.Description < b.Description:
				return -1
			case a.Description > b.Description:
				return 1
			default:
				return 0
			}
		}
		switch {
		case a.Sequence < b.Sequence:
			return -1
		case a.Sequence > b.Sequence:
			return 1
		default:
			return 0
		}
	})

	return entries
}
