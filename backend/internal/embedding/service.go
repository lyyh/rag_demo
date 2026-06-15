package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"rag-demo/backend/internal/domain"
)

var ErrMissingAPIKey = errors.New("missing DashScope API key")

type Service interface {
	EmbedText(ctx context.Context, text string) (domain.Vector, error)
}

type DashScopeClient struct {
	apiKey    string
	endpoint  string
	model     string
	dimension int
	http      *http.Client
}

func NewDashScopeClient(apiKey, endpoint, model string, dimension int) *DashScopeClient {
	return &DashScopeClient{
		apiKey:    apiKey,
		endpoint:  endpoint,
		model:     model,
		dimension: dimension,
		http:      &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *DashScopeClient) EmbedText(ctx context.Context, text string) (domain.Vector, error) {
	if c.apiKey == "" {
		return nil, ErrMissingAPIKey
	}

	payload := dashScopeRequest{
		Model: c.model,
		Input: dashScopeInput{Texts: []string{text}},
		Parameters: dashScopeParameters{
			TextType:  "document",
			Dimension: c.dimension,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("dashscope embedding failed: status %d", resp.StatusCode)
	}

	var decoded dashScopeResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, err
	}
	if len(decoded.Output.Embeddings) == 0 {
		return nil, errors.New("dashscope embedding response has no embeddings")
	}

	vector := make(domain.Vector, len(decoded.Output.Embeddings[0].Embedding))
	for i, value := range decoded.Output.Embeddings[0].Embedding {
		vector[i] = float32(value)
	}
	return vector, nil
}

type dashScopeRequest struct {
	Model      string              `json:"model"`
	Input      dashScopeInput      `json:"input"`
	Parameters dashScopeParameters `json:"parameters"`
}

type dashScopeInput struct {
	Texts []string `json:"texts"`
}

type dashScopeParameters struct {
	TextType  string `json:"text_type"`
	Dimension int    `json:"dimension,omitempty"`
}

type dashScopeResponse struct {
	Output struct {
		Embeddings []struct {
			Embedding []float64 `json:"embedding"`
		} `json:"embeddings"`
	} `json:"output"`
}

type StaticService struct {
	Vector domain.Vector
	Err    error
}

func (s StaticService) EmbedText(ctx context.Context, text string) (domain.Vector, error) {
	if s.Err != nil {
		return nil, s.Err
	}
	if len(s.Vector) == 0 {
		return domain.Vector{0.1, 0.2, 0.3}, nil
	}
	return s.Vector, nil
}
