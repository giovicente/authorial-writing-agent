package writer

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/giovicente/authorial-writing-agent/internal/article"
)

func LoadDraftRequest(path string) (article.DraftRequest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return article.DraftRequest{}, fmt.Errorf("read draft request %q: %w", path, err)
	}

	var request article.DraftRequest
	if err := json.Unmarshal(data, &request); err != nil {
		return article.DraftRequest{}, fmt.Errorf("decode draft request %q: %w", path, err)
	}

	return request, nil
}
