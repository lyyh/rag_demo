package rag

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"rag-demo/backend/internal/domain"
	"rag-demo/backend/internal/llm"
	"rag-demo/backend/internal/store"
)

func TestGenerateAnswerUsesSuccessfulQueryRewrite(t *testing.T) {
	projectID := uuid.New()
	entryID := uuid.New()
	store := &fakeRAGStore{
		entries: []store.SimilarKnowledgeEntry{{
			KnowledgeEntry: domain.KnowledgeEntry{
				ID:       entryID,
				Question: "如何处理订单同步失败？",
				Answer:   "检查同步任务日志。",
			},
			Distance: 0.12,
		}},
	}
	embedding := &fakeEmbedding{}
	model := &fakeLLM{
		rewriteResult: llm.QueryRewriteResult{
			StandaloneQuery: "如何处理订单同步失败，[REDACTED_CREDENTIAL] 泄漏后怎么办？",
			KeywordQueries:  []string{"订单同步失败"},
			SubQuestions:    []string{},
		},
		answer: "检查同步任务日志。",
	}
	service := NewServiceWithOptions(store, embedding, model, Options{
		QAMaxDistance:       0.35,
		RetrievalLimit:      5,
		QueryRewriteEnabled: true,
	})

	answer, err := service.GenerateAnswer(context.Background(), projectID, "刚才那个同步失败咋办？", manyMessages(8))
	if err != nil {
		t.Fatalf("GenerateAnswer() error = %v", err)
	}

	if len(answer.Sources) != 1 {
		t.Fatalf("sources = %#v", answer.Sources)
	}
	if answer.RetrievalTrace.RewriteStatus != domain.RewriteStatusSucceeded {
		t.Fatalf("rewrite status = %s", answer.RetrievalTrace.RewriteStatus)
	}
	if answer.RetrievalTrace.OriginalQuestion != "刚才那个同步失败咋办？" {
		t.Fatalf("trace original question = %q", answer.RetrievalTrace.OriginalQuestion)
	}
	if answer.RetrievalTrace.StandaloneQuery != "如何处理订单同步失败，[REDACTED_CREDENTIAL] 泄漏后怎么办？" {
		t.Fatalf("trace standalone query = %q", answer.RetrievalTrace.StandaloneQuery)
	}
	if embedding.texts[0] != "如何处理订单同步失败，[REDACTED_CREDENTIAL] 泄漏后怎么办？" {
		t.Fatalf("embedded query = %q", embedding.texts[0])
	}
	if model.answerOriginalQuestion != "刚才那个同步失败咋办？" {
		t.Fatalf("answer original question = %q", model.answerOriginalQuestion)
	}
	if model.answerStandaloneQuery != "如何处理订单同步失败，[REDACTED_CREDENTIAL] 泄漏后怎么办？" {
		t.Fatalf("answer standalone query = %q", model.answerStandaloneQuery)
	}
	if len(model.rewriteMessages) != 6 {
		t.Fatalf("rewrite messages = %d, want 6", len(model.rewriteMessages))
	}
	if model.rewriteMessages[0].Content != "message-3" || model.rewriteMessages[5].Content != "message-8" {
		t.Fatalf("rewrite messages = %#v", model.rewriteMessages)
	}
}

func TestGenerateAnswerSkipsRewriteWhenDisabled(t *testing.T) {
	projectID := uuid.New()
	store := &fakeRAGStore{
		entries: []store.SimilarKnowledgeEntry{{
			KnowledgeEntry: domain.KnowledgeEntry{ID: uuid.New(), Question: "原始问题", Answer: "答案"},
			Distance:       0.1,
		}},
	}
	embedding := &fakeEmbedding{}
	model := &fakeLLM{answer: "答案"}
	service := NewServiceWithOptions(store, embedding, model, Options{
		QAMaxDistance:       0.35,
		RetrievalLimit:      5,
		QueryRewriteEnabled: false,
	})

	answer, err := service.GenerateAnswer(context.Background(), projectID, "原始问题 password=secret", manyMessages(2))
	if err != nil {
		t.Fatalf("GenerateAnswer() error = %v", err)
	}

	if model.rewriteCalled {
		t.Fatal("RewriteQuery() was called while query rewrite was disabled")
	}
	if embedding.texts[0] != "原始问题 password=secret" {
		t.Fatalf("embedded query = %q", embedding.texts[0])
	}
	if model.answerStandaloneQuery != "原始问题 password=secret" {
		t.Fatalf("standalone query = %q", model.answerStandaloneQuery)
	}
	if answer.RetrievalTrace.RewriteStatus != domain.RewriteStatusDisabled {
		t.Fatalf("rewrite status = %s", answer.RetrievalTrace.RewriteStatus)
	}
	if answer.RetrievalTrace.OriginalQuestion != "原始问题 [REDACTED_CREDENTIAL]" {
		t.Fatalf("trace original question = %q", answer.RetrievalTrace.OriginalQuestion)
	}
}

func TestGenerateAnswerFallsBackToOriginalQuestionWhenRewriteFails(t *testing.T) {
	projectID := uuid.New()
	store := &fakeRAGStore{
		entries: []store.SimilarKnowledgeEntry{{
			KnowledgeEntry: domain.KnowledgeEntry{ID: uuid.New(), Question: "原始问题", Answer: "答案"},
			Distance:       0.1,
		}},
	}
	embedding := &fakeEmbedding{}
	model := &fakeLLM{rewriteErr: errors.New("invalid_json"), answer: "答案"}
	service := NewServiceWithOptions(store, embedding, model, Options{
		QAMaxDistance:       0.35,
		RetrievalLimit:      5,
		QueryRewriteEnabled: true,
	})

	answer, err := service.GenerateAnswer(context.Background(), projectID, "原始问题 api_key=secret", manyMessages(2))
	if err != nil {
		t.Fatalf("GenerateAnswer() error = %v", err)
	}

	if embedding.texts[0] != "原始问题 api_key=secret" {
		t.Fatalf("embedded query = %q", embedding.texts[0])
	}
	if model.answerStandaloneQuery != "原始问题 api_key=secret" {
		t.Fatalf("standalone query = %q", model.answerStandaloneQuery)
	}
	if answer.RetrievalTrace.RewriteStatus != domain.RewriteStatusFallback {
		t.Fatalf("rewrite status = %s", answer.RetrievalTrace.RewriteStatus)
	}
	if answer.RetrievalTrace.RewriteError == "" {
		t.Fatal("expected rewrite error in trace")
	}
	if answer.RetrievalTrace.OriginalQuestion != "原始问题 [REDACTED_CREDENTIAL]" {
		t.Fatalf("trace original question = %q", answer.RetrievalTrace.OriginalQuestion)
	}
}

func TestGenerateAnswerRetrievesEntriesAndChunksForEveryRewriteQuery(t *testing.T) {
	projectID := uuid.New()
	store := &fakeRAGStore{
		entriesByVector: map[float32][]store.SimilarKnowledgeEntry{
			1: {similarEntry("entry-standalone", "规范问题", "答案", 0.1)},
			2: {similarEntry("entry-keyword", "关键词", "答案", 0.1)},
			3: {similarEntry("entry-sub", "子问题", "答案", 0.1)},
		},
		chunksByVector: map[float32][]store.SimilarDocumentChunk{
			1: {similarChunk("chunk-standalone", "规范问题文档", 0.1)},
			2: {similarChunk("chunk-keyword", "关键词文档", 0.1)},
			3: {similarChunk("chunk-sub", "子问题文档", 0.1)},
		},
	}
	embedding := &fakeEmbedding{
		vectorsByText: map[string]domain.Vector{
			"规范问题": {1},
			"关键词":  {2},
			"子问题":  {3},
		},
	}
	model := &fakeLLM{
		rewriteResult: llm.QueryRewriteResult{
			StandaloneQuery: "规范问题",
			KeywordQueries:  []string{"关键词"},
			SubQuestions:    []string{"子问题"},
		},
		answer: "答案",
	}
	service := NewServiceWithOptions(store, embedding, model, Options{
		QAMaxDistance:       0.35,
		RetrievalLimit:      5,
		QueryRewriteEnabled: true,
	})

	answer, err := service.GenerateAnswer(context.Background(), projectID, "原始问题", nil)
	if err != nil {
		t.Fatalf("GenerateAnswer() error = %v", err)
	}

	if !reflect.DeepEqual(embedding.texts, []string{"规范问题", "关键词", "子问题"}) {
		t.Fatalf("embedded texts = %#v", embedding.texts)
	}
	if !reflect.DeepEqual(store.entryVectors, []float32{1, 2, 3}) {
		t.Fatalf("entry vectors = %#v", store.entryVectors)
	}
	if !reflect.DeepEqual(store.chunkVectors, []float32{1, 2, 3}) {
		t.Fatalf("chunk vectors = %#v", store.chunkVectors)
	}
	if len(answer.Sources) != 6 {
		t.Fatalf("sources = %#v", answer.Sources)
	}
	if len(answer.RetrievalTrace.QueryHits) != 6 {
		t.Fatalf("query hits = %#v", answer.RetrievalTrace.QueryHits)
	}
	if len(answer.RetrievalTrace.FinalSources) != 6 {
		t.Fatalf("final sources = %#v", answer.RetrievalTrace.FinalSources)
	}
	if answer.RetrievalTrace.QueryHits[0].QueryType != "standalone_query" || answer.RetrievalTrace.QueryHits[0].Rank != 1 {
		t.Fatalf("first query hit = %#v", answer.RetrievalTrace.QueryHits[0])
	}
}

func TestGenerateAnswerMergesDuplicateSourcesAndRanksWithRRF(t *testing.T) {
	projectID := uuid.New()
	sharedID := uuid.New()
	standaloneDocID := uuid.New()
	store := &fakeRAGStore{
		entriesByVector: map[float32][]store.SimilarKnowledgeEntry{
			1: {
				similarEntryWithID(sharedID, "登录失败排查", "检查账号状态。", 0.3),
				similarEntry("entry-only", "账号锁定", "解锁账号。", 0.31),
			},
			2: {
				similarEntry("keyword-only", "错误码 E401", "刷新 token。", 0.2),
				similarEntryWithID(sharedID, "登录失败排查", "检查账号状态。", 0.22),
			},
		},
		chunksByVector: map[float32][]store.SimilarDocumentChunk{
			1: {similarChunkWithID(standaloneDocID, "单次命中文档", 0.01)},
			2: {},
		},
	}
	embedding := &fakeEmbedding{
		vectorsByText: map[string]domain.Vector{
			"登录失败怎么处理？": {1},
			"E401":      {2},
		},
	}
	model := &fakeLLM{
		rewriteResult: llm.QueryRewriteResult{
			StandaloneQuery: "登录失败怎么处理？",
			KeywordQueries:  []string{"E401"},
			SubQuestions:    []string{},
		},
		answer: "答案",
	}
	service := NewServiceWithOptions(store, embedding, model, Options{
		QAMaxDistance:       0.35,
		RetrievalLimit:      5,
		QueryRewriteEnabled: true,
	})

	answer, err := service.GenerateAnswer(context.Background(), projectID, "登录报错咋办？", nil)
	if err != nil {
		t.Fatalf("GenerateAnswer() error = %v", err)
	}

	sourceIDs := ids(answer.Sources)
	if countID(sourceIDs, sharedID.String()) != 1 {
		t.Fatalf("source IDs = %#v, duplicate source was not merged once", sourceIDs)
	}
	if sourceIDs[0] != sharedID.String() {
		t.Fatalf("source order = %#v, want repeated cross-query hit first", sourceIDs)
	}
	if answer.RetrievalTrace.FinalSources[0].SourceID != sharedID.String() || answer.RetrievalTrace.FinalSources[0].FinalScore <= 0 {
		t.Fatalf("final sources = %#v", answer.RetrievalTrace.FinalSources)
	}
	if !containsID(sourceIDs, standaloneDocID.String()) {
		t.Fatalf("source order = %#v, want single-hit document still retained", sourceIDs)
	}
}

func TestGenerateAnswerGivesKnowledgeEntrySoftBoostForEquivalentHits(t *testing.T) {
	projectID := uuid.New()
	entryID := uuid.New()
	chunkID := uuid.New()
	store := &fakeRAGStore{
		entriesByVector: map[float32][]store.SimilarKnowledgeEntry{
			1: {similarEntryWithID(entryID, "登录失败", "检查账号。", 0.2)},
		},
		chunksByVector: map[float32][]store.SimilarDocumentChunk{
			1: {similarChunkWithID(chunkID, "登录失败文档", 0.1)},
		},
	}
	embedding := &fakeEmbedding{vectorsByText: map[string]domain.Vector{"登录失败": {1}}}
	model := &fakeLLM{
		rewriteResult: llm.QueryRewriteResult{StandaloneQuery: "登录失败", KeywordQueries: []string{}, SubQuestions: []string{}},
		answer:        "答案",
	}
	service := NewServiceWithOptions(store, embedding, model, Options{
		QAMaxDistance:       0.35,
		RetrievalLimit:      5,
		QueryRewriteEnabled: true,
	})

	answer, err := service.GenerateAnswer(context.Background(), projectID, "登录失败", nil)
	if err != nil {
		t.Fatalf("GenerateAnswer() error = %v", err)
	}

	sourceIDs := ids(answer.Sources)
	if !reflect.DeepEqual(sourceIDs[:2], []string{entryID.String(), chunkID.String()}) {
		t.Fatalf("source order = %#v, want knowledge entry softly boosted before equal-rank chunk", sourceIDs)
	}
}

func TestGenerateAnswerSelectsSourcesByLimitAndContextBudget(t *testing.T) {
	projectID := uuid.New()
	entryIDs := make([]uuid.UUID, 10)
	entries := make([]store.SimilarKnowledgeEntry, 10)
	for i := range entries {
		entryIDs[i] = uuid.New()
		entries[i] = similarEntryWithID(entryIDs[i], "问题", strings.Repeat("a", 10), 0.1)
	}
	oversizedID := entryIDs[1]
	entries[1] = similarEntryWithID(oversizedID, "超长问题", strings.Repeat("x", 200), 0.1)
	store := &fakeRAGStore{entriesByVector: map[float32][]store.SimilarKnowledgeEntry{1: entries}}
	embedding := &fakeEmbedding{vectorsByText: map[string]domain.Vector{"规范问题": {1}}}
	model := &fakeLLM{
		rewriteResult: llm.QueryRewriteResult{StandaloneQuery: "规范问题", KeywordQueries: []string{}, SubQuestions: []string{}},
		answer:        "答案",
	}
	service := NewServiceWithOptions(store, embedding, model, Options{
		QAMaxDistance:       0.35,
		RetrievalLimit:      10,
		QueryRewriteEnabled: true,
		FinalSourceLimit:    3,
		MaxContextChars:     120,
	})

	answer, err := service.GenerateAnswer(context.Background(), projectID, "原始问题", nil)
	if err != nil {
		t.Fatalf("GenerateAnswer() error = %v", err)
	}

	sourceIDs := ids(answer.Sources)
	if len(sourceIDs) != 3 {
		t.Fatalf("source IDs = %#v, want final source limit 3", sourceIDs)
	}
	if containsID(sourceIDs, oversizedID.String()) {
		t.Fatalf("source IDs = %#v, oversized source should be skipped", sourceIDs)
	}
	if !containsID(sourceIDs, entryIDs[3].String()) {
		t.Fatalf("source IDs = %#v, later candidate should be considered after oversized source", sourceIDs)
	}
}

func TestGenerateAnswerKeepsTopSourceWhenEverySourceExceedsBudget(t *testing.T) {
	projectID := uuid.New()
	entryID := uuid.New()
	store := &fakeRAGStore{
		entriesByVector: map[float32][]store.SimilarKnowledgeEntry{
			1: {similarEntryWithID(entryID, "超长问题", strings.Repeat("x", 200), 0.1)},
		},
	}
	embedding := &fakeEmbedding{vectorsByText: map[string]domain.Vector{"规范问题": {1}}}
	model := &fakeLLM{
		rewriteResult: llm.QueryRewriteResult{StandaloneQuery: "规范问题", KeywordQueries: []string{}, SubQuestions: []string{}},
		answer:        "答案",
	}
	service := NewServiceWithOptions(store, embedding, model, Options{
		QAMaxDistance:       0.35,
		RetrievalLimit:      5,
		QueryRewriteEnabled: true,
		FinalSourceLimit:    8,
		MaxContextChars:     10,
	})

	answer, err := service.GenerateAnswer(context.Background(), projectID, "原始问题", nil)
	if err != nil {
		t.Fatalf("GenerateAnswer() error = %v", err)
	}

	if !reflect.DeepEqual(ids(answer.Sources), []string{entryID.String()}) {
		t.Fatalf("sources = %#v, want top source retained despite budget", answer.Sources)
	}
}

type fakeRAGStore struct {
	entries         []store.SimilarKnowledgeEntry
	chunks          []store.SimilarDocumentChunk
	entriesByVector map[float32][]store.SimilarKnowledgeEntry
	chunksByVector  map[float32][]store.SimilarDocumentChunk
	entryVectors    []float32
	chunkVectors    []float32
}

func (s *fakeRAGStore) SimilarKnowledgeEntries(ctx context.Context, projectID uuid.UUID, embedding domain.Vector, limit int) ([]store.SimilarKnowledgeEntry, error) {
	key := vectorKey(embedding)
	s.entryVectors = append(s.entryVectors, key)
	if s.entriesByVector != nil {
		return limitEntries(s.entriesByVector[key], limit), nil
	}
	return s.entries, nil
}

func (s *fakeRAGStore) SimilarDocumentChunks(ctx context.Context, projectID uuid.UUID, embedding domain.Vector, limit int) ([]store.SimilarDocumentChunk, error) {
	key := vectorKey(embedding)
	s.chunkVectors = append(s.chunkVectors, key)
	if s.chunksByVector != nil {
		return limitChunks(s.chunksByVector[key], limit), nil
	}
	return s.chunks, nil
}

type fakeEmbedding struct {
	texts         []string
	vectorsByText map[string]domain.Vector
}

func (e *fakeEmbedding) EmbedText(ctx context.Context, text string) (domain.Vector, error) {
	e.texts = append(e.texts, text)
	if e.vectorsByText != nil {
		return e.vectorsByText[text], nil
	}
	return domain.Vector{0.1, 0.2, 0.3}, nil
}

type fakeLLM struct {
	rewriteResult          llm.QueryRewriteResult
	rewriteErr             error
	rewriteCalled          bool
	rewriteMessages        []domain.ConversationMessage
	answer                 string
	answerOriginalQuestion string
	answerStandaloneQuery  string
}

func (m *fakeLLM) GenerateAnswer(ctx context.Context, originalQuestion, standaloneQuery string, sources []llm.Source) (string, error) {
	m.answerOriginalQuestion = originalQuestion
	m.answerStandaloneQuery = standaloneQuery
	return m.answer, nil
}

func (m *fakeLLM) RewriteQuery(ctx context.Context, question string, recentMessages []domain.ConversationMessage) (llm.QueryRewriteResult, error) {
	m.rewriteCalled = true
	m.rewriteMessages = append([]domain.ConversationMessage(nil), recentMessages...)
	if m.rewriteErr != nil {
		return llm.QueryRewriteResult{}, m.rewriteErr
	}
	return m.rewriteResult, nil
}

func (m *fakeLLM) Crystallize(ctx context.Context, messages []domain.ConversationMessage) (llm.QAPair, error) {
	return llm.QAPair{}, nil
}

func manyMessages(count int) []domain.ConversationMessage {
	messages := make([]domain.ConversationMessage, count)
	for i := range messages {
		messages[i] = domain.ConversationMessage{
			Role:    domain.MessageRoleOperator,
			Content: "message-" + string(rune('1'+i)),
		}
	}
	return messages
}

func similarEntry(idSeed, question, answer string, distance float64) store.SimilarKnowledgeEntry {
	return similarEntryWithID(uuid.NewSHA1(uuid.NameSpaceURL, []byte(idSeed)), question, answer, distance)
}

func similarEntryWithID(id uuid.UUID, question, answer string, distance float64) store.SimilarKnowledgeEntry {
	return store.SimilarKnowledgeEntry{
		KnowledgeEntry: domain.KnowledgeEntry{
			ID:       id,
			Question: question,
			Answer:   answer,
		},
		Distance: distance,
	}
}

func similarChunk(idSeed, content string, distance float64) store.SimilarDocumentChunk {
	return similarChunkWithID(uuid.NewSHA1(uuid.NameSpaceURL, []byte(idSeed)), content, distance)
}

func similarChunkWithID(id uuid.UUID, content string, distance float64) store.SimilarDocumentChunk {
	return store.SimilarDocumentChunk{
		DocumentChunk: domain.DocumentChunk{
			ID:      id,
			Ordinal: 0,
			Content: content,
		},
		Distance: distance,
	}
}

func vectorKey(vector domain.Vector) float32 {
	if len(vector) == 0 {
		return 0
	}
	return vector[0]
}

func limitEntries(entries []store.SimilarKnowledgeEntry, limit int) []store.SimilarKnowledgeEntry {
	if limit > 0 && len(entries) > limit {
		return entries[:limit]
	}
	return entries
}

func limitChunks(chunks []store.SimilarDocumentChunk, limit int) []store.SimilarDocumentChunk {
	if limit > 0 && len(chunks) > limit {
		return chunks[:limit]
	}
	return chunks
}

func ids(sources []llm.Source) []string {
	result := make([]string, len(sources))
	for i, source := range sources {
		result[i] = source.ID
	}
	return result
}

func countID(ids []string, id string) int {
	count := 0
	for _, candidate := range ids {
		if candidate == id {
			count++
		}
	}
	return count
}

func containsID(ids []string, id string) bool {
	return countID(ids, id) > 0
}
