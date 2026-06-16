package embedding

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
		endpoint:  normalizeEmbeddingEndpoint(endpoint),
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
		Model:      c.model,
		Input:      text,
		Dimensions: c.dimension,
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
	embedding := decoded.firstEmbedding()
	if len(embedding) == 0 {
		return nil, errors.New("dashscope embedding response has no embeddings")
	}

	vector := make(domain.Vector, len(embedding))
	for i, value := range embedding {
		vector[i] = float32(value)
	}
	return vector, nil
}

type dashScopeRequest struct {
	Model      string `json:"model"`
	Input      string `json:"input"`
	Dimensions int    `json:"dimensions,omitempty"`
}

type dashScopeResponse struct {
	Data []struct {
		Embedding []float64 `json:"embedding"`
	} `json:"data"`
	Output struct {
		Embeddings []struct {
			Embedding []float64 `json:"embedding"`
		} `json:"embeddings"`
	} `json:"output"`
}

func (r dashScopeResponse) firstEmbedding() []float64 {
	if len(r.Data) > 0 {
		return r.Data[0].Embedding
	}
	if len(r.Output.Embeddings) > 0 {
		return r.Output.Embeddings[0].Embedding
	}
	return nil
}

func normalizeEmbeddingEndpoint(endpoint string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(endpoint), "/")
	if strings.HasSuffix(trimmed, "/compatible-mode/v1") {
		return trimmed + "/embeddings"
	}
	return endpoint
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
