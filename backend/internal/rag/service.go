package rag

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"rag-demo/backend/internal/domain"
	"rag-demo/backend/internal/embedding"
	"rag-demo/backend/internal/llm"
	"rag-demo/backend/internal/store"
)

var ErrNoSources = errors.New("public knowledge base has no matching sources")

type Service struct {
	store          Store
	embedding      embedding.Service
	llm            llm.Service
	qaMaxDistance  float64
	retrievalLimit int
}

type Store interface {
	SimilarKnowledgeEntries(ctx context.Context, projectID uuid.UUID, embedding domain.Vector, limit int) ([]store.SimilarKnowledgeEntry, error)
	SimilarDocumentChunks(ctx context.Context, projectID uuid.UUID, embedding domain.Vector, limit int) ([]store.SimilarDocumentChunk, error)
}

type Answer struct {
	Text    string       `json:"text"`
	Sources []llm.Source `json:"sources"`
}

func NewService(store Store, embedding embedding.Service, llm llm.Service, qaMaxDistance float64, retrievalLimit int) *Service {
	if retrievalLimit <= 0 {
		retrievalLimit = 5
	}
	return &Service{
		store:          store,
		embedding:      embedding,
		llm:            llm,
		qaMaxDistance:  qaMaxDistance,
		retrievalLimit: retrievalLimit,
	}
}

func (s *Service) GenerateAnswer(ctx context.Context, projectID uuid.UUID, question string) (Answer, error) {
	// 向量化
	queryEmbedding, err := s.embedding.EmbedText(ctx, question)
	if err != nil {
		return Answer{}, err
	}

	// 分层检索
	sources, err := s.retrieveSources(ctx, projectID, queryEmbedding)
	if err != nil {
		return Answer{}, err
	}
	if len(sources) == 0 {
		return Answer{}, ErrNoSources
	}

	text, err := s.llm.GenerateAnswer(ctx, question, sources)
	if err != nil {
		return Answer{}, err
	}

	return Answer{Text: text, Sources: sources}, nil
}

func (s *Service) retrieveSources(ctx context.Context, projectID uuid.UUID, queryEmbedding domain.Vector) ([]llm.Source, error) {
	entries, err := s.store.SimilarKnowledgeEntries(ctx, projectID, queryEmbedding, s.retrievalLimit)
	if err != nil {
		return nil, err
	}

	sources := make([]llm.Source, 0, s.retrievalLimit*2)
	for _, entry := range entries {
		sources = append(sources, llm.Source{
			Type:     "knowledge_entry",
			ID:       entry.ID.String(),
			Title:    entry.Question,
			Content:  fmt.Sprintf("Q: %s\nA: %s", entry.Question, entry.Answer),
			Distance: entry.Distance,
		})
	}

	needsDocumentFallback := len(entries) == 0 || entries[0].Distance > s.qaMaxDistance
	if !needsDocumentFallback {
		return sources, nil
	}

	chunks, err := s.store.SimilarDocumentChunks(ctx, projectID, queryEmbedding, s.retrievalLimit)
	if err != nil {
		return nil, err
	}
	for _, chunk := range chunks {
		sources = append(sources, llm.Source{
			Type:     "document_chunk",
			ID:       chunk.ID.String(),
			Title:    fmt.Sprintf("Document chunk #%d", chunk.Ordinal+1),
			Content:  chunk.Content,
			Distance: chunk.Distance,
		})
	}

	return sources, nil
}
