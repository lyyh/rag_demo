package knowledge

import (
	"errors"
	"testing"
)

func TestValidateMarkdownFileNameRejectsNonMarkdown(t *testing.T) {
	err := ValidateMarkdownFileName("runbook.pdf")
	if !errors.Is(err, ErrUnsupportedDocumentFormat) {
		t.Fatalf("expected unsupported format error, got %v", err)
	}
}

func TestSplitMarkdownSplitsByHeadings(t *testing.T) {
	chunks, err := SplitMarkdown("# 登录问题\n\n检查账号状态。\n\n# 配置问题\n\n检查配置项。", 1600)
	if err != nil {
		t.Fatalf("split markdown: %v", err)
	}

	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks, got %d", len(chunks))
	}
	if chunks[0].Ordinal != 0 || chunks[1].Ordinal != 1 {
		t.Fatalf("unexpected ordinals: %#v", chunks)
	}
}

func TestSplitMarkdownRejectsEmptyDocument(t *testing.T) {
	_, err := SplitMarkdown("  \n  ", 1600)
	if !errors.Is(err, ErrEmptyDocument) {
		t.Fatalf("expected empty document error, got %v", err)
	}
}
