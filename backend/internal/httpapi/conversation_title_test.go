package httpapi

import (
	"strings"
	"testing"
)

func TestConversationTitleFromQuestion(t *testing.T) {
	tests := []struct {
		name     string
		question string
		want     string
	}{
		{
			name:     "short question",
			question: "服务无法启动怎么办",
			want:     "服务无法启动怎么办",
		},
		{
			name:     "collapses whitespace",
			question: "  如何\n重启\t  服务  ",
			want:     "如何 重启 服务",
		},
		{
			name:     "blank question",
			question: " \n\t ",
			want:     defaultConversationTitle,
		},
		{
			name:     "truncates long question",
			question: strings.Repeat("问", maxConversationTitleRunes+5),
			want:     strings.Repeat("问", maxConversationTitleRunes),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := conversationTitleFromQuestion(tt.question)
			if got != tt.want {
				t.Fatalf("conversationTitleFromQuestion() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestConversationTitleUpdateOnlyChangesPlaceholderTitle(t *testing.T) {
	title, ok := conversationTitleUpdate(defaultConversationTitle, "数据库连接失败怎么办")
	if !ok {
		t.Fatal("expected placeholder title to be updated")
	}
	if title != "数据库连接失败怎么办" {
		t.Fatalf("title = %q", title)
	}

	title, ok = conversationTitleUpdate("已有标题", "新的问题")
	if ok {
		t.Fatal("expected non-placeholder title to be preserved")
	}
	if title != "" {
		t.Fatalf("title = %q", title)
	}
}
