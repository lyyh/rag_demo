package knowledge

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"strings"
)

var (
	ErrUnsupportedDocumentFormat = errors.New("only Markdown documents are supported")
	ErrEmptyDocument             = errors.New("document is empty")
)

type Chunk struct {
	Ordinal int
	Content string
}

func ValidateMarkdownFileName(name string) error {
	ext := strings.ToLower(filepath.Ext(name))
	if ext != ".md" && ext != ".markdown" {
		return ErrUnsupportedDocumentFormat
	}
	return nil
}

func HashContent(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func SplitMarkdown(content string, maxChars int) ([]Chunk, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, ErrEmptyDocument
	}
	if maxChars <= 0 {
		maxChars = 1600
	}

	sections := splitByHeadings(content)
	chunks := make([]Chunk, 0, len(sections))
	for _, section := range sections {
		for _, piece := range splitLongSection(section, maxChars) {
			piece = strings.TrimSpace(piece)
			if piece == "" {
				continue
			}
			chunks = append(chunks, Chunk{Ordinal: len(chunks), Content: piece})
		}
	}

	if len(chunks) == 0 {
		return nil, ErrEmptyDocument
	}
	return chunks, nil
}

func splitByHeadings(content string) []string {
	lines := strings.Split(content, "\n")
	var sections []string
	var current strings.Builder

	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "#") && current.Len() > 0 {
			sections = append(sections, current.String())
			current.Reset()
		}
		current.WriteString(line)
		current.WriteString("\n")
	}

	if current.Len() > 0 {
		sections = append(sections, current.String())
	}
	return sections
}

func splitLongSection(section string, maxChars int) []string {
	if len([]rune(section)) <= maxChars {
		return []string{section}
	}

	paragraphs := strings.Split(section, "\n\n")
	var chunks []string
	var current strings.Builder

	for _, paragraph := range paragraphs {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph == "" {
			continue
		}
		if current.Len() > 0 && len([]rune(current.String()+"\n\n"+paragraph)) > maxChars {
			chunks = append(chunks, current.String())
			current.Reset()
		}
		if current.Len() > 0 {
			current.WriteString("\n\n")
		}
		current.WriteString(paragraph)
	}

	if current.Len() > 0 {
		chunks = append(chunks, current.String())
	}
	return chunks
}
