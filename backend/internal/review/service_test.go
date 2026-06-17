package review

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"rag-demo/backend/internal/domain"
	"rag-demo/backend/internal/llm"
)

func TestServiceSubmitTrimsQAPairAndCreatesPendingReviewItem(t *testing.T) {
	projectID := uuid.New()
	conversationID := uuid.New()
	operatorID := uuid.New()
	store := &fakeReviewStore{}
	service := NewService(store, fakeReviewEmbedding{}, llm.StaticService{})

	item, err := service.Submit(context.Background(), projectID, conversationID, operatorID, llm.QAPair{
		Question: "  如何处理登录失败？ ",
		Answer:   "\n检查账号状态。 \n",
	})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}

	if item.Question != "如何处理登录失败？" {
		t.Fatalf("Question = %q", item.Question)
	}
	if item.Answer != "检查账号状态。" {
		t.Fatalf("Answer = %q", item.Answer)
	}
	if item.Status != domain.ReviewStatusPending {
		t.Fatalf("Status = %s", item.Status)
	}
	if store.created.SubmittedByID != operatorID || store.created.ProjectID != projectID || store.created.ConversationID != conversationID {
		t.Fatalf("created item = %#v", store.created)
	}
}

func TestServiceApproveEmbedsQuestionAndApprovesReviewItem(t *testing.T) {
	itemID := uuid.New()
	adminID := uuid.New()
	store := &fakeReviewStore{
		found: domain.ReviewItem{
			ID:       itemID,
			Question: "如何处理登录失败？",
			Answer:   "检查账号状态。",
			Status:   domain.ReviewStatusPending,
		},
	}
	embedding := fakeReviewEmbedding{vector: domain.Vector{0.7, 0.8}}
	service := NewService(store, embedding, llm.StaticService{})

	item, entry, err := service.Approve(context.Background(), itemID, adminID)
	if err != nil {
		t.Fatalf("Approve() error = %v", err)
	}

	if item.ID != itemID {
		t.Fatalf("review item ID = %s, want %s", item.ID, itemID)
	}
	if entry.Question != "如何处理登录失败？" {
		t.Fatalf("entry question = %q", entry.Question)
	}
	if len(store.approvedEmbedding) != 2 || store.approvedEmbedding[0] != 0.7 {
		t.Fatalf("approved embedding = %#v", store.approvedEmbedding)
	}
	if store.approvedItemID != itemID || store.approvedAdminID != adminID {
		t.Fatalf("approved IDs = %s %s", store.approvedItemID, store.approvedAdminID)
	}
}

type fakeReviewStore struct {
	created           domain.ReviewItem
	found             domain.ReviewItem
	approvedItemID    uuid.UUID
	approvedAdminID   uuid.UUID
	approvedEmbedding domain.Vector
}

func (s *fakeReviewStore) FindMessagesByIDs(ctx context.Context, projectID, conversationID uuid.UUID, ids []uuid.UUID) ([]domain.ConversationMessage, error) {
	return nil, nil
}

func (s *fakeReviewStore) CreateReviewItem(ctx context.Context, item domain.ReviewItem) (domain.ReviewItem, error) {
	s.created = item
	return item, nil
}

func (s *fakeReviewStore) FindReviewItem(ctx context.Context, id uuid.UUID) (domain.ReviewItem, error) {
	return s.found, nil
}

func (s *fakeReviewStore) ApproveReviewItem(ctx context.Context, itemID, adminID uuid.UUID, embedding domain.Vector) (domain.ReviewItem, domain.KnowledgeEntry, error) {
	s.approvedItemID = itemID
	s.approvedAdminID = adminID
	s.approvedEmbedding = embedding
	return s.found, domain.KnowledgeEntry{Question: s.found.Question, Answer: s.found.Answer, Embedding: embedding}, nil
}

func (s *fakeReviewStore) RejectReviewItem(ctx context.Context, itemID, adminID uuid.UUID, reason string) (domain.ReviewItem, error) {
	return s.found, nil
}

type fakeReviewEmbedding struct {
	vector domain.Vector
}

func (e fakeReviewEmbedding) EmbedText(ctx context.Context, text string) (domain.Vector, error) {
	if len(e.vector) == 0 {
		return domain.Vector{0.1, 0.2}, nil
	}
	return e.vector, nil
}
