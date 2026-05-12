package engine

import (
	"testing"
)

func TestPendingSequenceOnLeaderPrefix(t *testing.T) {
	editor, err := New(Config{Leader: ' '})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if err := editor.HandleKey(KeyEvent{Type: KeyEsc}); err != nil {
		t.Fatalf("HandleKey(Esc) error = %v", err)
	}
	if err := editor.HandleKey(KeyEvent{Type: KeyRune, Rune: ' '}); err != nil {
		t.Fatalf("HandleKey(<leader>) error = %v", err)
	}

	if got, want := editor.PendingSequence(), "<leader>"; got != want {
		t.Fatalf("PendingSequence() = %q, want %q", got, want)
	}
	if editor.Mode() != ModeEdit {
		t.Fatalf("Mode() = %s, want %s", editor.Mode(), ModeEdit)
	}
}

func TestPendingSequenceClearsOnInvalidFollowup(t *testing.T) {
	editor, err := New(Config{Leader: ' '})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if err := editor.HandleKey(KeyEvent{Type: KeyEsc}); err != nil {
		t.Fatalf("HandleKey(Esc) error = %v", err)
	}
	if err := editor.HandleKey(KeyEvent{Type: KeyRune, Rune: ' '}); err != nil {
		t.Fatalf("HandleKey(<leader>) error = %v", err)
	}
	if err := editor.HandleKey(KeyEvent{Type: KeyRune, Rune: 'x'}); err != nil {
		t.Fatalf("HandleKey(x) error = %v", err)
	}

	if got := editor.PendingSequence(); got != "" {
		t.Fatalf("PendingSequence() = %q, want empty", got)
	}
	if editor.Mode() != ModeEdit {
		t.Fatalf("Mode() = %s, want %s", editor.Mode(), ModeEdit)
	}
}

func TestKeymapEntriesIncludeRegisteredBinding(t *testing.T) {
	editor, err := New(Config{Leader: ' '})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	err = editor.RegisterKeyBinding(Binding{
		Mode: ModeEdit,
		Sequence: []KeyStroke{
			runeKey('g'),
			runeKey('g'),
		},
		Description: "go to first line",
		Handler: func(e *Editor) error {
			e.state.Cursor = 0
			return nil
		},
	})
	if err != nil {
		t.Fatalf("RegisterKeyBinding() error = %v", err)
	}

	entries := editor.KeymapEntries(ModeEdit)
	found := false
	for _, entry := range entries {
		if entry.Sequence == "g g" && entry.Description == "go to first line" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("custom keymap entry not found in %+v", entries)
	}
}
