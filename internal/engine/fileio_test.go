package engine

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	editor, err := New(Config{Leader: ' '})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if err := editor.Open(path); err != nil {
		t.Fatalf("Open() error = %v", err)
	}

	if got, want := editor.Text(), "hello"; got != want {
		t.Fatalf("Text() = %q, want %q", got, want)
	}
	if got, want := editor.FilePath(), path; got != want {
		t.Fatalf("FilePath() = %q, want %q", got, want)
	}
}

func TestOpenMissingFilePreparesBuffer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "new.txt")

	editor, err := New(Config{Leader: ' '})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if err := editor.Open(path); err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if got := editor.Text(); got != "" {
		t.Fatalf("Text() = %q, want empty", got)
	}
	if got, want := editor.FilePath(), path; got != want {
		t.Fatalf("FilePath() = %q, want %q", got, want)
	}
}

func TestSaveAndSaveAs(t *testing.T) {
	editor, err := New(Config{Leader: ' '})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if err := editor.HandleKey(KeyEvent{Type: KeyRune, Rune: 'A'}); err != nil {
		t.Fatalf("HandleKey() error = %v", err)
	}

	if err := editor.Save(); !errors.Is(err, ErrNoFilePath) {
		t.Fatalf("Save() error = %v, want %v", err, ErrNoFilePath)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "saved.txt")
	if err := editor.SaveAs(path); err != nil {
		t.Fatalf("SaveAs() error = %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(got) != "A" {
		t.Fatalf("saved content = %q, want %q", string(got), "A")
	}
}
