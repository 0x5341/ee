package engine

import "testing"

func TestModeTransitions(t *testing.T) {
	editor, err := New(Config{Leader: ' '})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if editor.Mode() != ModeInsert {
		t.Fatalf("initial mode = %s, want %s", editor.Mode(), ModeInsert)
	}

	if err := editor.HandleKey(KeyEvent{Type: KeyEsc}); err != nil {
		t.Fatalf("HandleKey(Esc) error = %v", err)
	}
	if editor.Mode() != ModeEdit {
		t.Fatalf("mode after Esc = %s, want %s", editor.Mode(), ModeEdit)
	}

	if err := editor.HandleKey(KeyEvent{Type: KeyRune, Rune: 'i'}); err != nil {
		t.Fatalf("HandleKey(i) error = %v", err)
	}
	if editor.Mode() != ModeInsert {
		t.Fatalf("mode after i = %s, want %s", editor.Mode(), ModeInsert)
	}
}

func TestLeaderToUIModeTransition(t *testing.T) {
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
	if err := editor.HandleKey(KeyEvent{Type: KeyRune, Rune: 'u'}); err != nil {
		t.Fatalf("HandleKey(u) error = %v", err)
	}
	if editor.Mode() != ModeUI {
		t.Fatalf("mode after <leader>u = %s, want %s", editor.Mode(), ModeUI)
	}

	if err := editor.HandleKey(KeyEvent{Type: KeyCtrlQ}); err != nil {
		t.Fatalf("HandleKey(Ctrl+Q) error = %v", err)
	}
	if !editor.ShouldQuit() {
		t.Fatal("ShouldQuit() = false, want true")
	}
}

func TestInsertAndBackspace(t *testing.T) {
	editor, err := New(Config{Leader: ' '})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	input := []rune("abc")
	for _, r := range input {
		if err := editor.HandleKey(KeyEvent{Type: KeyRune, Rune: r}); err != nil {
			t.Fatalf("HandleKey(%q) error = %v", r, err)
		}
	}
	if got, want := editor.Text(), "abc"; got != want {
		t.Fatalf("Text() = %q, want %q", got, want)
	}

	if err := editor.HandleKey(KeyEvent{Type: KeyBackspace}); err != nil {
		t.Fatalf("HandleKey(Backspace) error = %v", err)
	}
	if got, want := editor.Text(), "ab"; got != want {
		t.Fatalf("Text() = %q, want %q", got, want)
	}
}

func TestMoveAcrossLines(t *testing.T) {
	editor, err := New(Config{Leader: ' '})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	for _, r := range []rune("ab\ncd") {
		if r == '\n' {
			if err := editor.HandleKey(KeyEvent{Type: KeyEnter}); err != nil {
				t.Fatalf("HandleKey(Enter) error = %v", err)
			}
			continue
		}
		if err := editor.HandleKey(KeyEvent{Type: KeyRune, Rune: r}); err != nil {
			t.Fatalf("HandleKey(%q) error = %v", r, err)
		}
	}

	if err := editor.HandleKey(KeyEvent{Type: KeyLeft}); err != nil {
		t.Fatalf("HandleKey(Left) error = %v", err)
	}
	if err := editor.HandleKey(KeyEvent{Type: KeyLeft}); err != nil {
		t.Fatalf("HandleKey(Left) error = %v", err)
	}
	if err := editor.HandleKey(KeyEvent{Type: KeyUp}); err != nil {
		t.Fatalf("HandleKey(Up) error = %v", err)
	}

	line, col := editor.CursorLineCol()
	if line != 1 || col != 1 {
		t.Fatalf("CursorLineCol() = %d:%d, want 1:1", line, col)
	}
}
