package openai

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

type EmbeddingService struct {
	client     client
	model      string
	dimensions int
}

func NewEmbeddingService(baseURL, apiKey, model string, dimensions int) *EmbeddingService {
	if strings.TrimSpace(model) == "" {
		model = DefaultEmbeddingModel
	}
	if dimensions <= 0 {
		dimensions = DefaultEmbeddingDimensions
	}

	return &EmbeddingService{
		client:     newClient(baseURL, apiKey),
		model:      model,
		dimensions: dimensions,
	}
}

func (s *EmbeddingService) Model() string {
	return s.model
}

func (s *EmbeddingService) Dimensions() int {
	return s.dimensions
}

func (s *EmbeddingService) EmbedText(ctx context.Context, text string) ([]float32, error) {
	vectors, err := s.EmbedTexts(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	if len(vectors) == 0 {
		return nil, fmt.Errorf("openai embedding response has no vectors")
	}
	return vectors[0], nil
}

func (s *EmbeddingService) EmbedTexts(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	var response embeddingResponse
	if err := s.client.postJSON(ctx, "/embeddings", embeddingRequest{
		Model:          s.model,
		Input:          texts,
		Dimensions:     s.dimensions,
		EncodingFormat: "float",
	}, &response); err != nil {
		return nil, fmt.Errorf("create openai embeddings: %w", err)
	}

	if len(response.Data) != len(texts) {
		return nil, fmt.Errorf("openai embedding response vectors mismatch: got %d want %d", len(response.Data), len(texts))
	}
	sort.Slice(response.Data, func(i, j int) bool {
		return response.Data[i].Index < response.Data[j].Index
	})

	vectors := make([][]float32, len(response.Data))
	for idx, item := range response.Data {
		if item.Index < 0 || item.Index >= len(texts) {
			return nil, fmt.Errorf("openai embedding response has invalid index %d", item.Index)
		}
		if len(item.Embedding) != s.dimensions {
			return nil, fmt.Errorf("openai embedding %d has %d dimensions, expected %d", item.Index, len(item.Embedding), s.dimensions)
		}
		vectors[idx] = item.Embedding
	}
	return vectors, nil
}

type embeddingRequest struct {
	Model          string   `json:"model"`
	Input          []string `json:"input"`
	Dimensions     int      `json:"dimensions,omitempty"`
	EncodingFormat string   `json:"encoding_format,omitempty"`
}

type embeddingResponse struct {
	Data []struct {
		Index     int       `json:"index"`
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
	Model string `json:"model"`
}
