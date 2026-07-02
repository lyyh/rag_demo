package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"rag-demo/backend/internal/domain"
)

var ErrMissingAPIKey = errors.New("missing DeepSeek API key")

type Source struct {
	Type     string  `json:"type"`
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Content  string  `json:"content"`
	Distance float64 `json:"distance"`
}

type QAPair struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type QueryRewriteResult struct {
	StandaloneQuery string   `json:"standalone_query"`
	KeywordQueries  []string `json:"keyword_queries"`
	SubQuestions    []string `json:"sub_questions"`
}

type Service interface {
	GenerateAnswer(ctx context.Context, originalQuestion, standaloneQuery string, sources []Source) (string, error)
	RewriteQuery(ctx context.Context, question string, recentMessages []domain.ConversationMessage) (QueryRewriteResult, error)
	Crystallize(ctx context.Context, messages []domain.ConversationMessage) (QAPair, error)
}

type DeepSeekClient struct {
	apiKey         string
	baseURL        string
	model          string
	rewriteModel   string
	rewriteTimeout time.Duration
	http           *http.Client
}

func NewDeepSeekClient(apiKey, baseURL, model string) *DeepSeekClient {
	return NewDeepSeekClientWithRewrite(apiKey, baseURL, model, model, 5*time.Second)
}

func NewDeepSeekClientWithRewrite(apiKey, baseURL, model, rewriteModel string, rewriteTimeout time.Duration) *DeepSeekClient {
	if strings.TrimSpace(rewriteModel) == "" {
		rewriteModel = model
	}
	return &DeepSeekClient{
		apiKey:         apiKey,
		baseURL:        strings.TrimRight(baseURL, "/"),
		model:          model,
		rewriteModel:   rewriteModel,
		rewriteTimeout: rewriteTimeout,
		http:           &http.Client{Timeout: 60 * time.Second},
	}
}

func (c *DeepSeekClient) GenerateAnswer(ctx context.Context, originalQuestion, standaloneQuery string, sources []Source) (string, error) {
	if c.apiKey == "" {
		return "", ErrMissingAPIKey
	}

	var contextBuilder strings.Builder
	for i, source := range sources {
		contextBuilder.WriteString(fmt.Sprintf("[%d] %s %s\n%s\n\n", i+1, source.Type, source.Title, source.Content))
	}

	content := "请只基于给定上下文回答运营人员的问题。若上下文不足，请明确说明无法从当前公共知识库确认。\n\n上下文：\n" +
		contextBuilder.String() +
		"\n运营人员原始问题：\n" + redactCredentialText(originalQuestion) +
		"\n\n用于检索的规范化问题：\n" + redactCredentialText(standaloneQuery) +
		"\n\n请优先回答运营人员原始问题。规范化问题仅用于帮助理解指代和上下文，不得替代原始问题。"

	answer, err := c.chat(ctx, []chatMessage{
		{Role: "system", Content: "你是企业级 RAG 问答系统的助手，面向运营人员，回答要准确、可执行、避免编造。"},
		{Role: "user", Content: content},
	})
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(answer), nil
}

func (c *DeepSeekClient) RewriteQuery(ctx context.Context, question string, recentMessages []domain.ConversationMessage) (QueryRewriteResult, error) {
	if c.apiKey == "" {
		return QueryRewriteResult{}, ErrMissingAPIKey
	}

	if c.rewriteTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.rewriteTimeout)
		defer cancel()
	}

	var transcript strings.Builder
	for _, message := range recentMessages {
		transcript.WriteString(string(message.Role))
		transcript.WriteString(": ")
		transcript.WriteString(redactCredentialText(message.Content))
		transcript.WriteString("\n")
	}

	content := "请将运营人员当前问题改写为检索查询，严格返回 JSON，格式为 {\"standalone_query\":\"...\",\"keyword_queries\":[\"...\"],\"sub_questions\":[\"...\"]}。不要返回 Markdown。\n\n" +
		"规则：standalone_query 必填且最多 300 字；keyword_queries 最多 3 个且每个最多 80 字；sub_questions 仅多意图时填写，最多 3 个且每个最多 200 字。只能使用当前问题和近期对话中明确出现的信息，不要凭空补全错误码、模块名、配置项、接口名、结论或解决步骤。凭据类敏感信息统一替换为 [REDACTED_CREDENTIAL]。\n\n" +
		"近期对话：\n" + transcript.String() +
		"\n当前问题：\n" + redactCredentialText(question)

	raw, err := c.chatWithModel(ctx, c.rewriteModel, []chatMessage{
		{Role: "system", Content: "你负责把企业 RAG 问答的口语化问题改写为有限数量的检索查询，只能输出严格 JSON。"},
		{Role: "user", Content: content},
	})
	if err != nil {
		return QueryRewriteResult{}, err
	}

	return parseQueryRewriteResult(raw)
}

func (c *DeepSeekClient) Crystallize(ctx context.Context, messages []domain.ConversationMessage) (QAPair, error) {
	if c.apiKey == "" {
		return QAPair{}, ErrMissingAPIKey
	}

	var transcript strings.Builder
	for _, message := range messages {
		transcript.WriteString(string(message.Role))
		transcript.WriteString(": ")
		transcript.WriteString(message.Content)
		transcript.WriteString("\n")
	}

	content := "请把以下对话沉淀为一个可复用的知识条目，严格返回 JSON，格式为 {\"question\":\"...\",\"answer\":\"...\"}。不要返回 Markdown。\n\n" + transcript.String()
	raw, err := c.chat(ctx, []chatMessage{
		{Role: "system", Content: "你负责把运营人员对话沉淀成规范 Q&A。问题要泛化，答案要保留可执行步骤和边界。"},
		{Role: "user", Content: content},
	})
	if err != nil {
		return QAPair{}, err
	}

	pair, err := parseQAPair(raw)
	if err != nil {
		return QAPair{}, err
	}
	return pair, nil
}

func (c *DeepSeekClient) chat(ctx context.Context, messages []chatMessage) (string, error) {
	return c.chatWithModel(ctx, c.model, messages)
}

func (c *DeepSeekClient) chatWithModel(ctx context.Context, model string, messages []chatMessage) (string, error) {
	payload := chatRequest{
		Model:       model,
		Messages:    messages,
		Temperature: 0.2,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("deepseek chat failed: status %d", resp.StatusCode)
	}

	var decoded chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return "", err
	}
	if len(decoded.Choices) == 0 {
		return "", errors.New("deepseek response has no choices")
	}
	return decoded.Choices[0].Message.Content, nil
}

func parseQAPair(raw string) (QAPair, error) {
	raw = stripJSONFence(raw)

	var pair QAPair
	if err := json.Unmarshal([]byte(raw), &pair); err != nil {
		return QAPair{}, err
	}
	if strings.TrimSpace(pair.Question) == "" || strings.TrimSpace(pair.Answer) == "" {
		return QAPair{}, errors.New("crystallized Q&A is incomplete")
	}
	pair.Question = strings.TrimSpace(pair.Question)
	pair.Answer = strings.TrimSpace(pair.Answer)
	return pair, nil
}

func parseQueryRewriteResult(raw string) (QueryRewriteResult, error) {
	decoder := json.NewDecoder(strings.NewReader(stripJSONFence(raw)))
	decoder.DisallowUnknownFields()

	var result QueryRewriteResult
	if err := decoder.Decode(&result); err != nil {
		return QueryRewriteResult{}, err
	}
	if strings.TrimSpace(result.StandaloneQuery) == "" {
		return QueryRewriteResult{}, errors.New("query rewrite standalone_query is required")
	}
	if result.KeywordQueries == nil {
		return QueryRewriteResult{}, errors.New("query rewrite keyword_queries is required")
	}
	if result.SubQuestions == nil {
		return QueryRewriteResult{}, errors.New("query rewrite sub_questions is required")
	}

	standalone, err := cleanRewriteText(result.StandaloneQuery, 300, "standalone_query")
	if err != nil {
		return QueryRewriteResult{}, err
	}
	keywords, err := cleanRewriteList(result.KeywordQueries, 3, 80, "keyword_queries")
	if err != nil {
		return QueryRewriteResult{}, err
	}
	subQuestions, err := cleanRewriteList(result.SubQuestions, 3, 200, "sub_questions")
	if err != nil {
		return QueryRewriteResult{}, err
	}

	return QueryRewriteResult{
		StandaloneQuery: standalone,
		KeywordQueries:  keywords,
		SubQuestions:    subQuestions,
	}, nil
}

func stripJSONFence(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	return strings.TrimSpace(raw)
}

func cleanRewriteList(values []string, maxItems, maxRunes int, field string) ([]string, error) {
	if len(values) > maxItems {
		return nil, fmt.Errorf("query rewrite %s has too many items", field)
	}
	cleaned := make([]string, 0, len(values))
	for _, value := range values {
		text, err := cleanRewriteText(value, maxRunes, field)
		if err != nil {
			return nil, err
		}
		cleaned = append(cleaned, text)
	}
	return cleaned, nil
}

func cleanRewriteText(value string, maxRunes int, field string) (string, error) {
	text := strings.TrimSpace(value)
	if text == "" {
		return "", fmt.Errorf("query rewrite %s contains empty value", field)
	}
	if len([]rune(text)) > maxRunes {
		return "", fmt.Errorf("query rewrite %s exceeds length limit", field)
	}
	return redactCredentialText(text), nil
}

var credentialPattern = regexp.MustCompile(`(?i)\b(token|password|secret|access_key|refresh_token|cookie|api_key)\b\s*[:=]\s*[^,\s，。；;]+`)

func redactCredentialText(text string) string {
	return credentialPattern.ReplaceAllString(text, "[REDACTED_CREDENTIAL]")
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}

type StaticService struct {
	Answer        string
	Pair          QAPair
	RewriteResult QueryRewriteResult
	Err           error
	RewriteErr    error
}

func (s StaticService) GenerateAnswer(ctx context.Context, originalQuestion, standaloneQuery string, sources []Source) (string, error) {
	if s.Err != nil {
		return "", s.Err
	}
	if s.Answer == "" {
		return "已根据当前公共知识库生成答案。", nil
	}
	return s.Answer, nil
}

func (s StaticService) RewriteQuery(ctx context.Context, question string, recentMessages []domain.ConversationMessage) (QueryRewriteResult, error) {
	if s.RewriteErr != nil {
		return QueryRewriteResult{}, s.RewriteErr
	}
	if strings.TrimSpace(s.RewriteResult.StandaloneQuery) == "" {
		return QueryRewriteResult{StandaloneQuery: question, KeywordQueries: []string{}, SubQuestions: []string{}}, nil
	}
	return s.RewriteResult, nil
}

func (s StaticService) Crystallize(ctx context.Context, messages []domain.ConversationMessage) (QAPair, error) {
	if s.Err != nil {
		return QAPair{}, s.Err
	}
	if s.Pair.Question == "" {
		return QAPair{Question: "如何处理重复性问题？", Answer: "按公共知识库中的排查步骤处理。"}, nil
	}
	return s.Pair, nil
}
