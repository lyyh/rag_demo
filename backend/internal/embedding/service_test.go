package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func TestDashScopeClientUsesCompatibleEmbeddingsPayload(t *testing.T) {
	var got struct {
		Model      string `json:"model"`
		Input      string `json:"input"`
		Dimensions int    `json:"dimensions"`
	}

	client := NewDashScopeClient("test-key", "https://dashscope.aliyuncs.com/compatible-mode/v1", "text-embedding-v4", 1024)
	client.http = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s", r.Method)
		}
		if gotURL := r.URL.String(); gotURL != "https://dashscope.aliyuncs.com/compatible-mode/v1/embeddings" {
			t.Fatalf("url = %q", gotURL)
		}
		if auth := r.Header.Get("Authorization"); auth != "Bearer test-key" {
			t.Fatalf("Authorization = %q", auth)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(bytes.NewBufferString(`{"data":[{"embedding":[0.1,0.2,0.3]}]}`)),
		}, nil
	})}

	vector, err := client.EmbedText(context.Background(), "数据库连接失败怎么办")
	if err != nil {
		t.Fatalf("EmbedText() error = %v", err)
	}

	if got.Model != "text-embedding-v4" {
		t.Fatalf("model = %q", got.Model)
	}
	if got.Input != "数据库连接失败怎么办" {
		t.Fatalf("input = %q", got.Input)
	}
	if got.Dimensions != 1024 {
		t.Fatalf("dimensions = %d", got.Dimensions)
	}
	if len(vector) != 3 || vector[0] != 0.1 || vector[1] != 0.2 || vector[2] != 0.3 {
		t.Fatalf("vector = %#v", vector)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return fn(r)
}
