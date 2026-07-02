package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"rag-demo/backend/internal/auth"
	"rag-demo/backend/internal/domain"
)

func TestAdminCanReadRetrievalTraceByAssistantMessage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	assistantMessageID := uuid.New()
	traceStore := &fakeTraceStore{
		trace: domain.RetrievalTrace{
			ID:                 uuid.New(),
			ProjectID:          uuid.New(),
			ConversationID:     uuid.New(),
			AssistantMessageID: assistantMessageID,
			OriginalQuestion:   "原始问题 [REDACTED_CREDENTIAL]",
			StandaloneQuery:    "规范问题",
			KeywordQueries:     []string{"关键词"},
			SubQuestions:       []string{"子问题"},
			RewriteStatus:      domain.RewriteStatusSucceeded,
			FinalSources: []domain.RetrievalTraceFinalSource{{
				SourceType: "knowledge_entry",
				SourceID:   "entry-1",
				FinalScore: 0.42,
			}},
		},
	}
	tokens := auth.NewTokenService("secret", "test", time.Hour)
	router := traceTestRouter(tokens, traceStore)
	token := issueTestToken(t, tokens, domain.User{ID: uuid.New(), Username: "admin", Role: domain.RoleAdmin})

	req := httptest.NewRequest(http.MethodGet, "/api/admin/retrieval-traces/"+assistantMessageID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got domain.RetrievalTrace
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.AssistantMessageID != assistantMessageID {
		t.Fatalf("assistant_message_id = %s", got.AssistantMessageID)
	}
	if got.OriginalQuestion != "原始问题 [REDACTED_CREDENTIAL]" {
		t.Fatalf("original_question = %q", got.OriginalQuestion)
	}
	if got.FinalSources[0].FinalScore != 0.42 {
		t.Fatalf("final_sources = %#v", got.FinalSources)
	}
	if traceStore.requestedAssistantMessageID != assistantMessageID {
		t.Fatalf("store requested assistant message ID = %s", traceStore.requestedAssistantMessageID)
	}
}

func TestOperatorCannotReadRetrievalTrace(t *testing.T) {
	gin.SetMode(gin.TestMode)
	traceStore := &fakeTraceStore{}
	tokens := auth.NewTokenService("secret", "test", time.Hour)
	router := traceTestRouter(tokens, traceStore)
	projectID := uuid.New()
	token := issueTestToken(t, tokens, domain.User{ID: uuid.New(), Username: "operator", Role: domain.RoleOperator, ProjectID: &projectID})

	req := httptest.NewRequest(http.MethodGet, "/api/admin/retrieval-traces/"+uuid.New().String(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	if traceStore.called {
		t.Fatal("operator request should not reach trace store")
	}
}

func traceTestRouter(tokens auth.TokenService, traceStore *fakeTraceStore) http.Handler {
	handler := Handler{tokens: tokens, traceStore: traceStore}
	router := gin.New()
	api := router.Group("/api")
	secure := api.Group("")
	secure.Use(handler.authenticate)
	admin := secure.Group("/admin")
	admin.Use(requireAdmin)
	admin.GET("/retrieval-traces/:assistantMessageID", handler.getRetrievalTrace)
	return router
}

func issueTestToken(t *testing.T, tokens auth.TokenService, user domain.User) string {
	t.Helper()
	token, err := tokens.Issue(user)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	return token
}

type fakeTraceStore struct {
	trace                       domain.RetrievalTrace
	called                      bool
	requestedAssistantMessageID uuid.UUID
}

func (s *fakeTraceStore) FindRetrievalTraceByAssistantMessage(ctx context.Context, assistantMessageID uuid.UUID) (domain.RetrievalTrace, error) {
	s.called = true
	s.requestedAssistantMessageID = assistantMessageID
	return s.trace, nil
}
