package knowledge

import (
	"context"

	"github.com/google/uuid"

	"rag-demo/backend/internal/domain"
	"rag-demo/backend/internal/embedding"
)

type EmbeddingError struct {
	Err error
}

func (e EmbeddingError) Error() string {
	return e.Err.Error()
}

func (e EmbeddingError) Unwrap() error {
	return e.Err
}

type DocumentStore interface {
	CreateDocumentWithChunks(ctx context.Context, document domain.Document, chunks []domain.DocumentChunk) (domain.Document, error)
}

type IngestionService struct {
	store     DocumentStore
	embedding embedding.Service
	chunkSize int
}

type IngestionResult struct {
	Document   domain.Document
	ChunkCount int
}

func NewIngestionService(store DocumentStore, embedding embedding.Service, chunkSize int) *IngestionService {
	return &IngestionService{store: store, embedding: embedding, chunkSize: chunkSize}
}

func (s *IngestionService) IngestMarkdown(ctx context.Context, projectID, createdByID uuid.UUID, fileName string, content []byte) (IngestionResult, error) {
	if err := ValidateMarkdownFileName(fileName); err != nil {
		return IngestionResult{}, err
	}

	chunks, err := SplitMarkdown(string(content), s.chunkSize)
	if err != nil {
		return IngestionResult{}, err
	}

	documentChunks := make([]domain.DocumentChunk, 0, len(chunks))
	for _, chunk := range chunks {
		vector, err := s.embedding.EmbedText(ctx, chunk.Content)
		if err != nil {
			return IngestionResult{}, EmbeddingError{Err: err}
		}
		documentChunks = append(documentChunks, domain.DocumentChunk{
			ProjectID: projectID,
			Ordinal:   chunk.Ordinal,
			Content:   chunk.Content,
			Embedding: vector,
		})
	}

	document, err := s.store.CreateDocumentWithChunks(ctx, domain.Document{
		ProjectID:   projectID,
		FileName:    fileName,
		ContentHash: HashContent(content),
		CreatedByID: createdByID,
	}, documentChunks)
	if err != nil {
		return IngestionResult{}, err
	}

	return IngestionResult{Document: document, ChunkCount: len(documentChunks)}, nil
}
