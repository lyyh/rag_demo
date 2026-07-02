package conversation

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"rag-demo/backend/internal/domain"
	"rag-demo/backend/internal/llm"
	"rag-demo/backend/internal/rag"
)

const (
	DefaultTitle  = "新对话"
	maxTitleRunes = 40
)

type Store interface {
	FindConversation(ctx context.Context, projectID, conversationID uuid.UUID) (domain.Conversation, error)
	AppendMessage(ctx context.Context, message domain.ConversationMessage) (domain.ConversationMessage, error)
	AppendMessageWithTrace(ctx context.Context, message domain.ConversationMessage, trace domain.RetrievalTrace) (domain.ConversationMessage, error)
	ListMessages(ctx context.Context, projectID, conversationID uuid.UUID) ([]domain.ConversationMessage, error)
	UpdateConversationTitleIfCurrent(ctx context.Context, projectID, conversationID uuid.UUID, currentTitle, nextTitle string) error
}

type AnswerGenerator interface {
	GenerateAnswer(ctx context.Context, projectID uuid.UUID, question string, recentMessages []domain.ConversationMessage) (rag.Answer, error)
}

type Service struct {
	store     Store
	generator AnswerGenerator
}

type Answer struct {
	Question domain.ConversationMessage
	Answer   domain.ConversationMessage
	Sources  []llm.Source
}

func NewService(store Store, generator AnswerGenerator) *Service {
	return &Service{store: store, generator: generator}
}

// 提问 handler
func (s *Service) Ask(ctx context.Context, projectID, conversationID uuid.UUID, question string) (Answer, error) {
	// 1. 找到历史对话
	conversation, err := s.store.FindConversation(ctx, projectID, conversationID)
	if err != nil {
		return Answer{}, err
	}

	recentMessages, err := s.store.ListMessages(ctx, projectID, conversationID)
	if err != nil {
		return Answer{}, err
	}

	// 2. 保存用户消息到 DB
	operatorMessage, err := s.store.AppendMessage(ctx, domain.ConversationMessage{
		ProjectID:      projectID,
		ConversationID: conversationID,
		Role:           domain.MessageRoleOperator,
		Content:        question,
	})
	if err != nil {
		return Answer{}, err
	}

	// 3. 更新对话标题（首次提问自动取前40字符）
	if title, ok := titleUpdate(conversation.Title, question); ok {
		if err := s.store.UpdateConversationTitleIfCurrent(ctx, projectID, conversationID, DefaultTitle, title); err != nil {
			return Answer{}, err
		}
	}

	// 4. 构建回答
	generated, err := s.generator.GenerateAnswer(ctx, projectID, question, recentMessages)
	if err != nil {
		return Answer{}, err
	}

	assistantMessage, err := s.store.AppendMessageWithTrace(ctx, domain.ConversationMessage{
		ProjectID:      projectID,
		ConversationID: conversationID,
		Role:           domain.MessageRoleAssistant,
		Content:        generated.Text,
	}, generated.RetrievalTrace)
	if err != nil {
		return Answer{}, err
	}

	return Answer{Question: operatorMessage, Answer: assistantMessage, Sources: generated.Sources}, nil
}

func titleFromQuestion(question string) string {
	title := strings.Join(strings.Fields(question), " ")
	if title == "" {
		return DefaultTitle
	}

	runes := []rune(title)
	if len(runes) > maxTitleRunes {
		return string(runes[:maxTitleRunes])
	}
	return title
}

func titleUpdate(currentTitle, question string) (string, bool) {
	if currentTitle != DefaultTitle {
		return "", false
	}
	return titleFromQuestion(question), true
}
