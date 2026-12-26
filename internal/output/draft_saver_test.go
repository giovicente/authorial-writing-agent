package output

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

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
	file := writeTestFile(t, t.TempDir(), "output", "existing")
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
		writeTestFile(t, dir, name, "old")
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

func TestSaveDraftCounterUpdateError(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ".last-draft"), 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "draft-001.md")
	err := SaveDraft("# Draft", path)
	var linkErr *os.LinkError
	if !errors.As(err, &linkErr) || !strings.Contains(err.Error(), "draft saved") {
		t.Fatalf("expected counter update error after saving, got %v", err)
	}
	assertDraftContent(t, path, "# Draft")
}

func TestNextDraftPathUnreadableCounter(t *testing.T) {
	dir := t.TempDir()
	counter := filepath.Join(dir, ".last-draft")
	if err := os.Mkdir(counter, 0700); err != nil {
		t.Fatal(err)
	}
	path, err := NextDraftPath(dir)
	var pathErr *os.PathError
	if path != "" || !errors.As(err, &pathErr) || pathErr.Path != counter {
		t.Fatalf("expected no path and wrapped counter error, got %q, %v", path, err)
	}
}

func TestLastDraftNumberInvalidDirectory(t *testing.T) {
	dir := t.TempDir()
	invalidDir := filepath.Join(dir, "invalid\x00dir")
	_, err := lastDraftNumber(invalidDir, filepath.Join(dir, ".last-draft"))
	var pathErr *os.PathError
	if !errors.As(err, &pathErr) || pathErr.Path != invalidDir {
		t.Fatalf("expected directory read error, got %v", err)
	}
}

func TestReplaceDraftFileMissingDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "draft.md")
	if err := replaceDraftFile(path, "draft"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected missing directory error, got %v", err)
	}
}

func TestNextDraftPathInvalidCounter(t *testing.T) {
	for _, value := range []string{"broken", "0", "1000"} {
		t.Run(value, func(t *testing.T) {
			dir := t.TempDir()
			writeTestFile(t, dir, ".last-draft", value)
			path := writeTestFile(t, dir, "draft-001.md", "original")
			if _, err := NextDraftPath(dir); err == nil {
				t.Fatal("expected counter error")
			}
			assertDraftContent(t, path, "original")
		})
	}
}
