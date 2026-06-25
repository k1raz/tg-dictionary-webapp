package commands

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/app/services"
	"github.com/k1raz/dictionary-tg/internal/domain/text_chunk"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

type IngestTextDumpUseCase struct {
	sources  ports.ContentSourceRepository
	chunks   ports.TextChunkRepository
	embedder ports.EmbeddingService
	vector   ports.VectorIndex
}

type IngestTextDumpInput struct {
	SourceName string
	SourceType text_chunk.ContentSourceType
	Language   string
	Text       string
	Topic      string
	Level      string
}

type IngestTextDumpOutput struct {
	Source text_chunk.ContentSource
	Chunks []text_chunk.TextChunk
}

func NewIngestTextDumpUseCase(sources ports.ContentSourceRepository, chunks ports.TextChunkRepository, embedder ports.EmbeddingService, vector ports.VectorIndex) *IngestTextDumpUseCase {
	return &IngestTextDumpUseCase{sources: sources, chunks: chunks, embedder: embedder, vector: vector}
}

func (uc *IngestTextDumpUseCase) Execute(ctx context.Context, input IngestTextDumpInput) (*IngestTextDumpOutput, error) {
	sourceType := input.SourceType
	if sourceType == "" {
		sourceType = text_chunk.ContentSourceTypeOther
	}

	source := text_chunk.NewContentSource(input.SourceName, sourceType, input.Language)
	if err := uc.sources.Save(ctx, source); err != nil {
		return nil, err
	}

	chunks := chunkDump(source.ID, input.Text, input.Topic, input.Level)
	if err := uc.chunks.SaveMany(ctx, chunks); err != nil {
		return nil, err
	}
	if len(chunks) == 0 {
		return &IngestTextDumpOutput{Source: source, Chunks: chunks}, nil
	}

	texts := make([]string, 0, len(chunks))
	for _, chunk := range chunks {
		texts = append(texts, services.BuildTextChunkEmbeddingText(chunk, &source))
	}
	vectors, err := uc.embedder.EmbedTexts(ctx, texts)
	if err != nil {
		return nil, err
	}
	docs := make([]ports.VectorDocument, 0, len(chunks))
	for idx, chunk := range chunks {
		docs = append(docs, ports.VectorDocument{
			ID:         uuid.New(),
			EntityID:   chunk.ID,
			EntityType: services.EntityTypeTextChunk,
			Text:       texts[idx],
			Vector:     vectors[idx],
			Metadata: map[string]string{
				"source":   source.Name,
				"language": source.Language,
				"topic":    chunk.Topic,
				"level":    chunk.Level,
			},
		})
	}
	if err := upsertVectorDocuments(ctx, uc.vector, docs); err != nil {
		return nil, err
	}

	return &IngestTextDumpOutput{Source: source, Chunks: chunks}, nil
}

func chunkDump(sourceID uuid.UUID, dump, topic, level string) []text_chunk.TextChunk {
	parts := strings.Split(dump, "\n\n")
	chunks := make([]text_chunk.TextChunk, 0, len(parts))
	for _, part := range parts {
		normalized := text_chunk.NormalizeText(part)
		if normalized == "" {
			continue
		}
		chunks = append(chunks, text_chunk.New(sourceID, normalized, "", "", topic, level, len(chunks)+1))
	}
	return chunks
}
