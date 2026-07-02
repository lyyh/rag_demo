package llm

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"rag-demo/backend/internal/domain"
)

func TestDeepSeekClientRewriteQueryParsesStrictJSONAndRedactsCredentials(t *testing.T) {
	client := newTestDeepSeekClient(t, `{
		"standalone_query": "如何处理订单同步失败 password=abc123",
		"keyword_queries": ["订单同步失败", "token:secret-value"],
		"sub_questions": []
	}`)

	result, err := client.RewriteQuery(context.Background(), "刚才那个同步失败咋办？", []domain.ConversationMessage{
		{Role: domain.MessageRoleOperator, Content: "订单同步失败"},
	})
	if err != nil {
		t.Fatalf("RewriteQuery() error = %v", err)
	}

	if result.StandaloneQuery != "如何处理订单同步失败 [REDACTED_CREDENTIAL]" {
		t.Fatalf("StandaloneQuery = %q", result.StandaloneQuery)
	}
	if result.KeywordQueries[1] != "[REDACTED_CREDENTIAL]" {
		t.Fatalf("KeywordQueries = %#v", result.KeywordQueries)
	}
}

func TestDeepSeekClientRewriteQueryRejectsInvalidJSON(t *testing.T) {
	client := newTestDeepSeekClient(t, `not json`)

	_, err := client.RewriteQuery(context.Background(), "问题", nil)

	if err == nil {
		t.Fatal("expected invalid JSON error")
	}
}

func TestDeepSeekClientRewriteQueryRejectsInvalidOutput(t *testing.T) {
	client := newTestDeepSeekClient(t, `{
		"standalone_query": "",
		"keyword_queries": ["a", "b", "c", "d"],
		"sub_questions": []
	}`)

	_, err := client.RewriteQuery(context.Background(), "问题", nil)

	if err == nil {
		t.Fatal("expected invalid output error")
	}
}

func TestDeepSeekClientRewriteQueryRejectsMissingRequiredFields(t *testing.T) {
	client := newTestDeepSeekClient(t, `{
		"standalone_query": "规范问题",
		"keyword_queries": []
	}`)

	_, err := client.RewriteQuery(context.Background(), "问题", nil)

	if err == nil {
		t.Fatal("expected missing field error")
	}
}

func TestDeepSeekClientRewriteQueryUsesRewriteModel(t *testing.T) {
	var gotBody string
	client := NewDeepSeekClientWithRewrite("test-key", "https://deepseek.test", "answer-model", "rewrite-model", time.Second)
	client.http = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		return chatResponseForContent(`{"standalone_query":"规范问题","keyword_queries":[],"sub_questions":[]}`), nil
	})}

	_, err := client.RewriteQuery(context.Background(), "问题", nil)
	if err != nil {
		t.Fatalf("RewriteQuery() error = %v", err)
	}

	if !strings.Contains(gotBody, `"model":"rewrite-model"`) {
		t.Fatalf("request body = %s", gotBody)
	}
}

func TestDeepSeekClientGenerateAnswerIncludesOriginalAndStandaloneQuestions(t *testing.T) {
	var gotBody string
	client := NewDeepSeekClientWithRewrite("test-key", "https://deepseek.test", "answer-model", "rewrite-model", time.Second)
	client.http = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		return chatResponseForContent("答案"), nil
	})}

	_, err := client.GenerateAnswer(context.Background(), "刚才那个同步失败咋办？", "如何处理订单同步失败？", []Source{{
		Type:    "knowledge_entry",
		ID:      "entry-1",
		Title:   "订单同步失败",
		Content: "检查同步任务日志。",
	}})
	if err != nil {
		t.Fatalf("GenerateAnswer() error = %v", err)
	}

	for _, want := range []string{"运营人员原始问题", "刚才那个同步失败咋办？", "用于检索的规范化问题", "如何处理订单同步失败？", "请优先回答运营人员原始问题"} {
		if !strings.Contains(gotBody, want) {
			t.Fatalf("request body missing %q: %s", want, gotBody)
		}
	}
}

func newTestDeepSeekClient(t *testing.T, content string) *DeepSeekClient {
	t.Helper()

	client := NewDeepSeekClientWithRewrite("test-key", "https://deepseek.test", "answer-model", "rewrite-model", time.Second)
	client.http = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/chat/completions" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		return chatResponseForContent(content), nil
	})}
	return client
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func chatResponseForContent(content string) *http.Response {
	escaped := strings.ReplaceAll(content, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	escaped = strings.ReplaceAll(escaped, "\n", `\n`)
	escaped = strings.ReplaceAll(escaped, "\t", `\t`)
	body := `{"choices":[{"message":{"role":"assistant","content":"` + escaped + `"}}]}`
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}
}
