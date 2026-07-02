package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"rag-demo/backend/internal/auth"
	"rag-demo/backend/internal/domain"
)

type Store struct {
	db *gorm.DB
}

func Open(databaseURL string) (*Store, error) {
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (s *Store) DB() *gorm.DB {
	return s.db
}

func (s *Store) Migrate(ctx context.Context) error {
	if err := s.db.WithContext(ctx).Exec("CREATE EXTENSION IF NOT EXISTS vector").Error; err != nil {
		return err
	}

	return s.db.WithContext(ctx).AutoMigrate(migratedModels()...)
}

func migratedModels() []any {
	return []any{
		&domain.Project{},
		&domain.User{},
		&domain.Document{},
		&domain.DocumentChunk{},
		&domain.KnowledgeEntry{},
		&domain.Conversation{},
		&domain.ConversationMessage{},
		&domain.RetrievalTrace{},
		&domain.ReviewItem{},
	}
}

func (s *Store) EnsureAdmin(ctx context.Context, username, password string) error {
	var count int64
	if err := s.db.WithContext(ctx).Model(&domain.User{}).Where("role = ?", domain.RoleAdmin).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}

	return s.db.WithContext(ctx).Create(&domain.User{
		Username:     username,
		PasswordHash: hash,
		Role:         domain.RoleAdmin,
	}).Error
}

func (s *Store) FindUserByUsername(ctx context.Context, username string) (domain.User, error) {
	var user domain.User
	err := s.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	return user, err
}

func (s *Store) CreateProject(ctx context.Context, name string) (domain.Project, error) {
	project := domain.Project{Name: name}
	err := s.db.WithContext(ctx).Create(&project).Error
	return project, err
}

func (s *Store) ListProjectsForUser(ctx context.Context, claims *auth.Claims) ([]domain.Project, error) {
	var projects []domain.Project
	query := s.db.WithContext(ctx).Order("created_at desc")
	if claims.Role == domain.RoleOperator {
		if claims.ProjectID == nil {
			return projects, nil
		}
		query = query.Where("id = ?", *claims.ProjectID)
	}
	return projects, query.Find(&projects).Error
}

func (s *Store) ProjectExists(ctx context.Context, projectID uuid.UUID) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).Model(&domain.Project{}).Where("id = ?", projectID).Count(&count).Error
	return count > 0, err
}

func (s *Store) CreateUser(ctx context.Context, username, password string, role domain.Role, projectID *uuid.UUID) (domain.User, error) {
	if role == domain.RoleOperator && projectID == nil {
		return domain.User{}, errors.New("operator must bind to a project")
	}
	if role == domain.RoleAdmin {
		projectID = nil
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return domain.User{}, err
	}

	user := domain.User{
		Username:     username,
		PasswordHash: hash,
		Role:         role,
		ProjectID:    projectID,
	}
	err = s.db.WithContext(ctx).Create(&user).Error
	return user, err
}

func (s *Store) ListUsers(ctx context.Context) ([]domain.User, error) {
	var users []domain.User
	err := s.db.WithContext(ctx).Preload("Project").Order("created_at desc").Find(&users).Error
	return users, err
}

func (s *Store) CreateDocumentWithChunks(ctx context.Context, document domain.Document, chunks []domain.DocumentChunk) (domain.Document, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&document).Error; err != nil {
			return err
		}
		for i := range chunks {
			chunks[i].DocumentID = document.ID
		}
		if len(chunks) > 0 {
			if err := tx.Create(&chunks).Error; err != nil {
				return err
			}
		}
		return nil
	})

	return document, err
}

func (s *Store) CreateConversation(ctx context.Context, projectID, operatorID uuid.UUID, title string) (domain.Conversation, error) {
	conversation := domain.Conversation{
		ProjectID:  projectID,
		OperatorID: operatorID,
		Title:      title,
	}
	err := s.db.WithContext(ctx).Create(&conversation).Error
	return conversation, err
}

func (s *Store) ListConversations(ctx context.Context, projectID, operatorID uuid.UUID) ([]domain.Conversation, error) {
	var conversations []domain.Conversation
	err := s.db.WithContext(ctx).
		Where("project_id = ? AND operator_id = ?", projectID, operatorID).
		Order("updated_at desc").
		Find(&conversations).Error
	return conversations, err
}

func (s *Store) FindConversation(ctx context.Context, projectID, conversationID uuid.UUID) (domain.Conversation, error) {
	var conversation domain.Conversation
	err := s.db.WithContext(ctx).
		Where("project_id = ? AND id = ?", projectID, conversationID).
		First(&conversation).Error
	return conversation, err
}

func (s *Store) UpdateConversationTitleIfCurrent(ctx context.Context, projectID, conversationID uuid.UUID, currentTitle, nextTitle string) error {
	return s.db.WithContext(ctx).
		Model(&domain.Conversation{}).
		Where("project_id = ? AND id = ? AND title = ?", projectID, conversationID, currentTitle).
		Updates(map[string]any{
			"title":      nextTitle,
			"updated_at": time.Now(),
		}).
		Error
}

func (s *Store) AppendMessage(ctx context.Context, message domain.ConversationMessage) (domain.ConversationMessage, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&message).Error; err != nil {
			return err
		}
		return tx.Model(&domain.Conversation{}).
			Where("id = ?", message.ConversationID).
			Update("updated_at", time.Now()).
			Error
	})
	return message, err
}

func (s *Store) AppendMessageWithTrace(ctx context.Context, message domain.ConversationMessage, trace domain.RetrievalTrace) (domain.ConversationMessage, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&message).Error; err != nil {
			return err
		}

		trace.ProjectID = message.ProjectID
		trace.ConversationID = message.ConversationID
		trace.AssistantMessageID = message.ID
		normalizeRetrievalTrace(&trace)
		if err := tx.Create(&trace).Error; err != nil {
			return err
		}

		return tx.Model(&domain.Conversation{}).
			Where("id = ?", message.ConversationID).
			Update("updated_at", time.Now()).
			Error
	})
	return message, err
}

func (s *Store) ListMessages(ctx context.Context, projectID, conversationID uuid.UUID) ([]domain.ConversationMessage, error) {
	var messages []domain.ConversationMessage
	err := s.db.WithContext(ctx).
		Where("project_id = ? AND conversation_id = ?", projectID, conversationID).
		Order("created_at asc").
		Find(&messages).Error
	return messages, err
}

func (s *Store) FindMessagesByIDs(ctx context.Context, projectID, conversationID uuid.UUID, ids []uuid.UUID) ([]domain.ConversationMessage, error) {
	var messages []domain.ConversationMessage
	err := s.db.WithContext(ctx).
		Where("project_id = ? AND conversation_id = ? AND id IN ?", projectID, conversationID, ids).
		Order("created_at asc").
		Find(&messages).Error
	return messages, err
}

func (s *Store) FindRetrievalTraceByAssistantMessage(ctx context.Context, assistantMessageID uuid.UUID) (domain.RetrievalTrace, error) {
	var trace domain.RetrievalTrace
	err := s.db.WithContext(ctx).
		Where("assistant_message_id = ?", assistantMessageID).
		First(&trace).Error
	return trace, err
}

func (s *Store) DeleteConversation(ctx context.Context, projectID, conversationID uuid.UUID) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, model := range conversationScopedModelsForDelete() {
			if err := tx.Where("project_id = ? AND conversation_id = ?", projectID, conversationID).
				Delete(model).Error; err != nil {
				return err
			}
		}
		return tx.Where("project_id = ? AND id = ?", projectID, conversationID).
			Delete(&domain.Conversation{}).Error
	})
}

func conversationScopedModelsForDelete() []any {
	return []any{
		&domain.RetrievalTrace{},
		&domain.ConversationMessage{},
	}
}

func normalizeRetrievalTrace(trace *domain.RetrievalTrace) {
	if trace.KeywordQueries == nil {
		trace.KeywordQueries = []string{}
	}
	if trace.SubQuestions == nil {
		trace.SubQuestions = []string{}
	}
	if trace.QueryHits == nil {
		trace.QueryHits = []domain.RetrievalTraceQueryHit{}
	}
	if trace.FinalSources == nil {
		trace.FinalSources = []domain.RetrievalTraceFinalSource{}
	}
}

type SimilarKnowledgeEntry struct {
	domain.KnowledgeEntry
	Distance float64 `json:"distance"`
}

type SimilarDocumentChunk struct {
	domain.DocumentChunk
	Distance float64 `json:"distance"`
}

func (s *Store) SimilarKnowledgeEntries(ctx context.Context, projectID uuid.UUID, embedding domain.Vector, limit int) ([]SimilarKnowledgeEntry, error) {
	var entries []SimilarKnowledgeEntry
	err := s.db.WithContext(ctx).
		Raw(`
			SELECT *, embedding <=> ?::vector AS distance
			FROM knowledge_entries
			WHERE project_id = ? AND deleted_at IS NULL
			ORDER BY embedding <=> ?::vector
			LIMIT ?
		`, embedding, projectID, embedding, limit).
		Scan(&entries).
		Error
	return entries, err
}

func (s *Store) SimilarDocumentChunks(ctx context.Context, projectID uuid.UUID, embedding domain.Vector, limit int) ([]SimilarDocumentChunk, error) {
	var chunks []SimilarDocumentChunk
	err := s.db.WithContext(ctx).
		Raw(`
			SELECT *, embedding <=> ?::vector AS distance
			FROM document_chunks
			WHERE project_id = ? AND deleted_at IS NULL
			ORDER BY embedding <=> ?::vector
			LIMIT ?
		`, embedding, projectID, embedding, limit).
		Scan(&chunks).
		Error
	return chunks, err
}

func (s *Store) CreateReviewItem(ctx context.Context, item domain.ReviewItem) (domain.ReviewItem, error) {
	err := s.db.WithContext(ctx).Create(&item).Error
	return item, err
}

func (s *Store) ListReviewItems(ctx context.Context, status *domain.ReviewStatus) ([]domain.ReviewItem, error) {
	var items []domain.ReviewItem
	query := s.db.WithContext(ctx).Order("created_at asc")
	if status != nil {
		query = query.Where("status = ?", *status)
	}
	err := query.Find(&items).Error
	return items, err
}

func (s *Store) FindReviewItem(ctx context.Context, id uuid.UUID) (domain.ReviewItem, error) {
	var item domain.ReviewItem
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&item).Error
	return item, err
}

func (s *Store) ApproveReviewItem(ctx context.Context, itemID, adminID uuid.UUID, embedding domain.Vector) (domain.ReviewItem, domain.KnowledgeEntry, error) {
	var approved domain.ReviewItem
	var entry domain.KnowledgeEntry
	now := time.Now()

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ? AND status = ?", itemID, domain.ReviewStatusPending).First(&approved).Error; err != nil {
			return err
		}

		approved.Status = domain.ReviewStatusApproved
		approved.ReviewedByID = &adminID
		approved.ReviewedAt = &now
		if err := tx.Save(&approved).Error; err != nil {
			return err
		}

		entry = domain.KnowledgeEntry{
			ProjectID:      approved.ProjectID,
			Question:       approved.Question,
			Answer:         approved.Answer,
			Embedding:      embedding,
			SourceReviewID: &approved.ID,
			CreatedByID:    adminID,
		}
		return tx.Create(&entry).Error
	})

	return approved, entry, err
}

func (s *Store) RejectReviewItem(ctx context.Context, itemID, adminID uuid.UUID, reason string) (domain.ReviewItem, error) {
	var item domain.ReviewItem
	now := time.Now()

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ? AND status = ?", itemID, domain.ReviewStatusPending).First(&item).Error; err != nil {
			return err
		}
		item.Status = domain.ReviewStatusRejected
		item.RejectionReason = reason
		item.ReviewedByID = &adminID
		item.ReviewedAt = &now
		return tx.Save(&item).Error
	})

	return item, err
}

func (s *Store) ListKnowledgeEntries(ctx context.Context, projectID uuid.UUID) ([]domain.KnowledgeEntry, error) {
	var entries []domain.KnowledgeEntry
	err := s.db.WithContext(ctx).
		Where("project_id = ?", projectID).
		Order("created_at desc").
		Find(&entries).Error
	return entries, err
}

func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}

func VectorColumnType(dimension int) string {
	return fmt.Sprintf("vector(%d)", dimension)
}
