package conversation

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"rag-demo/backend/internal/domain"
	"rag-demo/backend/internal/llm"
	"rag-demo/backend/internal/rag"
)

func TestServiceAskStoresMessagesAndUpdatesPlaceholderTitle(t *testing.T) {
	projectID := uuid.New()
	conversationID := uuid.New()
	store := &fakeConversationStore{
		conversation: domain.Conversation{
			ID:        conversationID,
			ProjectID: projectID,
			Title:     DefaultTitle,
		},
	}
	generator := &fakeAnswerGenerator{
		answer: rag.Answer{
			Text: "请检查账号状态。",
			Sources: []llm.Source{{
				Type:    "knowledge_entry",
				ID:      "entry-1",
				Title:   "登录失败怎么办",
				Content: "Q: 登录失败怎么办\nA: 请检查账号状态。",
			}},
			RetrievalTrace: domain.RetrievalTrace{
				OriginalQuestion: "登录失败怎么办",
				RewriteStatus:    domain.RewriteStatusSucceeded,
			},
		},
	}
	service := NewService(store, generator)

	result, err := service.Ask(context.Background(), projectID, conversationID, "登录失败怎么办")
	if err != nil {
		t.Fatalf("Ask() error = %v", err)
	}

	if result.Question.Role != domain.MessageRoleOperator || result.Question.Content != "登录失败怎么办" {
		t.Fatalf("question = %#v", result.Question)
	}
	if result.Answer.Role != domain.MessageRoleAssistant || result.Answer.Content != "请检查账号状态。" {
		t.Fatalf("answer = %#v", result.Answer)
	}
	if len(result.Sources) != 1 {
		t.Fatalf("sources = %#v", result.Sources)
	}
	if store.updatedTitle != "登录失败怎么办" {
		t.Fatalf("updatedTitle = %q", store.updatedTitle)
	}
	if len(store.messages) != 2 {
		t.Fatalf("stored messages = %d, want 2", len(store.messages))
	}
	if store.savedTrace.AssistantMessageID != result.Answer.ID {
		t.Fatalf("saved trace assistant_message_id = %s, want %s", store.savedTrace.AssistantMessageID, result.Answer.ID)
	}
	if store.savedTrace.OriginalQuestion != "登录失败怎么办" {
		t.Fatalf("saved trace = %#v", store.savedTrace)
	}
	if generator.question != "登录失败怎么办" || generator.projectID != projectID {
		t.Fatalf("generator got project=%s question=%q", generator.projectID, generator.question)
	}
}

func TestServiceAskPassesExistingConversationMessagesToGenerator(t *testing.T) {
	projectID := uuid.New()
	conversationID := uuid.New()
	store := &fakeConversationStore{
		conversation: domain.Conversation{ID: conversationID, ProjectID: projectID, Title: "已有标题"},
		listedMessages: []domain.ConversationMessage{
			{ProjectID: projectID, ConversationID: conversationID, Role: domain.MessageRoleOperator, Content: "上一轮问题"},
			{ProjectID: projectID, ConversationID: conversationID, Role: domain.MessageRoleAssistant, Content: "上一轮回答"},
		},
	}
	generator := &fakeAnswerGenerator{answer: rag.Answer{Text: "答案"}}
	service := NewService(store, generator)

	_, err := service.Ask(context.Background(), projectID, conversationID, "继续问")
	if err != nil {
		t.Fatalf("Ask() error = %v", err)
	}

	if len(generator.recentMessages) != 2 {
		t.Fatalf("recent messages = %#v", generator.recentMessages)
	}
	if generator.recentMessages[0].Content != "上一轮问题" || generator.recentMessages[1].Content != "上一轮回答" {
		t.Fatalf("recent messages = %#v", generator.recentMessages)
	}
}

func TestServiceAskPreservesNonPlaceholderTitle(t *testing.T) {
	store := &fakeConversationStore{
		conversation: domain.Conversation{ID: uuid.New(), ProjectID: uuid.New(), Title: "已有标题"},
	}
	service := NewService(store, &fakeAnswerGenerator{answer: rag.Answer{Text: "答案"}})

	_, err := service.Ask(context.Background(), store.conversation.ProjectID, store.conversation.ID, "新的问题")
	if err != nil {
		t.Fatalf("Ask() error = %v", err)
	}
	if store.updatedTitle != "" {
		t.Fatalf("updatedTitle = %q, want empty", store.updatedTitle)
	}
}

func TestServiceAskReturnsGeneratorErrorWithoutAssistantMessage(t *testing.T) {
	wantErr := errors.New("llm unavailable")
	store := &fakeConversationStore{
		conversation: domain.Conversation{ID: uuid.New(), ProjectID: uuid.New(), Title: DefaultTitle},
	}
	service := NewService(store, &fakeAnswerGenerator{err: wantErr})

	_, err := service.Ask(context.Background(), store.conversation.ProjectID, store.conversation.ID, "服务无法启动怎么办")

	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
	if len(store.messages) != 1 {
		t.Fatalf("stored messages = %d, want only operator message", len(store.messages))
	}
	if store.messages[0].Role != domain.MessageRoleOperator {
		t.Fatalf("first message role = %s", store.messages[0].Role)
	}
}

type fakeConversationStore struct {
	conversation   domain.Conversation
	messages       []domain.ConversationMessage
	listedMessages []domain.ConversationMessage
	updatedTitle   string
	savedTrace     domain.RetrievalTrace
}

func (s *fakeConversationStore) FindConversation(ctx context.Context, projectID, conversationID uuid.UUID) (domain.Conversation, error) {
	return s.conversation, nil
}

func (s *fakeConversationStore) AppendMessage(ctx context.Context, message domain.ConversationMessage) (domain.ConversationMessage, error) {
	if message.ID == uuid.Nil {
		message.ID = uuid.New()
	}
	s.messages = append(s.messages, message)
	return message, nil
}

func (s *fakeConversationStore) AppendMessageWithTrace(ctx context.Context, message domain.ConversationMessage, trace domain.RetrievalTrace) (domain.ConversationMessage, error) {
	if message.ID == uuid.Nil {
		message.ID = uuid.New()
	}
	trace.AssistantMessageID = message.ID
	trace.ProjectID = message.ProjectID
	trace.ConversationID = message.ConversationID
	s.messages = append(s.messages, message)
	s.savedTrace = trace
	return message, nil
}

func (s *fakeConversationStore) ListMessages(ctx context.Context, projectID, conversationID uuid.UUID) ([]domain.ConversationMessage, error) {
	return s.listedMessages, nil
}

func (s *fakeConversationStore) UpdateConversationTitleIfCurrent(ctx context.Context, projectID, conversationID uuid.UUID, currentTitle, nextTitle string) error {
	s.updatedTitle = nextTitle
	return nil
}

type fakeAnswerGenerator struct {
	answer         rag.Answer
	err            error
	projectID      uuid.UUID
	question       string
	recentMessages []domain.ConversationMessage
}

func (g *fakeAnswerGenerator) GenerateAnswer(ctx context.Context, projectID uuid.UUID, question string, recentMessages []domain.ConversationMessage) (rag.Answer, error) {
	g.projectID = projectID
	g.question = question
	g.recentMessages = append([]domain.ConversationMessage(nil), recentMessages...)
	if g.err != nil {
		return rag.Answer{}, g.err
	}
	return g.answer, nil
}
