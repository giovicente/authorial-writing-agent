package writer

import (
	"fmt"
	"os"

	"github.com/giovicente/authorial-writing-agent/internal/article"
)

type WritingContext struct {
	Request      article.DraftRequest
	Instructions string
	Style        string
	Samples      []string
}

func LoadWritingContext(
	request article.DraftRequest,
	instructionsPath string,
	stylePath string,
	samplePaths []string,
) (WritingContext, error) {
	instructions, err := os.ReadFile(instructionsPath)
	if err != nil {
		return WritingContext{}, fmt.Errorf("read writer instructions %q: %w", instructionsPath, err)
	}

	style, err := os.ReadFile(stylePath)
	if err != nil {
		return WritingContext{}, fmt.Errorf("read style profile %q: %w", stylePath, err)
	}

	samples := make([]string, 0, len(samplePaths))
	for _, path := range samplePaths {
		sample, err := os.ReadFile(path)
		if err != nil {
			return WritingContext{}, fmt.Errorf("read writing sample %q: %w", path, err)
		}
		samples = append(samples, string(sample))
	}

	return WritingContext{
		Request:      request,
		Instructions: string(instructions),
		Style:        string(style),
		Samples:      samples,
	}, nil
}
