package writer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const maxDraftNumber = 999

// SaveDraft writes the requested file and tracks successfully saved numbered drafts.
func SaveDraft(
	draft string,
	outputPath string,
) error {
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create output directory %q: %w", dir, err)
	}
	if err := replaceDraftFile(outputPath, draft); err != nil {
		return fmt.Errorf("save draft %q: %w", outputPath, err)
	}
	if n := draftNumber(filepath.Base(outputPath)); n != 0 {
		counter := filepath.Join(dir, ".last-draft")
		if err := replaceDraftFile(counter, strconv.Itoa(n)); err != nil {
			return fmt.Errorf("draft saved at %q but could not update %q: %w", outputPath, counter, err)
		}
	}
	return nil
}

func NextDraftPath(outputDir string) (string, error) {
	counter := filepath.Join(outputDir, ".last-draft")
	last, err := lastDraftNumber(outputDir, counter)
	if err != nil {
		return "", fmt.Errorf("determine draft number in %q: %w", outputDir, err)
	}
	next := last%maxDraftNumber + 1
	return filepath.Join(outputDir, fmt.Sprintf("draft-%03d.md", next)), nil
}

func draftNumber(name string) int {
	var n int
	if _, err := fmt.Sscanf(name, "draft-%3d.md", &n); err != nil || n < 1 || name != fmt.Sprintf("draft-%03d.md", n) {
		return 0
	}
	return n
}

func lastDraftNumber(dir, counter string) (int, error) {
	data, err := os.ReadFile(counter)
	if err == nil {
		n, err := strconv.Atoi(string(data))
		if err != nil {
			return 0, fmt.Errorf("parse %q: %w", counter, err)
		}
		if n < 1 || n > maxDraftNumber {
			return 0, fmt.Errorf("invalid draft number in %q: %d", counter, n)
		}
		return n, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return 0, err
	}

	// Initialize from existing drafts when there is no saved counter.
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	last := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			last = max(last, draftNumber(entry.Name()))
		}
	}
	return last, nil
}

// Finish writing before replacing an existing file on rollover.
func replaceDraftFile(path, content string) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".draft-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
