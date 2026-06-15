package review

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"rag-demo/backend/internal/domain"
	"rag-demo/backend/internal/embedding"
	"rag-demo/backend/internal/llm"
	"rag-demo/backend/internal/store"
)

var ErrEmptyQAPair = errors.New("question and answer are required")
var ErrSelectedMessagesNotFound = errors.New("selected messages were not found in this conversation")

type Service struct {
	store     *store.Store
	embedding embedding.Service
	llm       llm.Service
}

func NewService(store *store.Store, embedding embedding.Service, llm llm.Service) *Service {
	return &Service{store: store, embedding: embedding, llm: llm}
}

func (s *Service) DraftQAPair(ctx context.Context, projectID, conversationID uuid.UUID, messageIDs []uuid.UUID) (llm.QAPair, error) {
	messages, err := s.store.FindMessagesByIDs(ctx, projectID, conversationID, messageIDs)
	if err != nil {
		return llm.QAPair{}, err
	}
	if len(messages) != len(messageIDs) {
		return llm.QAPair{}, ErrSelectedMessagesNotFound
	}
	return s.llm.Crystallize(ctx, messages)
}

func (s *Service) Submit(ctx context.Context, projectID, conversationID, operatorID uuid.UUID, pair llm.QAPair) (domain.ReviewItem, error) {
	pair.Question = strings.TrimSpace(pair.Question)
	pair.Answer = strings.TrimSpace(pair.Answer)
	if pair.Question == "" || pair.Answer == "" {
		return domain.ReviewItem{}, ErrEmptyQAPair
	}

	return s.store.CreateReviewItem(ctx, domain.ReviewItem{
		ProjectID:      projectID,
		ConversationID: conversationID,
		SubmittedByID:  operatorID,
		Question:       pair.Question,
		Answer:         pair.Answer,
		Status:         domain.ReviewStatusPending,
	})
}

func (s *Service) Approve(ctx context.Context, itemID, adminID uuid.UUID) (domain.ReviewItem, domain.KnowledgeEntry, error) {
	item, err := s.store.FindReviewItem(ctx, itemID)
	if err != nil {
		return domain.ReviewItem{}, domain.KnowledgeEntry{}, err
	}

	vector, err := s.embedding.EmbedText(ctx, item.Question)
	if err != nil {
		return domain.ReviewItem{}, domain.KnowledgeEntry{}, err
	}

	return s.store.ApproveReviewItem(ctx, itemID, adminID, vector)
}

func (s *Service) Reject(ctx context.Context, itemID, adminID uuid.UUID, reason string) (domain.ReviewItem, error) {
	return s.store.RejectReviewItem(ctx, itemID, adminID, strings.TrimSpace(reason))
}
