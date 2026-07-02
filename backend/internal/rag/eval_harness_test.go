package rag

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"rag-demo/backend/internal/domain"
	"rag-demo/backend/internal/llm"
	"rag-demo/backend/internal/store"
)

func TestOfflineQueryRewriteEvaluationHarness(t *testing.T) {
	results := RunOfflineEvaluationHarness(t)

	for _, result := range results {
		t.Run(result.FixtureName, func(t *testing.T) {
			if result.Path == "rewrite" {
				for _, expectedSourceID := range result.ExpectedSourceIDs {
					if !containsID(result.SourceIDs, expectedSourceID) {
						t.Fatalf("rewrite source IDs = %#v, want %s", result.SourceIDs, expectedSourceID)
					}
				}
				for _, point := range result.ExpectedAnswerPoints {
					if !strings.Contains(result.AnswerText, point) {
						t.Fatalf("answer = %q, want point %q", result.AnswerText, point)
					}
				}
			}
		})
	}
}

func TestOfflineQueryRewriteEvaluationHarnessComparesBaselineAndRewrite(t *testing.T) {
	results := RunOfflineEvaluationHarness(t)
	byFixture := map[string]map[string]OfflineEvaluationResult{}
	for _, result := range results {
		if byFixture[result.FixtureName] == nil {
			byFixture[result.FixtureName] = map[string]OfflineEvaluationResult{}
		}
		byFixture[result.FixtureName][result.Path] = result
	}

	for _, fixture := range offlineEvaluationFixtures() {
		paths := byFixture[fixture.Name]
		if _, ok := paths["baseline"]; !ok {
			t.Fatalf("%s missing baseline result", fixture.Name)
		}
		if _, ok := paths["rewrite"]; !ok {
			t.Fatalf("%s missing rewrite result", fixture.Name)
		}
	}
}

func TestOfflineQueryRewriteEvaluationHarnessCoversRequiredFixtureKinds(t *testing.T) {
	fixtures := offlineEvaluationFixtures()
	requiredKinds := []string{
		"colloquial",
		"reference",
		"multi_intent",
		"error_code_config",
		"single_intent",
		"no_knowledge",
		"invalid_json_fallback",
		"credential_redaction",
	}

	for _, kind := range requiredKinds {
		found := false
		for _, fixture := range fixtures {
			if fixture.Kind == kind {
				found = true
				if strings.TrimSpace(fixture.OriginalQuestion) == "" {
					t.Fatalf("%s has empty original_question", fixture.Name)
				}
				if fixture.RecentMessages == nil {
					t.Fatalf("%s recent_messages is nil", fixture.Name)
				}
				if fixture.ExpectedSourceIDs == nil {
					t.Fatalf("%s expected_source_ids is nil", fixture.Name)
				}
				if len(fixture.ExpectedAnswerPoints) == 0 {
					t.Fatalf("%s expected_answer_points is empty", fixture.Name)
				}
				break
			}
		}
		if !found {
			t.Fatalf("missing fixture kind %s", kind)
		}
	}
}

func TestOfflineQueryRewriteEvaluationHarnessChecksSingleIntentDoesNotForceSubQuestions(t *testing.T) {
	results := RunOfflineEvaluationHarness(t)

	for _, result := range results {
		if result.FixtureName == "single-intent-clear-question" && result.Path == "rewrite" {
			if len(result.RewriteSubQuestions) != 0 {
				t.Fatalf("sub_questions = %#v, want empty for single intent", result.RewriteSubQuestions)
			}
			return
		}
	}
	t.Fatal("missing single intent rewrite result")
}

func TestOfflineQueryRewriteEvaluationHarnessChecksCredentialRedaction(t *testing.T) {
	results := RunOfflineEvaluationHarness(t)

	for _, result := range results {
		if result.FixtureName == "credential-redaction" && result.Path == "rewrite" {
			if strings.Contains(result.Trace.OriginalQuestion, "secret-token") {
				t.Fatalf("trace leaked credential: %#v", result.Trace)
			}
			if !strings.Contains(result.Trace.OriginalQuestion, "[REDACTED_CREDENTIAL]") {
				t.Fatalf("trace did not redact credential: %#v", result.Trace)
			}
			return
		}
	}
	t.Fatal("missing credential redaction rewrite result")
}

type OfflineEvaluationResult struct {
	FixtureName          string
	Path                 string
	SourceIDs            []string
	AnswerText           string
	ExpectedSourceIDs    []string
	ExpectedAnswerPoints []string
	RewriteSubQuestions  []string
	Trace                domain.RetrievalTrace
}

type offlineEvaluationFixture struct {
	Name                 string
	Kind                 string
	OriginalQuestion     string
	RecentMessages       []domain.ConversationMessage
	ExpectedSourceIDs    []string
	ExpectedAnswerPoints []string
	RewriteResult        llm.QueryRewriteResult
	RewriteErr           error
	AnswerText           string
	CandidatesByQuery    map[string]offlineCandidates
}

type offlineCandidates struct {
	Entries []store.SimilarKnowledgeEntry
	Chunks  []store.SimilarDocumentChunk
}

func RunOfflineEvaluationHarness(t *testing.T) []OfflineEvaluationResult {
	t.Helper()

	fixtures := offlineEvaluationFixtures()
	results := make([]OfflineEvaluationResult, 0, len(fixtures)*2)
	for _, fixture := range fixtures {
		results = append(results, runOfflineEvaluationPath(t, fixture, "baseline"))
		results = append(results, runOfflineEvaluationPath(t, fixture, "rewrite"))
	}
	return results
}

func runOfflineEvaluationPath(t *testing.T, fixture offlineEvaluationFixture, path string) OfflineEvaluationResult {
	t.Helper()

	embedding := &fakeEmbedding{vectorsByText: map[string]domain.Vector{}}
	entriesByVector := map[float32][]store.SimilarKnowledgeEntry{}
	chunksByVector := map[float32][]store.SimilarDocumentChunk{}
	var nextVector float32 = 1
	for query, candidates := range fixture.CandidatesByQuery {
		embedding.vectorsByText[query] = domain.Vector{nextVector}
		entriesByVector[nextVector] = candidates.Entries
		chunksByVector[nextVector] = candidates.Chunks
		nextVector++
	}

	rewriteEnabled := path == "rewrite"
	model := &fakeLLM{
		rewriteResult: fixture.RewriteResult,
		rewriteErr:    fixture.RewriteErr,
		answer:        fixture.AnswerText,
	}
	service := NewServiceWithOptions(
		&fakeRAGStore{entriesByVector: entriesByVector, chunksByVector: chunksByVector},
		embedding,
		model,
		Options{
			QAMaxDistance:       0.35,
			RetrievalLimit:      8,
			QueryRewriteEnabled: rewriteEnabled,
			FinalSourceLimit:    8,
			MaxContextChars:     12000,
		},
	)

	answer, err := service.GenerateAnswer(context.Background(), uuid.New(), fixture.OriginalQuestion, fixture.RecentMessages)
	if err != nil {
		if !errors.Is(err, ErrNoSources) {
			t.Fatalf("%s %s GenerateAnswer() error = %v", fixture.Name, path, err)
		}
		answer.Text = "无法从当前公共知识库确认。"
		answer.RetrievalTrace = domain.RetrievalTrace{
			OriginalQuestion: fixture.OriginalQuestion,
			RewriteStatus:    domain.RewriteStatusFallback,
		}
	}

	return OfflineEvaluationResult{
		FixtureName:          fixture.Name,
		Path:                 path,
		SourceIDs:            ids(answer.Sources),
		AnswerText:           answer.Text,
		ExpectedSourceIDs:    fixture.ExpectedSourceIDs,
		ExpectedAnswerPoints: fixture.ExpectedAnswerPoints,
		RewriteSubQuestions:  answer.RetrievalTrace.SubQuestions,
		Trace:                answer.RetrievalTrace,
	}
}

func offlineEvaluationFixtures() []offlineEvaluationFixture {
	return []offlineEvaluationFixture{
		{
			Name:              "colloquial-order-sync",
			Kind:              "colloquial",
			OriginalQuestion:  "订单又不同步了咋整？",
			RecentMessages:    []domain.ConversationMessage{},
			ExpectedSourceIDs: []string{evalEntryID("order-sync").String()},
			ExpectedAnswerPoints: []string{
				"检查同步任务日志",
			},
			RewriteResult: llm.QueryRewriteResult{
				StandaloneQuery: "如何处理订单同步失败？",
				KeywordQueries:  []string{"订单同步失败"},
				SubQuestions:    []string{},
			},
			AnswerText: "检查同步任务日志，并确认任务是否卡住。",
			CandidatesByQuery: map[string]offlineCandidates{
				"订单又不同步了咋整？": {},
				"如何处理订单同步失败？": {
					Entries: []store.SimilarKnowledgeEntry{similarEntryWithID(evalEntryID("order-sync"), "订单同步失败怎么办？", "检查同步任务日志。", 0.1)},
				},
				"订单同步失败": {
					Entries: []store.SimilarKnowledgeEntry{similarEntryWithID(evalEntryID("order-sync"), "订单同步失败怎么办？", "检查同步任务日志。", 0.1)},
				},
			},
		},
		{
			Name:             "reference-current-topic",
			Kind:             "reference",
			OriginalQuestion: "那这个怎么恢复？",
			RecentMessages: []domain.ConversationMessage{
				{Role: domain.MessageRoleOperator, Content: "支付回调一直失败"},
				{Role: domain.MessageRoleAssistant, Content: "需要查看回调任务日志。"},
			},
			ExpectedSourceIDs: []string{evalEntryID("payment-callback").String()},
			ExpectedAnswerPoints: []string{
				"重放回调任务",
			},
			RewriteResult: llm.QueryRewriteResult{
				StandaloneQuery: "支付回调失败后如何恢复？",
				KeywordQueries:  []string{"支付回调失败"},
				SubQuestions:    []string{},
			},
			AnswerText: "可以先确认失败原因，再重放回调任务。",
			CandidatesByQuery: map[string]offlineCandidates{
				"那这个怎么恢复？": {},
				"支付回调失败后如何恢复？": {
					Entries: []store.SimilarKnowledgeEntry{similarEntryWithID(evalEntryID("payment-callback"), "支付回调失败后如何恢复？", "重放回调任务。", 0.1)},
				},
				"支付回调失败": {
					Entries: []store.SimilarKnowledgeEntry{similarEntryWithID(evalEntryID("payment-callback"), "支付回调失败后如何恢复？", "重放回调任务。", 0.1)},
				},
			},
		},
		{
			Name:              "multi-intent-login-and-password",
			Kind:              "multi_intent",
			OriginalQuestion:  "登录失败怎么处理，密码也重置不了？",
			RecentMessages:    []domain.ConversationMessage{},
			ExpectedSourceIDs: []string{evalEntryID("login-failure").String(), evalEntryID("password-reset").String()},
			ExpectedAnswerPoints: []string{
				"检查账号状态",
				"确认重置邮件",
			},
			RewriteResult: llm.QueryRewriteResult{
				StandaloneQuery: "登录失败且密码无法重置时如何处理？",
				KeywordQueries:  []string{"登录失败", "密码重置失败"},
				SubQuestions:    []string{"登录失败如何排查？", "密码无法重置如何处理？"},
			},
			AnswerText: "先检查账号状态，再确认重置邮件是否可达。",
			CandidatesByQuery: map[string]offlineCandidates{
				"登录失败怎么处理，密码也重置不了？": {},
				"登录失败且密码无法重置时如何处理？": {
					Entries: []store.SimilarKnowledgeEntry{similarEntryWithID(evalEntryID("login-failure"), "登录失败如何排查？", "检查账号状态。", 0.1)},
				},
				"登录失败": {
					Entries: []store.SimilarKnowledgeEntry{similarEntryWithID(evalEntryID("login-failure"), "登录失败如何排查？", "检查账号状态。", 0.1)},
				},
				"密码重置失败": {
					Entries: []store.SimilarKnowledgeEntry{similarEntryWithID(evalEntryID("password-reset"), "密码无法重置如何处理？", "确认重置邮件。", 0.1)},
				},
				"登录失败如何排查？": {
					Entries: []store.SimilarKnowledgeEntry{similarEntryWithID(evalEntryID("login-failure"), "登录失败如何排查？", "检查账号状态。", 0.1)},
				},
				"密码无法重置如何处理？": {
					Entries: []store.SimilarKnowledgeEntry{similarEntryWithID(evalEntryID("password-reset"), "密码无法重置如何处理？", "确认重置邮件。", 0.1)},
				},
			},
		},
		{
			Name:              "error-code-config",
			Kind:              "error_code_config",
			OriginalQuestion:  "E401 和 auth.redirect_uri 配置报错怎么查？",
			RecentMessages:    []domain.ConversationMessage{},
			ExpectedSourceIDs: []string{evalChunkID("e401-config").String()},
			ExpectedAnswerPoints: []string{
				"核对 auth.redirect_uri",
			},
			RewriteResult: llm.QueryRewriteResult{
				StandaloneQuery: "如何排查 E401 和 auth.redirect_uri 配置错误？",
				KeywordQueries:  []string{"E401", "auth.redirect_uri"},
				SubQuestions:    []string{},
			},
			AnswerText: "核对 auth.redirect_uri 是否与控制台配置一致。",
			CandidatesByQuery: map[string]offlineCandidates{
				"E401 和 auth.redirect_uri 配置报错怎么查？": {
					Chunks: []store.SimilarDocumentChunk{similarChunkWithID(evalChunkID("e401-config"), "核对 auth.redirect_uri。", 0.1)},
				},
				"如何排查 E401 和 auth.redirect_uri 配置错误？": {
					Chunks: []store.SimilarDocumentChunk{similarChunkWithID(evalChunkID("e401-config"), "核对 auth.redirect_uri。", 0.1)},
				},
				"E401": {
					Chunks: []store.SimilarDocumentChunk{similarChunkWithID(evalChunkID("e401-config"), "核对 auth.redirect_uri。", 0.1)},
				},
				"auth.redirect_uri": {
					Chunks: []store.SimilarDocumentChunk{similarChunkWithID(evalChunkID("e401-config"), "核对 auth.redirect_uri。", 0.1)},
				},
			},
		},
		{
			Name:              "single-intent-clear-question",
			Kind:              "single_intent",
			OriginalQuestion:  "登录一直失败，提示 token expired，怎么处理？",
			RecentMessages:    []domain.ConversationMessage{},
			ExpectedSourceIDs: []string{evalEntryID("token-expired").String()},
			ExpectedAnswerPoints: []string{
				"刷新 token",
			},
			RewriteResult: llm.QueryRewriteResult{
				StandaloneQuery: "登录提示 token expired 时如何处理？",
				KeywordQueries:  []string{"token expired"},
				SubQuestions:    []string{},
			},
			AnswerText: "刷新 token 后重新登录。",
			CandidatesByQuery: map[string]offlineCandidates{
				"登录一直失败，提示 token expired，怎么处理？": {
					Entries: []store.SimilarKnowledgeEntry{similarEntryWithID(evalEntryID("token-expired"), "token expired 怎么处理？", "刷新 token。", 0.1)},
				},
				"登录提示 token expired 时如何处理？": {
					Entries: []store.SimilarKnowledgeEntry{similarEntryWithID(evalEntryID("token-expired"), "token expired 怎么处理？", "刷新 token。", 0.1)},
				},
				"token expired": {
					Entries: []store.SimilarKnowledgeEntry{similarEntryWithID(evalEntryID("token-expired"), "token expired 怎么处理？", "刷新 token。", 0.1)},
				},
			},
		},
		{
			Name:              "no-knowledge-hit",
			Kind:              "no_knowledge",
			OriginalQuestion:  "未登记的新模块故障怎么处理？",
			RecentMessages:    []domain.ConversationMessage{},
			ExpectedSourceIDs: []string{},
			ExpectedAnswerPoints: []string{
				"无法从当前公共知识库确认",
			},
			RewriteResult: llm.QueryRewriteResult{
				StandaloneQuery: "未登记的新模块故障怎么处理？",
				KeywordQueries:  []string{"新模块故障"},
				SubQuestions:    []string{},
			},
			AnswerText: "无法从当前公共知识库确认。",
			CandidatesByQuery: map[string]offlineCandidates{
				"未登记的新模块故障怎么处理？": {},
				"新模块故障": {},
			},
		},
		{
			Name:              "invalid-json-fallback",
			Kind:              "invalid_json_fallback",
			OriginalQuestion:  "原始问题能直接命中吗？",
			RecentMessages:    []domain.ConversationMessage{},
			ExpectedSourceIDs: []string{evalEntryID("fallback-original").String()},
			ExpectedAnswerPoints: []string{
				"原始问题单查询",
			},
			RewriteErr: errors.New("invalid_json"),
			AnswerText: "改写失败时使用原始问题单查询。",
			CandidatesByQuery: map[string]offlineCandidates{
				"原始问题能直接命中吗？": {
					Entries: []store.SimilarKnowledgeEntry{similarEntryWithID(evalEntryID("fallback-original"), "原始问题单查询", "原始问题单查询。", 0.1)},
				},
			},
		},
		{
			Name:              "credential-redaction",
			Kind:              "credential_redaction",
			OriginalQuestion:  "api_key=secret-token 泄漏后怎么办？",
			RecentMessages:    []domain.ConversationMessage{},
			ExpectedSourceIDs: []string{evalEntryID("credential-rotate").String()},
			ExpectedAnswerPoints: []string{
				"轮换凭据",
			},
			RewriteResult: llm.QueryRewriteResult{
				StandaloneQuery: "凭据泄漏后怎么办？",
				KeywordQueries:  []string{"凭据泄漏"},
				SubQuestions:    []string{},
			},
			AnswerText: "立即轮换凭据并检查访问日志。",
			CandidatesByQuery: map[string]offlineCandidates{
				"api_key=secret-token 泄漏后怎么办？": {
					Entries: []store.SimilarKnowledgeEntry{similarEntryWithID(evalEntryID("credential-rotate"), "凭据泄漏后怎么办？", "轮换凭据。", 0.1)},
				},
				"凭据泄漏后怎么办？": {
					Entries: []store.SimilarKnowledgeEntry{similarEntryWithID(evalEntryID("credential-rotate"), "凭据泄漏后怎么办？", "轮换凭据。", 0.1)},
				},
				"凭据泄漏": {
					Entries: []store.SimilarKnowledgeEntry{similarEntryWithID(evalEntryID("credential-rotate"), "凭据泄漏后怎么办？", "轮换凭据。", 0.1)},
				},
			},
		},
	}
}

func evalEntryID(seed string) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("entry:"+seed))
}

func evalChunkID(seed string) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("chunk:"+seed))
}
