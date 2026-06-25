package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/domain/exercise"
)

type EmbeddingService interface {
	EmbedText(ctx context.Context, text string) ([]float32, error)
	EmbedTexts(ctx context.Context, texts []string) ([][]float32, error)
}

type VectorDocument struct {
	ID         uuid.UUID
	EntityID   uuid.UUID
	EntityType string
	UserID     *uuid.UUID
	Text       string
	Vector     []float32
	Metadata   map[string]string
}

type VectorSearchResult struct {
	EntityID   uuid.UUID
	EntityType string
	Score      float64
	Text       string
	Metadata   map[string]string
}

type VectorFilter struct {
	UserID        *uuid.UUID
	IncludeGlobal bool
	EntityType    []string
	Level         []string
	Topic         []string
	Language      string
}

type VectorIndex interface {
	Upsert(ctx context.Context, doc VectorDocument) error
	Search(ctx context.Context, queryVector []float32, filter VectorFilter, limit int) ([]VectorSearchResult, error)
	DeleteByEntity(ctx context.Context, entityType string, entityID uuid.UUID) error
}

type EnrichedWord struct {
	Translation string
	Explanation string
	Example     string
	Level       string
	Topic       string
}

type WordEnrichmentInput struct {
	Word        string
	Translation string
	Explanation string
	Example     string
	UserNote    string
	Level       string
	Topic       string
}

type WordEnricher interface {
	EnrichWord(ctx context.Context, input WordEnrichmentInput) (*EnrichedWord, error)
}

type MistakeExplanation struct {
	CorrectSentence  string
	Explanation      string
	ErrorType        string
	GrammarConceptID *uuid.UUID
}

type ExerciseInput struct {
	UserID     uuid.UUID
	EntityID   uuid.UUID
	EntityType string
	Topic      string
	Level      string
}

type LLMService interface {
	EnrichWord(ctx context.Context, input string) (*EnrichedWord, error)
	ExplainMistake(ctx context.Context, sentence string) (*MistakeExplanation, error)
	GenerateExercise(ctx context.Context, input ExerciseInput) (*exercise.Exercise, error)
}
