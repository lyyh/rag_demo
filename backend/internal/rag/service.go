package rag

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"rag-demo/backend/internal/domain"
	"rag-demo/backend/internal/embedding"
	"rag-demo/backend/internal/llm"
	"rag-demo/backend/internal/store"
)

var ErrNoSources = errors.New("public knowledge base has no matching sources")

type Service struct {
	store               Store
	embedding           embedding.Service
	llm                 llm.Service
	qaMaxDistance       float64
	retrievalLimit      int
	queryRewriteEnabled bool
	finalSourceLimit    int
	maxContextChars     int
}

type Store interface {
	SimilarKnowledgeEntries(ctx context.Context, projectID uuid.UUID, embedding domain.Vector, limit int) ([]store.SimilarKnowledgeEntry, error)
	SimilarDocumentChunks(ctx context.Context, projectID uuid.UUID, embedding domain.Vector, limit int) ([]store.SimilarDocumentChunk, error)
}

type Answer struct {
	Text           string                `json:"text"`
	Sources        []llm.Source          `json:"sources"`
	RetrievalTrace domain.RetrievalTrace `json:"-"`
}

type Options struct {
	QAMaxDistance       float64
	RetrievalLimit      int
	QueryRewriteEnabled bool
	FinalSourceLimit    int
	MaxContextChars     int
}

func NewService(store Store, embedding embedding.Service, llm llm.Service, qaMaxDistance float64, retrievalLimit int) *Service {
	return NewServiceWithOptions(store, embedding, llm, Options{
		QAMaxDistance:       qaMaxDistance,
		RetrievalLimit:      retrievalLimit,
		QueryRewriteEnabled: false,
	})
}

func NewServiceWithOptions(store Store, embedding embedding.Service, llm llm.Service, options Options) *Service {
	retrievalLimit := options.RetrievalLimit
	if retrievalLimit <= 0 {
		retrievalLimit = 5
	}
	finalSourceLimit := options.FinalSourceLimit
	if finalSourceLimit <= 0 {
		finalSourceLimit = 8
	}
	maxContextChars := options.MaxContextChars
	if maxContextChars <= 0 {
		maxContextChars = 12000
	}
	return &Service{
		store:               store,
		embedding:           embedding,
		llm:                 llm,
		qaMaxDistance:       options.QAMaxDistance,
		retrievalLimit:      retrievalLimit,
		queryRewriteEnabled: options.QueryRewriteEnabled,
		finalSourceLimit:    finalSourceLimit,
		maxContextChars:     maxContextChars,
	}
}

func (s *Service) GenerateAnswer(ctx context.Context, projectID uuid.UUID, question string, recentMessages []domain.ConversationMessage) (Answer, error) {
	standaloneQuery := question
	var queries []retrievalQuery
	trace := domain.RetrievalTrace{
		ProjectID:        projectID,
		OriginalQuestion: redactCredentialText(question),
		StandaloneQuery:  redactCredentialText(question),
		KeywordQueries:   []string{},
		SubQuestions:     []string{},
		RewriteStatus:    domain.RewriteStatusDisabled,
		QueryHits:        []domain.RetrievalTraceQueryHit{},
		FinalSources:     []domain.RetrievalTraceFinalSource{},
	}
	if s.queryRewriteEnabled {
		result, err := s.llm.RewriteQuery(ctx, question, lastMessages(recentMessages, 6))
		if err == nil {
			standaloneQuery = result.StandaloneQuery
			queries = queriesFromRewriteResult(result)
			trace.StandaloneQuery = redactCredentialText(result.StandaloneQuery)
			trace.KeywordQueries = redactCredentialList(result.KeywordQueries)
			trace.SubQuestions = redactCredentialList(result.SubQuestions)
			trace.RewriteStatus = domain.RewriteStatusSucceeded
		} else {
			trace.RewriteStatus = domain.RewriteStatusFallback
			trace.RewriteError = redactCredentialText(err.Error())
		}
	}

	var sources []llm.Source
	var err error
	if len(queries) > 0 {
		outcome, retrieveErr := s.retrieveMultiQuerySources(ctx, projectID, queries)
		err = retrieveErr
		sources = outcome.sources
		trace.QueryHits = outcome.queryHits
		trace.FinalSources = outcome.finalSources
	} else {
		// 关闭 Query 改写或改写失败时保留原始单查询检索链路。
		queryEmbedding, embedErr := s.embedding.EmbedText(ctx, standaloneQuery)
		if embedErr != nil {
			return Answer{}, embedErr
		}
		sources, err = s.retrieveSources(ctx, projectID, queryEmbedding)
		trace.FinalSources = finalSourcesFromSources(sources)
	}
	if err != nil {
		return Answer{}, err
	}

	if len(sources) == 0 {
		return Answer{}, ErrNoSources
	}

	text, err := s.llm.GenerateAnswer(ctx, question, standaloneQuery, sources)
	if err != nil {
		return Answer{}, err
	}

	return Answer{Text: text, Sources: sources, RetrievalTrace: trace}, nil
}

type retrievalQuery struct {
	text  string
	kind  string
	boost float64
}

func queriesFromRewriteResult(result llm.QueryRewriteResult) []retrievalQuery {
	queries := []retrievalQuery{{
		text:  result.StandaloneQuery,
		kind:  "standalone_query",
		boost: 0.015,
	}}
	for _, query := range result.KeywordQueries {
		queries = append(queries, retrievalQuery{text: query, kind: "keyword_query", boost: 0.01})
	}
	for _, query := range result.SubQuestions {
		queries = append(queries, retrievalQuery{text: query, kind: "sub_question", boost: 0.01})
	}
	return queries
}

func lastMessages(messages []domain.ConversationMessage, limit int) []domain.ConversationMessage {
	if limit <= 0 || len(messages) <= limit {
		return messages
	}
	return messages[len(messages)-limit:]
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

type retrievalOutcome struct {
	sources      []llm.Source
	queryHits    []domain.RetrievalTraceQueryHit
	finalSources []domain.RetrievalTraceFinalSource
}

func (s *Service) retrieveMultiQuerySources(ctx context.Context, projectID uuid.UUID, queries []retrievalQuery) (retrievalOutcome, error) {
	candidates := map[string]*rankedSource{}
	queryHits := []domain.RetrievalTraceQueryHit{}
	for _, query := range queries {
		queryEmbedding, err := s.embedding.EmbedText(ctx, query.text)
		if err != nil {
			return retrievalOutcome{}, err
		}

		entries, err := s.store.SimilarKnowledgeEntries(ctx, projectID, queryEmbedding, s.retrievalLimit)
		if err != nil {
			return retrievalOutcome{}, err
		}
		for rank, entry := range entries {
			source := llm.Source{
				Type:     "knowledge_entry",
				ID:       entry.ID.String(),
				Title:    entry.Question,
				Content:  fmt.Sprintf("Q: %s\nA: %s", entry.Question, entry.Answer),
				Distance: entry.Distance,
			}
			addRankedSource(candidates, source, rank+1, query.boost, 0.02)
			queryHits = append(queryHits, traceQueryHit(query, source, rank+1))
		}

		chunks, err := s.store.SimilarDocumentChunks(ctx, projectID, queryEmbedding, s.retrievalLimit)
		if err != nil {
			return retrievalOutcome{}, err
		}
		for rank, chunk := range chunks {
			source := llm.Source{
				Type:     "document_chunk",
				ID:       chunk.ID.String(),
				Title:    fmt.Sprintf("Document chunk #%d", chunk.Ordinal+1),
				Content:  chunk.Content,
				Distance: chunk.Distance,
			}
			addRankedSource(candidates, source, rank+1, query.boost, 0)
			queryHits = append(queryHits, traceQueryHit(query, source, rank+1))
		}
	}

	ranked := make([]rankedSource, 0, len(candidates))
	for _, candidate := range candidates {
		candidate.finalScore = candidate.rrfScore + candidate.sourceTypeBoost + candidate.queryTypeBoost
		ranked = append(ranked, *candidate)
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].finalScore != ranked[j].finalScore {
			return ranked[i].finalScore > ranked[j].finalScore
		}
		if ranked[i].source.Distance != ranked[j].source.Distance {
			return ranked[i].source.Distance < ranked[j].source.Distance
		}
		if ranked[i].source.Type != ranked[j].source.Type {
			return ranked[i].source.Type < ranked[j].source.Type
		}
		return ranked[i].source.ID < ranked[j].source.ID
	})

	selected := s.selectContextSources(ranked)
	return retrievalOutcome{
		sources:      sourcesFromRanked(selected),
		queryHits:    queryHits,
		finalSources: finalSourcesFromRanked(selected),
	}, nil
}

type rankedSource struct {
	source          llm.Source
	rrfScore        float64
	sourceTypeBoost float64
	queryTypeBoost  float64
	finalScore      float64
}

func addRankedSource(candidates map[string]*rankedSource, source llm.Source, rank int, queryBoost, sourceBoost float64) {
	key := source.Type + ":" + source.ID
	candidate, ok := candidates[key]
	if !ok {
		candidate = &rankedSource{source: source, sourceTypeBoost: sourceBoost}
		candidates[key] = candidate
	}
	candidate.rrfScore += 1 / (60 + float64(rank))
	if sourceBoost > candidate.sourceTypeBoost {
		candidate.sourceTypeBoost = sourceBoost
	}
	if queryBoost > candidate.queryTypeBoost {
		candidate.queryTypeBoost = queryBoost
	}
	if source.Distance < candidate.source.Distance {
		candidate.source = source
	}
}

func (s *Service) selectContextSources(ranked []rankedSource) []rankedSource {
	if len(ranked) == 0 {
		return nil
	}

	selected := make([]rankedSource, 0, minInt(s.finalSourceLimit, len(ranked)))
	usedChars := 0
	for _, candidate := range ranked {
		if len(selected) >= s.finalSourceLimit {
			break
		}
		sourceChars := sourceContextChars(candidate.source)
		if len(selected) > 0 && usedChars+sourceChars > s.maxContextChars {
			continue
		}
		if len(selected) == 0 || usedChars+sourceChars <= s.maxContextChars {
			selected = append(selected, candidate)
			usedChars += sourceChars
		}
	}
	if len(selected) == 0 {
		return []rankedSource{ranked[0]}
	}
	return selected
}

func traceQueryHit(query retrievalQuery, source llm.Source, rank int) domain.RetrievalTraceQueryHit {
	return domain.RetrievalTraceQueryHit{
		QueryType:  query.kind,
		QueryText:  redactCredentialText(query.text),
		SourceType: source.Type,
		SourceID:   source.ID,
		Rank:       rank,
		Distance:   source.Distance,
	}
}

func sourcesFromRanked(ranked []rankedSource) []llm.Source {
	sources := make([]llm.Source, len(ranked))
	for i, candidate := range ranked {
		sources[i] = candidate.source
	}
	return sources
}

func finalSourcesFromRanked(ranked []rankedSource) []domain.RetrievalTraceFinalSource {
	finalSources := make([]domain.RetrievalTraceFinalSource, len(ranked))
	for i, candidate := range ranked {
		finalSources[i] = domain.RetrievalTraceFinalSource{
			SourceType: candidate.source.Type,
			SourceID:   candidate.source.ID,
			FinalScore: candidate.finalScore,
		}
	}
	return finalSources
}

func finalSourcesFromSources(sources []llm.Source) []domain.RetrievalTraceFinalSource {
	finalSources := make([]domain.RetrievalTraceFinalSource, len(sources))
	for i, source := range sources {
		finalSources[i] = domain.RetrievalTraceFinalSource{
			SourceType: source.Type,
			SourceID:   source.ID,
			FinalScore: 0,
		}
	}
	return finalSources
}

func sourceContextChars(source llm.Source) int {
	return utf8.RuneCountInString(source.Title) + utf8.RuneCountInString(source.Content)
}

func minInt(left, right int) int {
	if left < right {
		return left
	}
	return right
}

var credentialPattern = regexp.MustCompile(`(?i)\b(token|password|secret|access_key|refresh_token|cookie|api_key)\b\s*[:=]\s*[^,\s，。；;]+`)

func redactCredentialText(text string) string {
	return credentialPattern.ReplaceAllString(text, "[REDACTED_CREDENTIAL]")
}

func redactCredentialList(values []string) []string {
	redacted := make([]string, len(values))
	for i, value := range values {
		redacted[i] = redactCredentialText(strings.TrimSpace(value))
	}
	return redacted
}
