package writer

import (
	"bytes"
	"fmt"
	"text/template"
)

func BuildPrompt(
	writingContext WritingContext,
	templatePath string,
) (string, error) {
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		return "", fmt.Errorf("parse prompt template %q: %w", templatePath, err)
	}

	var buffer bytes.Buffer
	if err := tmpl.Execute(&buffer, writingContext); err != nil {
		return "", fmt.Errorf("execute prompt template %q: %w", templatePath, err)
	}

	return buffer.String(), nil
}
