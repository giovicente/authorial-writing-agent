package article

import (
	"errors"
	"fmt"
	"strings"
)

type DraftRequest struct {
	Topic    string   `json:"topic"`
	Thesis   string   `json:"thesis"`
	Context  []string `json:"context"`
	Notes    []string `json:"notes"`
	Format   string   `json:"format"`
	Language string   `json:"language"`
}

func (r DraftRequest) Validate() error {
	if strings.TrimSpace(r.Topic) == "" {
		return errors.New("topic is required")
	}
	if strings.TrimSpace(r.Thesis) == "" {
		return errors.New("thesis is required")
	}
	switch r.Format {
	case "article", "linkedin_post":
	default:
		return fmt.Errorf("format must be article or linkedin_post (provided: %q)", r.Format)
	}
	switch r.Language {
	case "pt-BR", "en-US", "es-ES":
	default:
		return fmt.Errorf("language must be pt-BR, en-US or es-ES (provided: %q)", r.Language)
	}
	return nil
}
