package openai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEmbeddingServiceEmbedTexts(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/embeddings" {
			t.Fatalf("path = %q, want /embeddings", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("authorization = %q", got)
		}
		var request embeddingRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if request.Model != "text-embedding-3-small" {
			t.Fatalf("model = %q", request.Model)
		}
		if request.Dimensions != 3 {
			t.Fatalf("dimensions = %d", request.Dimensions)
		}
		if len(request.Input) != 2 {
			t.Fatalf("input len = %d", len(request.Input))
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"model": "text-embedding-3-small",
			"data": [
				{"index": 0, "embedding": [0.1, 0.2, 0.3]},
				{"index": 1, "embedding": [0.4, 0.5, 0.6]}
			]
		}`))
	}))
	defer server.Close()

	service := NewEmbeddingService(server.URL, "test-key", "text-embedding-3-small", 3)
	vectors, err := service.EmbedTexts(context.Background(), []string{"hello", "world"})
	if err != nil {
		t.Fatalf("EmbedTexts() error = %v", err)
	}
	if len(vectors) != 2 || len(vectors[0]) != 3 || len(vectors[1]) != 3 {
		t.Fatalf("unexpected vectors shape: %#v", vectors)
	}
	if vectors[1][2] != 0.6 {
		t.Fatalf("vectors[1][2] = %v", vectors[1][2])
	}
}

func TestSimilarityJudgeStructuredResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/responses" {
			t.Fatalf("path = %q, want /responses", r.URL.Path)
		}
		var request responseRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if request.Model != "gpt-5.4-nano" {
			t.Fatalf("model = %q", request.Model)
		}
		if request.Text.Format.Type != "json_schema" {
			t.Fatalf("format type = %q", request.Text.Format.Type)
		}
		if request.Text.Format.Name != "similarity_judge" {
			t.Fatalf("schema name = %q", request.Text.Format.Name)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"output": [{
				"type": "message",
				"content": [{"type": "output_text", "text": "{\"related\": true}"}]
			}]
		}`))
	}))
	defer server.Close()

	judge := NewSimilarityJudge(server.URL, "test-key", "gpt-5.4-nano")
	related, err := judge.AreWordsRelated(context.Background(), "negotiate", "bargain")
	if err != nil {
		t.Fatalf("AreWordsRelated() error = %v", err)
	}
	if !related {
		t.Fatalf("related = false, want true")
	}
}
