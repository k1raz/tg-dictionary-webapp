package memory

import (
	"context"
	"hash/fnv"
	"math"
	"sort"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

const defaultEmbeddingDimensions = 64

type EmbeddingService struct {
	dimensions int
}

func NewEmbeddingService() *EmbeddingService {
	return &EmbeddingService{dimensions: defaultEmbeddingDimensions}
}

func (s *EmbeddingService) EmbedText(ctx context.Context, text string) ([]float32, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	vector := make([]float32, s.dimensions)
	for _, token := range strings.Fields(strings.ToLower(text)) {
		idx := int(hash(token) % uint64(s.dimensions))
		vector[idx] += 1
	}
	normalize(vector)
	return vector, nil
}

func (s *EmbeddingService) EmbedTexts(ctx context.Context, texts []string) ([][]float32, error) {
	vectors := make([][]float32, 0, len(texts))
	for _, text := range texts {
		vector, err := s.EmbedText(ctx, text)
		if err != nil {
			return nil, err
		}
		vectors = append(vectors, vector)
	}
	return vectors, nil
}

type VectorIndex struct {
	mu   sync.RWMutex
	docs map[string]ports.VectorDocument
}

func NewVectorIndex() *VectorIndex {
	return &VectorIndex{docs: make(map[string]ports.VectorDocument)}
}

func (i *VectorIndex) Upsert(ctx context.Context, doc ports.VectorDocument) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if doc.ID == uuid.Nil {
		doc.ID = uuid.New()
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	i.docs[doc.EntityType+":"+doc.EntityID.String()] = doc
	return nil
}

func (i *VectorIndex) UpsertMany(ctx context.Context, docs []ports.VectorDocument) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	for _, doc := range docs {
		if doc.ID == uuid.Nil {
			doc.ID = uuid.New()
		}
		i.docs[doc.EntityType+":"+doc.EntityID.String()] = doc
	}
	return nil
}

func (i *VectorIndex) Search(ctx context.Context, queryVector []float32, filter ports.VectorFilter, limit int) ([]ports.VectorSearchResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	i.mu.RLock()
	defer i.mu.RUnlock()

	results := make([]ports.VectorSearchResult, 0)
	for _, doc := range i.docs {
		if !matchesFilter(doc, filter) {
			continue
		}
		results = append(results, ports.VectorSearchResult{
			EntityID:   doc.EntityID,
			EntityType: doc.EntityType,
			Score:      cosine(queryVector, doc.Vector),
			Text:       doc.Text,
			Metadata:   doc.Metadata,
		})
	}

	sort.Slice(results, func(a, b int) bool {
		return results[a].Score > results[b].Score
	})

	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}
	return results, nil
}

func (i *VectorIndex) DeleteByEntity(ctx context.Context, entityType string, entityID uuid.UUID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	delete(i.docs, entityType+":"+entityID.String())
	return nil
}

func matchesFilter(doc ports.VectorDocument, filter ports.VectorFilter) bool {
	if filter.UserID != nil {
		if doc.UserID == nil {
			if !filter.IncludeGlobal {
				return false
			}
		} else if *doc.UserID != *filter.UserID {
			return false
		}
	}
	if len(filter.EntityType) > 0 && !contains(filter.EntityType, doc.EntityType) {
		return false
	}
	if len(filter.Level) > 0 && !contains(filter.Level, doc.Metadata["level"]) {
		return false
	}
	if len(filter.Topic) > 0 && !contains(filter.Topic, doc.Metadata["topic"]) {
		return false
	}
	if filter.Language != "" && doc.Metadata["language"] != filter.Language {
		return false
	}
	return true
}

func contains(values []string, value string) bool {
	for _, current := range values {
		if current == value {
			return true
		}
	}
	return false
}

func hash(text string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(text))
	return h.Sum64()
}

func normalize(vector []float32) {
	var sum float64
	for _, value := range vector {
		sum += float64(value * value)
	}
	if sum == 0 {
		return
	}
	length := float32(math.Sqrt(sum))
	for idx := range vector {
		vector[idx] /= length
	}
}

func cosine(a, b []float32) float64 {
	if len(a) == 0 || len(b) == 0 || len(a) != len(b) {
		return 0
	}
	var score float64
	for idx := range a {
		score += float64(a[idx] * b[idx])
	}
	return score
}
