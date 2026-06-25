package commands_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/k1raz/dictionary-tg/internal/app/commands"
	"github.com/k1raz/dictionary-tg/internal/apperrors"
	"github.com/k1raz/dictionary-tg/internal/domain/text_chunk"
	"github.com/k1raz/dictionary-tg/internal/infra/memory"
)

func TestIngestJSONCorpusCreatesChunksAndLexicalItems(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	sources := memory.NewContentSourceRepository(store)
	chunks := memory.NewTextChunkRepository(store)
	lexicalItems := memory.NewLexicalItemRepository(store)
	embedder := memory.NewEmbeddingService()
	vector := memory.NewVectorIndex()

	ingest := commands.NewIngestJSONCorpusUseCase(sources, chunks, lexicalItems, embedder, vector)
	result, err := ingest.Execute(ctx, commands.IngestJSONCorpusInput{
		SourceName: "sample game",
		SourceType: text_chunk.ContentSourceTypeGame,
		Language:   "en",
		Topic:      "dialogue",
		Reader:     strings.NewReader(`["Wake up!", "I had unfinished business."]`),
		BatchSize:  2,
	})
	if err != nil {
		t.Fatalf("ingest json corpus: %v", err)
	}
	if result.StringsRead != 2 {
		t.Fatalf("expected 2 strings read, got %d", result.StringsRead)
	}
	if result.ChunksSaved != 2 {
		t.Fatalf("expected 2 chunks, got %d", result.ChunksSaved)
	}
	if result.WordsSaved == 0 {
		t.Fatal("expected extracted lexical items")
	}
}

func TestIngestJSONCorpusReadsNestedStringValues(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	ingest := commands.NewIngestJSONCorpusUseCase(
		memory.NewContentSourceRepository(store),
		memory.NewTextChunkRepository(store),
		memory.NewLexicalItemRepository(store),
		memory.NewEmbeddingService(),
		memory.NewVectorIndex(),
	)

	result, err := ingest.Execute(ctx, commands.IngestJSONCorpusInput{
		SourceName: "nested",
		SourceType: text_chunk.ContentSourceTypeDialogue,
		Language:   "en",
		Reader:     strings.NewReader(`{"speaker":"ignored key", "lines":["Open the gate.", {"text":"Hold your position."}]}`),
	})
	if err != nil {
		t.Fatalf("ingest nested json corpus: %v", err)
	}
	if result.StringsRead != 3 {
		t.Fatalf("expected 3 string values, got %d", result.StringsRead)
	}
	if result.ChunksSaved != 3 {
		t.Fatalf("expected 3 chunks, got %d", result.ChunksSaved)
	}
}

func TestIngestJSONCorpusValidatesRequiredInput(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	ingest := commands.NewIngestJSONCorpusUseCase(
		memory.NewContentSourceRepository(store),
		memory.NewTextChunkRepository(store),
		memory.NewLexicalItemRepository(store),
		memory.NewEmbeddingService(),
		memory.NewVectorIndex(),
	)

	_, err := ingest.Execute(ctx, commands.IngestJSONCorpusInput{SourceName: "missing reader"})
	if !errors.Is(err, apperrors.ErrJSONCorpusReaderRequired) {
		t.Fatalf("expected reader required error, got %v", err)
	}

	_, err = ingest.Execute(ctx, commands.IngestJSONCorpusInput{Reader: strings.NewReader(`[]`)})
	if !errors.Is(err, apperrors.ErrSourceNameRequired) {
		t.Fatalf("expected source name required error, got %v", err)
	}
}
