package httpapi

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"rag-demo/backend/internal/auth"
	"rag-demo/backend/internal/domain"
	"rag-demo/backend/internal/embedding"
	"rag-demo/backend/internal/knowledge"
	"rag-demo/backend/internal/llm"
	"rag-demo/backend/internal/rag"
	"rag-demo/backend/internal/review"
	"rag-demo/backend/internal/store"
)

const claimsKey = "claims"

type Handler struct {
	store     *store.Store
	tokens    auth.TokenService
	embedding embedding.Service
	rag       *rag.Service
	review    *review.Service
}

func NewRouter(store *store.Store, tokens auth.TokenService, embedding embedding.Service, ragService *rag.Service, reviewService *review.Service) http.Handler {
	handler := Handler{
		store:     store,
		tokens:    tokens,
		embedding: embedding,
		rag:       ragService,
		review:    reviewService,
	}

	router := gin.Default()
	router.GET("/healthz", handler.healthz)

	api := router.Group("/api")
	api.POST("/auth/login", handler.login)

	secure := api.Group("")
	secure.Use(handler.authenticate)
	secure.GET("/projects", handler.listProjects)
	secure.GET("/projects/:projectID/knowledge-entries", handler.listKnowledgeEntries)
	secure.POST("/projects/:projectID/conversations", handler.createConversation)
	secure.GET("/projects/:projectID/conversations", handler.listConversations)
	secure.GET("/projects/:projectID/conversations/:conversationID/messages", handler.listMessages)
	secure.POST("/projects/:projectID/conversations/:conversationID/messages", handler.askQuestion)
	secure.POST("/projects/:projectID/conversations/:conversationID/crystallizations/draft", handler.draftCrystallization)
	secure.POST("/projects/:projectID/conversations/:conversationID/review-items", handler.submitReviewItem)

	admin := secure.Group("/admin")
	admin.Use(requireAdmin)
	admin.POST("/projects", handler.createProject)
	admin.POST("/users", handler.createUser)
	admin.GET("/users", handler.listUsers)
	admin.POST("/projects/:projectID/documents", handler.uploadDocument)
	admin.GET("/review-items", handler.listReviewItems)
	admin.POST("/review-items/:reviewItemID/approve", handler.approveReviewItem)
	admin.POST("/review-items/:reviewItemID/reject", handler.rejectReviewItem)

	return router
}

func (h Handler) healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h Handler) authenticate(c *gin.Context) {
	header := c.GetHeader("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		respondError(c, http.StatusUnauthorized, "missing bearer token")
		c.Abort()
		return
	}

	claims, err := h.tokens.Parse(strings.TrimPrefix(header, "Bearer "))
	if err != nil {
		respondError(c, http.StatusUnauthorized, "invalid token")
		c.Abort()
		return
	}

	c.Set(claimsKey, claims)
	c.Next()
}

func requireAdmin(c *gin.Context) {
	if err := auth.RequireAdmin(mustClaims(c)); err != nil {
		respondError(c, http.StatusForbidden, "admin role required")
		c.Abort()
		return
	}
	c.Next()
}

func (h Handler) login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid login payload")
		return
	}

	user, err := h.store.FindUserByUsername(c.Request.Context(), strings.TrimSpace(req.Username))
	if err != nil || !auth.CheckPassword(user.PasswordHash, req.Password) {
		respondError(c, http.StatusUnauthorized, "invalid username or password")
		return
	}

	token, err := h.tokens.Issue(user)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to issue token")
		return
	}

	c.JSON(http.StatusOK, loginResponse{Token: token, User: user})
}

func (h Handler) createProject(c *gin.Context) {
	var req createProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		respondError(c, http.StatusBadRequest, "project name is required")
		return
	}

	project, err := h.store.CreateProject(c.Request.Context(), strings.TrimSpace(req.Name))
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	c.JSON(http.StatusCreated, project)
}

func (h Handler) listProjects(c *gin.Context) {
	projects, err := h.store.ListProjectsForUser(c.Request.Context(), mustClaims(c))
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to list projects")
		return
	}
	c.JSON(http.StatusOK, projects)
}

func (h Handler) createUser(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid user payload")
		return
	}

	role := domain.Role(req.Role)
	if role != domain.RoleAdmin && role != domain.RoleOperator {
		respondError(c, http.StatusBadRequest, "role must be admin or operator")
		return
	}

	var projectID *uuid.UUID
	if req.ProjectID != nil {
		parsed, err := uuid.Parse(*req.ProjectID)
		if err != nil {
			respondError(c, http.StatusBadRequest, "invalid project_id")
			return
		}
		exists, err := h.store.ProjectExists(c.Request.Context(), parsed)
		if err != nil {
			respondError(c, http.StatusInternalServerError, "failed to verify project")
			return
		}
		if !exists {
			respondError(c, http.StatusBadRequest, "project does not exist")
			return
		}
		projectID = &parsed
	}

	user, err := h.store.CreateUser(c.Request.Context(), strings.TrimSpace(req.Username), req.Password, role, projectID)
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	c.JSON(http.StatusCreated, user)
}

func (h Handler) listUsers(c *gin.Context) {
	users, err := h.store.ListUsers(c.Request.Context())
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to list users")
		return
	}
	c.JSON(http.StatusOK, users)
}

func (h Handler) uploadDocument(c *gin.Context) {
	projectID, ok := h.authorizeProject(c)
	if !ok {
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		respondError(c, http.StatusBadRequest, "file is required")
		return
	}
	if err := knowledge.ValidateMarkdownFileName(fileHeader.Filename); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		respondError(c, http.StatusBadRequest, "failed to open uploaded file")
		return
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		respondError(c, http.StatusBadRequest, "failed to read uploaded file")
		return
	}

	chunks, err := knowledge.SplitMarkdown(string(content), 1600)
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	documentChunks := make([]domain.DocumentChunk, 0, len(chunks))
	for _, chunk := range chunks {
		vector, err := h.embedding.EmbedText(c.Request.Context(), chunk.Content)
		if err != nil {
			respondError(c, http.StatusBadGateway, "failed to embed document chunk: "+err.Error())
			return
		}
		documentChunks = append(documentChunks, domain.DocumentChunk{
			ProjectID: projectID,
			Ordinal:   chunk.Ordinal,
			Content:   chunk.Content,
			Embedding: vector,
		})
	}

	document, err := h.store.CreateDocumentWithChunks(c.Request.Context(), domain.Document{
		ProjectID:   projectID,
		FileName:    fileHeader.Filename,
		ContentHash: knowledge.HashContent(content),
		CreatedByID: mustClaims(c).UserID,
	}, documentChunks)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to store document")
		return
	}

	c.JSON(http.StatusCreated, uploadDocumentResponse{Document: document, ChunkCount: len(documentChunks)})
}

func (h Handler) createConversation(c *gin.Context) {
	projectID, ok := h.authorizeProject(c)
	if !ok {
		return
	}

	var req createConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid conversation payload")
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = defaultConversationTitle
	}

	conversation, err := h.store.CreateConversation(c.Request.Context(), projectID, mustClaims(c).UserID, title)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to create conversation")
		return
	}
	c.JSON(http.StatusCreated, conversation)
}

func (h Handler) listConversations(c *gin.Context) {
	projectID, ok := h.authorizeProject(c)
	if !ok {
		return
	}

	conversations, err := h.store.ListConversations(c.Request.Context(), projectID, mustClaims(c).UserID)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to list conversations")
		return
	}
	c.JSON(http.StatusOK, conversations)
}

func (h Handler) listMessages(c *gin.Context) {
	projectID, conversationID, ok := h.authorizeConversation(c)
	if !ok {
		return
	}

	messages, err := h.store.ListMessages(c.Request.Context(), projectID, conversationID)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to list messages")
		return
	}
	c.JSON(http.StatusOK, messages)
}

func (h Handler) askQuestion(c *gin.Context) {
	projectID, conversationID, ok := h.authorizeConversation(c)
	if !ok {
		return
	}

	var req askQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "question content is required")
		return
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		respondError(c, http.StatusBadRequest, "question content is required")
		return
	}

	conversation, err := h.store.FindConversation(c.Request.Context(), projectID, conversationID)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to load conversation")
		return
	}

	operatorMessage, err := h.store.AppendMessage(c.Request.Context(), domain.ConversationMessage{
		ProjectID:      projectID,
		ConversationID: conversationID,
		Role:           domain.MessageRoleOperator,
		Content:        content,
	})
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to store question")
		return
	}

	if title, ok := conversationTitleUpdate(conversation.Title, content); ok {
		err := h.store.UpdateConversationTitleIfCurrent(
			c.Request.Context(),
			projectID,
			conversationID,
			defaultConversationTitle,
			title,
		)
		if err != nil {
			respondError(c, http.StatusInternalServerError, "failed to update conversation title")
			return
		}
	}

	answer, err := h.rag.AnswerQuestion(c.Request.Context(), projectID, conversationID, content)
	if err != nil {
		respondError(c, upstreamStatus(err), err.Error())
		return
	}

	c.JSON(http.StatusCreated, askQuestionResponse{Question: operatorMessage, Answer: answer.Message, Sources: answer.Sources})
}

func (h Handler) draftCrystallization(c *gin.Context) {
	projectID, conversationID, ok := h.authorizeConversation(c)
	if !ok {
		return
	}

	var req draftCrystallizationRequest
	if err := c.ShouldBindJSON(&req); err != nil || len(req.MessageIDs) == 0 {
		respondError(c, http.StatusBadRequest, "message_ids are required")
		return
	}

	messageIDs, err := parseUUIDList(req.MessageIDs)
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid message_ids")
		return
	}

	pair, err := h.review.DraftQAPair(c.Request.Context(), projectID, conversationID, messageIDs)
	if err != nil {
		respondError(c, upstreamStatus(err), err.Error())
		return
	}

	c.JSON(http.StatusOK, pair)
}

func (h Handler) submitReviewItem(c *gin.Context) {
	projectID, conversationID, ok := h.authorizeConversation(c)
	if !ok {
		return
	}

	var req submitReviewItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid review item payload")
		return
	}

	item, err := h.review.Submit(c.Request.Context(), projectID, conversationID, mustClaims(c).UserID, llm.QAPair{
		Question: req.Question,
		Answer:   req.Answer,
	})
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	c.JSON(http.StatusCreated, item)
}

func (h Handler) listReviewItems(c *gin.Context) {
	var status *domain.ReviewStatus
	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		parsed := domain.ReviewStatus(raw)
		status = &parsed
	}

	items, err := h.store.ListReviewItems(c.Request.Context(), status)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to list review items")
		return
	}

	c.JSON(http.StatusOK, items)
}

func (h Handler) approveReviewItem(c *gin.Context) {
	itemID, ok := parseParamUUID(c, "reviewItemID")
	if !ok {
		return
	}

	item, entry, err := h.review.Approve(c.Request.Context(), itemID, mustClaims(c).UserID)
	if err != nil {
		respondError(c, upstreamStatus(err), err.Error())
		return
	}

	c.JSON(http.StatusOK, approveReviewItemResponse{ReviewItem: item, KnowledgeEntry: entry})
}

func (h Handler) rejectReviewItem(c *gin.Context) {
	itemID, ok := parseParamUUID(c, "reviewItemID")
	if !ok {
		return
	}

	var req rejectReviewItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid reject payload")
		return
	}

	item, err := h.review.Reject(c.Request.Context(), itemID, mustClaims(c).UserID, req.Reason)
	if err != nil {
		respondError(c, upstreamStatus(err), err.Error())
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h Handler) listKnowledgeEntries(c *gin.Context) {
	projectID, ok := h.authorizeProject(c)
	if !ok {
		return
	}

	entries, err := h.store.ListKnowledgeEntries(c.Request.Context(), projectID)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to list knowledge entries")
		return
	}
	c.JSON(http.StatusOK, entries)
}

func (h Handler) authorizeProject(c *gin.Context) (uuid.UUID, bool) {
	projectID, ok := parseParamUUID(c, "projectID")
	if !ok {
		return uuid.Nil, false
	}
	if !auth.CanAccessProject(mustClaims(c), projectID) {
		respondError(c, http.StatusForbidden, "project access denied")
		return uuid.Nil, false
	}
	return projectID, true
}

func (h Handler) authorizeConversation(c *gin.Context) (uuid.UUID, uuid.UUID, bool) {
	projectID, ok := h.authorizeProject(c)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}
	conversationID, ok := parseParamUUID(c, "conversationID")
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}

	conversation, err := h.store.FindConversation(c.Request.Context(), projectID, conversationID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "conversation not found")
			return uuid.Nil, uuid.Nil, false
		}
		respondError(c, http.StatusInternalServerError, "failed to load conversation")
		return uuid.Nil, uuid.Nil, false
	}

	claims := mustClaims(c)
	if claims.Role == domain.RoleOperator && conversation.OperatorID != claims.UserID {
		respondError(c, http.StatusForbidden, "conversation access denied")
		return uuid.Nil, uuid.Nil, false
	}

	return projectID, conversationID, true
}

func parseParamUUID(c *gin.Context, name string) (uuid.UUID, bool) {
	parsed, err := uuid.Parse(c.Param(name))
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid "+name)
		return uuid.Nil, false
	}
	return parsed, true
}

func parseUUIDList(raw []string) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, len(raw))
	for i, value := range raw {
		parsed, err := uuid.Parse(value)
		if err != nil {
			return nil, err
		}
		ids[i] = parsed
	}
	return ids, nil
}

func mustClaims(c *gin.Context) *auth.Claims {
	value, ok := c.Get(claimsKey)
	if !ok {
		return nil
	}
	claims, _ := value.(*auth.Claims)
	return claims
}

func upstreamStatus(err error) int {
	switch {
	case errors.Is(err, review.ErrSelectedMessagesNotFound), errors.Is(err, review.ErrEmptyQAPair):
		return http.StatusBadRequest
	case errors.Is(err, embedding.ErrMissingAPIKey), errors.Is(err, llm.ErrMissingAPIKey):
		return http.StatusBadGateway
	case errors.Is(err, rag.ErrNoSources):
		return http.StatusNotFound
	case errors.Is(err, gorm.ErrRecordNotFound):
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}

func respondError(c *gin.Context, status int, message string) {
	c.JSON(status, errorResponse{Error: message})
}

type errorResponse struct {
	Error string `json:"error"`
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type loginResponse struct {
	Token string      `json:"token"`
	User  domain.User `json:"user"`
}

type createProjectRequest struct {
	Name string `json:"name" binding:"required"`
}

type createUserRequest struct {
	Username  string  `json:"username" binding:"required"`
	Password  string  `json:"password" binding:"required"`
	Role      string  `json:"role" binding:"required"`
	ProjectID *string `json:"project_id"`
}

type uploadDocumentResponse struct {
	Document   domain.Document `json:"document"`
	ChunkCount int             `json:"chunk_count"`
}

type createConversationRequest struct {
	Title string `json:"title"`
}

type askQuestionRequest struct {
	Content string `json:"content" binding:"required"`
}

type askQuestionResponse struct {
	Question domain.ConversationMessage `json:"question"`
	Answer   domain.ConversationMessage `json:"answer"`
	Sources  []llm.Source               `json:"sources"`
}

type draftCrystallizationRequest struct {
	MessageIDs []string `json:"message_ids" binding:"required"`
}

type submitReviewItemRequest struct {
	Question string `json:"question" binding:"required"`
	Answer   string `json:"answer" binding:"required"`
}

type approveReviewItemResponse struct {
	ReviewItem     domain.ReviewItem     `json:"review_item"`
	KnowledgeEntry domain.KnowledgeEntry `json:"knowledge_entry"`
}

type rejectReviewItemRequest struct {
	Reason string `json:"reason"`
}
