package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Role string

const (
	RoleAdmin    Role = "admin"
	RoleOperator Role = "operator"
)

type MessageRole string

const (
	MessageRoleOperator  MessageRole = "operator"
	MessageRoleAssistant MessageRole = "assistant"
)

type ReviewStatus string

const (
	ReviewStatusPending  ReviewStatus = "pending"
	ReviewStatusApproved ReviewStatus = "approved"
	ReviewStatusRejected ReviewStatus = "rejected"
)

type Project struct {
	ID        uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey"`
	Name      string         `json:"name" gorm:"uniqueIndex;not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

func (p *Project) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

type User struct {
	ID           uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey"`
	Username     string         `json:"username" gorm:"uniqueIndex;not null"`
	PasswordHash string         `json:"-" gorm:"not null"`
	Role         Role           `json:"role" gorm:"not null"`
	ProjectID    *uuid.UUID     `json:"project_id" gorm:"type:uuid;index"`
	Project      *Project       `json:"project,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

type Document struct {
	ID          uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey"`
	ProjectID   uuid.UUID      `json:"project_id" gorm:"type:uuid;not null;index"`
	Project     Project        `json:"-"`
	FileName    string         `json:"file_name" gorm:"not null"`
	ContentHash string         `json:"content_hash" gorm:"not null;index"`
	CreatedByID uuid.UUID      `json:"created_by_id" gorm:"type:uuid;not null"`
	CreatedBy   User           `json:"-"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

func (d *Document) BeforeCreate(tx *gorm.DB) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}
	return nil
}

type DocumentChunk struct {
	ID         uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey"`
	ProjectID  uuid.UUID      `json:"project_id" gorm:"type:uuid;not null;index"`
	DocumentID uuid.UUID      `json:"document_id" gorm:"type:uuid;not null;index"`
	Ordinal    int            `json:"ordinal" gorm:"not null"`
	Content    string         `json:"content" gorm:"type:text;not null"`
	Embedding  Vector         `json:"-" gorm:"type:vector(1024);not null"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}

func (c *DocumentChunk) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

type KnowledgeEntry struct {
	ID             uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey"`
	ProjectID      uuid.UUID      `json:"project_id" gorm:"type:uuid;not null;index"`
	Question       string         `json:"question" gorm:"type:text;not null"`
	Answer         string         `json:"answer" gorm:"type:text;not null"`
	Embedding      Vector         `json:"-" gorm:"type:vector(1024);not null"`
	SourceReviewID *uuid.UUID     `json:"source_review_id" gorm:"type:uuid;index"`
	CreatedByID    uuid.UUID      `json:"created_by_id" gorm:"type:uuid;not null"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`
}

func (e *KnowledgeEntry) BeforeCreate(tx *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	return nil
}

type Conversation struct {
	ID         uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey"`
	ProjectID  uuid.UUID      `json:"project_id" gorm:"type:uuid;not null;index"`
	OperatorID uuid.UUID      `json:"operator_id" gorm:"type:uuid;not null;index"`
	Title      string         `json:"title" gorm:"not null"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}

func (c *Conversation) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

type ConversationMessage struct {
	ID             uuid.UUID   `json:"id" gorm:"type:uuid;primaryKey"`
	ProjectID      uuid.UUID   `json:"project_id" gorm:"type:uuid;not null;index"`
	ConversationID uuid.UUID   `json:"conversation_id" gorm:"type:uuid;not null;index"`
	Role           MessageRole `json:"role" gorm:"not null"`
	Content        string      `json:"content" gorm:"type:text;not null"`
	CreatedAt      time.Time   `json:"created_at"`
}

func (m *ConversationMessage) BeforeCreate(tx *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return nil
}

type RewriteStatus string

const (
	RewriteStatusSucceeded RewriteStatus = "succeeded"
	RewriteStatusDisabled  RewriteStatus = "disabled"
	RewriteStatusFallback  RewriteStatus = "fallback"
)

type RetrievalTrace struct {
	ID                 uuid.UUID                   `json:"id" gorm:"type:uuid;primaryKey"`
	ProjectID          uuid.UUID                   `json:"project_id" gorm:"type:uuid;not null;index"`
	ConversationID     uuid.UUID                   `json:"conversation_id" gorm:"type:uuid;not null;index"`
	AssistantMessageID uuid.UUID                   `json:"assistant_message_id" gorm:"type:uuid;not null;uniqueIndex"`
	OriginalQuestion   string                      `json:"original_question" gorm:"type:text;not null"`
	StandaloneQuery    string                      `json:"standalone_query" gorm:"type:text;not null"`
	KeywordQueries     []string                    `json:"keyword_queries" gorm:"serializer:json;type:jsonb;not null"`
	SubQuestions       []string                    `json:"sub_questions" gorm:"serializer:json;type:jsonb;not null"`
	RewriteStatus      RewriteStatus               `json:"rewrite_status" gorm:"not null;index"`
	RewriteError       string                      `json:"rewrite_error" gorm:"type:text"`
	QueryHits          []RetrievalTraceQueryHit    `json:"query_hits" gorm:"serializer:json;type:jsonb;not null"`
	FinalSources       []RetrievalTraceFinalSource `json:"final_sources" gorm:"serializer:json;type:jsonb;not null"`
	CreatedAt          time.Time                   `json:"created_at"`
}

func (t *RetrievalTrace) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}

type RetrievalTraceQueryHit struct {
	QueryType  string  `json:"query_type"`
	QueryText  string  `json:"query_text"`
	SourceType string  `json:"source_type"`
	SourceID   string  `json:"source_id"`
	Rank       int     `json:"rank"`
	Distance   float64 `json:"distance"`
}

type RetrievalTraceFinalSource struct {
	SourceType string  `json:"source_type"`
	SourceID   string  `json:"source_id"`
	FinalScore float64 `json:"final_score"`
}

type ReviewItem struct {
	ID              uuid.UUID    `json:"id" gorm:"type:uuid;primaryKey"`
	ProjectID       uuid.UUID    `json:"project_id" gorm:"type:uuid;not null;index"`
	ConversationID  uuid.UUID    `json:"conversation_id" gorm:"type:uuid;not null;index"`
	SubmittedByID   uuid.UUID    `json:"submitted_by_id" gorm:"type:uuid;not null;index"`
	Question        string       `json:"question" gorm:"type:text;not null"`
	Answer          string       `json:"answer" gorm:"type:text;not null"`
	Status          ReviewStatus `json:"status" gorm:"not null;index"`
	RejectionReason string       `json:"rejection_reason" gorm:"type:text"`
	ReviewedByID    *uuid.UUID   `json:"reviewed_by_id" gorm:"type:uuid;index"`
	ReviewedAt      *time.Time   `json:"reviewed_at"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`
}

func (i *ReviewItem) BeforeCreate(tx *gorm.DB) error {
	if i.ID == uuid.Nil {
		i.ID = uuid.New()
	}
	if i.Status == "" {
		i.Status = ReviewStatusPending
	}
	return nil
}
