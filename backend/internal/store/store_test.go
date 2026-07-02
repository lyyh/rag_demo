package store

import (
	"testing"

	"rag-demo/backend/internal/domain"
)

func TestMigratedModelsIncludesRetrievalTrace(t *testing.T) {
	found := false
	for _, model := range migratedModels() {
		if _, ok := model.(*domain.RetrievalTrace); ok {
			found = true
			break
		}
	}

	if !found {
		t.Fatal("migrated models should include RetrievalTrace")
	}
}

func TestNormalizeRetrievalTraceInitializesJSONSlices(t *testing.T) {
	trace := domain.RetrievalTrace{}

	normalizeRetrievalTrace(&trace)

	if trace.KeywordQueries == nil {
		t.Fatal("KeywordQueries is nil")
	}
	if trace.SubQuestions == nil {
		t.Fatal("SubQuestions is nil")
	}
	if trace.QueryHits == nil {
		t.Fatal("QueryHits is nil")
	}
	if trace.FinalSources == nil {
		t.Fatal("FinalSources is nil")
	}
}

func TestConversationScopedModelsForDeleteIncludesRetrievalTraceBeforeMessages(t *testing.T) {
	models := conversationScopedModelsForDelete()
	if len(models) < 2 {
		t.Fatalf("models = %#v", models)
	}
	if _, ok := models[0].(*domain.RetrievalTrace); !ok {
		t.Fatalf("first deleted model = %T, want RetrievalTrace", models[0])
	}
	if _, ok := models[1].(*domain.ConversationMessage); !ok {
		t.Fatalf("second deleted model = %T, want ConversationMessage", models[1])
	}
}
