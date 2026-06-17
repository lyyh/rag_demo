package knowledge

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"rag-demo/backend/internal/domain"
)

func TestIngestionServiceCreatesDocumentWithEmbeddedChunks(t *testing.T) {
	projectID := uuid.New()
	adminID := uuid.New()
	content := []byte("# 登录问题\n\n检查账号状态。\n\n# 配置问题\n\n检查配置项。")
	store := &fakeDocumentStore{}
	embedder := &fakeEmbeddingService{
		vectors: []domain.Vector{
			{0.1, 0.2, 0.3},
			{0.4, 0.5, 0.6},
		},
	}
	service := NewIngestionService(store, embedder, 1600)

	result, err := service.IngestMarkdown(context.Background(), projectID, adminID, "guide.md", content)
	if err != nil {
		t.Fatalf("IngestMarkdown() error = %v", err)
	}

	if result.ChunkCount != 2 {
		t.Fatalf("ChunkCount = %d, want 2", result.ChunkCount)
	}
	if result.Document.FileName != "guide.md" {
		t.Fatalf("FileName = %q", result.Document.FileName)
	}
	if store.document.ProjectID != projectID {
		t.Fatalf("ProjectID = %s, want %s", store.document.ProjectID, projectID)
	}
	if store.document.CreatedByID != adminID {
		t.Fatalf("CreatedByID = %s, want %s", store.document.CreatedByID, adminID)
	}
	if store.document.ContentHash != HashContent(content) {
		t.Fatalf("ContentHash = %q, want %q", store.document.ContentHash, HashContent(content))
	}
	if len(store.chunks) != 2 {
		t.Fatalf("stored chunks = %d, want 2", len(store.chunks))
	}
	if store.chunks[0].ProjectID != projectID || store.chunks[1].ProjectID != projectID {
		t.Fatalf("chunk project IDs = %s, %s; want %s", store.chunks[0].ProjectID, store.chunks[1].ProjectID, projectID)
	}
	if store.chunks[0].Ordinal != 0 || store.chunks[1].Ordinal != 1 {
		t.Fatalf("chunk ordinals = %d, %d; want 0, 1", store.chunks[0].Ordinal, store.chunks[1].Ordinal)
	}
	if len(store.chunks[0].Embedding) != 3 || store.chunks[0].Embedding[0] != 0.1 {
		t.Fatalf("first chunk embedding = %#v", store.chunks[0].Embedding)
	}
	if len(embedder.texts) != 2 || embedder.texts[0] == "" || embedder.texts[1] == "" {
		t.Fatalf("embedded texts = %#v", embedder.texts)
	}
}

func TestIngestionServiceReturnsEmbeddingErrorBeforeStoringDocument(t *testing.T) {
	wantErr := errors.New("embedding unavailable")
	store := &fakeDocumentStore{}
	service := NewIngestionService(store, &fakeEmbeddingService{err: wantErr}, 1600)

	_, err := service.IngestMarkdown(context.Background(), uuid.New(), uuid.New(), "guide.md", []byte("# 标题\n\n内容"))

	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
	if store.called {
		t.Fatal("expected document not to be stored when embedding fails")
	}
}

func TestIngestionServiceValidatesMarkdownInput(t *testing.T) {
	service := NewIngestionService(&fakeDocumentStore{}, &fakeEmbeddingService{}, 1600)

	_, err := service.IngestMarkdown(context.Background(), uuid.New(), uuid.New(), "guide.pdf", []byte("content"))
	if !errors.Is(err, ErrUnsupportedDocumentFormat) {
		t.Fatalf("unsupported format error = %v, want %v", err, ErrUnsupportedDocumentFormat)
	}

	_, err = service.IngestMarkdown(context.Background(), uuid.New(), uuid.New(), "guide.md", []byte(" \n "))
	if !errors.Is(err, ErrEmptyDocument) {
		t.Fatalf("empty document error = %v, want %v", err, ErrEmptyDocument)
	}
}

type fakeDocumentStore struct {
	called   bool
	document domain.Document
	chunks   []domain.DocumentChunk
	err      error
}

func (s *fakeDocumentStore) CreateDocumentWithChunks(ctx context.Context, document domain.Document, chunks []domain.DocumentChunk) (domain.Document, error) {
	s.called = true
	s.document = document
	s.chunks = append([]domain.DocumentChunk(nil), chunks...)
	if s.err != nil {
		return domain.Document{}, s.err
	}
	return document, nil
}

type fakeEmbeddingService struct {
	vectors []domain.Vector
	texts   []string
	err     error
}

func (s *fakeEmbeddingService) EmbedText(ctx context.Context, text string) (domain.Vector, error) {
	if s.err != nil {
		return nil, s.err
	}
	s.texts = append(s.texts, text)
	if len(s.vectors) == 0 {
		return domain.Vector{0.1, 0.2, 0.3}, nil
	}
	vector := s.vectors[0]
	s.vectors = s.vectors[1:]
	return vector, nil
}
