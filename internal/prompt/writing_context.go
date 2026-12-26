package prompt

import "github.com/giovicente/authorial-writing-agent/internal/article"

type WritingContext struct {
	Request      article.DraftRequest
	Instructions string
	Style        string
	Samples      []string
}
