package writer

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func assertDraftContent(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != want {
		t.Fatalf("%s contains %q, want %q", path, data, want)
	}
}

var _ func(string, string) error = SaveDraft

func TestSaveDraft(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "nested", "output", "article.md")
	for _, draft := range []string{"# First draft\n\nCafé.\n", "# Revised"} {
		if err := SaveDraft(draft, outputPath); err != nil {
			t.Fatal(err)
		}
		assertDraftContent(t, outputPath, draft)
	}
}

func TestSaveDraftDirectoryError(t *testing.T) {
	file := writeContextFile(t, t.TempDir(), "output", "existing")
	err := SaveDraft("draft", filepath.Join(file, "article.md"))
	var pathErr *os.PathError
	if !errors.As(err, &pathErr) || errors.Unwrap(err) == nil {
		t.Fatalf("expected wrapped path error, got %v", err)
	}
	assertDraftContent(t, file, "existing")
}

func TestNextDraftPath(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "output")
	for _, name := range []string{"draft-001.md", "draft-002.md"} {
		path, err := NextDraftPath(dir)
		if err != nil || path != filepath.Join(dir, name) {
			t.Fatalf("NextDraftPath() = (%q, %v), want %s", path, err, name)
		}
		if err := SaveDraft("# "+name, path); err != nil {
			t.Fatal(err)
		}
	}
	assertDraftContent(t, filepath.Join(dir, "draft-001.md"), "# draft-001.md")
	assertDraftContent(t, filepath.Join(dir, "draft-002.md"), "# draft-002.md")
}

func TestNextDraftPathRollover(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"draft-001.md", "draft-002.md", "draft-998.md", "draft-999.md.bak"} {
		writeContextFile(t, dir, name, "old")
	}
	for _, name := range []string{"draft-999.md", "draft-001.md", "draft-002.md"} {
		path, err := NextDraftPath(dir)
		if err != nil || path != filepath.Join(dir, name) {
			t.Fatalf("NextDraftPath() = (%q, %v), want %s", path, err, name)
		}
		if err := SaveDraft("new", path); err != nil {
			t.Fatal(err)
		}
		assertDraftContent(t, path, "new")
	}
	assertDraftContent(t, filepath.Join(dir, "draft-999.md.bak"), "old")
}

func TestSaveDraftBlockedDestination(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "draft-001.md"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := SaveDraft("draft", filepath.Join(dir, "draft-001.md")); err == nil {
		t.Fatal("expected save error")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("unexpected counter or temporary file: %v, %v", entries, err)
	}
}

func TestNextDraftPathInvalidCounter(t *testing.T) {
	for _, value := range []string{"broken", "0", "1000"} {
		t.Run(value, func(t *testing.T) {
			dir := t.TempDir()
			writeContextFile(t, dir, ".last-draft", value)
			path := writeContextFile(t, dir, "draft-001.md", "original")
			if _, err := NextDraftPath(dir); err == nil {
				t.Fatal("expected counter error")
			}
			assertDraftContent(t, path, "original")
		})
	}
}
