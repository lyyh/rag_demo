package httpapi

import "strings"

const (
	defaultConversationTitle  = "新对话"
	maxConversationTitleRunes = 40
)

func conversationTitleFromQuestion(question string) string {
	title := strings.Join(strings.Fields(question), " ")
	if title == "" {
		return defaultConversationTitle
	}

	runes := []rune(title)
	if len(runes) > maxConversationTitleRunes {
		return string(runes[:maxConversationTitleRunes])
	}
	return title
}

func conversationTitleUpdate(currentTitle, question string) (string, bool) {
	if currentTitle != defaultConversationTitle {
		return "", false
	}
	return conversationTitleFromQuestion(question), true
}
