package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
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

type Service interface {
	GenerateAnswer(ctx context.Context, question string, sources []Source) (string, error)
	Crystallize(ctx context.Context, messages []domain.ConversationMessage) (QAPair, error)
}

type DeepSeekClient struct {
	apiKey  string
	baseURL string
	model   string
	http    *http.Client
}

func NewDeepSeekClient(apiKey, baseURL, model string) *DeepSeekClient {
	return &DeepSeekClient{
		apiKey:  apiKey,
		baseURL: strings.TrimRight(baseURL, "/"),
		model:   model,
		http:    &http.Client{Timeout: 60 * time.Second},
	}
}

func (c *DeepSeekClient) GenerateAnswer(ctx context.Context, question string, sources []Source) (string, error) {
	if c.apiKey == "" {
		return "", ErrMissingAPIKey
	}

	var contextBuilder strings.Builder
	for i, source := range sources {
		contextBuilder.WriteString(fmt.Sprintf("[%d] %s %s\n%s\n\n", i+1, source.Type, source.Title, source.Content))
	}

	content := "请只基于给定上下文回答运营人员的问题。若上下文不足，请明确说明无法从当前公共知识库确认。\n\n上下文：\n" +
		contextBuilder.String() +
		"\n问题：" + question

	answer, err := c.chat(ctx, []chatMessage{
		{Role: "system", Content: "你是企业级 RAG 问答系统的助手，面向运营人员，回答要准确、可执行、避免编造。"},
		{Role: "user", Content: content},
	})
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(answer), nil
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
	payload := chatRequest{
		Model:       c.model,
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
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)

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
	Answer string
	Pair   QAPair
	Err    error
}

func (s StaticService) GenerateAnswer(ctx context.Context, question string, sources []Source) (string, error) {
	if s.Err != nil {
		return "", s.Err
	}
	if s.Answer == "" {
		return "已根据当前公共知识库生成答案。", nil
	}
	return s.Answer, nil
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
