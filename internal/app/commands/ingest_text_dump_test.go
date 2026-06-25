package commands_test

import (
	"context"
	"testing"

	"github.com/k1raz/dictionary-tg/internal/app/commands"
	"github.com/k1raz/dictionary-tg/internal/domain/text_chunk"
	"github.com/k1raz/dictionary-tg/internal/infra/memory"
)

func TestIngestTextDumpCreatesChunks(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	sources := memory.NewContentSourceRepository(store)
	chunks := memory.NewTextChunkRepository(store)
	embedder := memory.NewEmbeddingService()
	vector := memory.NewVectorIndex()

	ingest := commands.NewIngestTextDumpUseCase(sources, chunks, embedder, vector)
	result, err := ingest.Execute(ctx, commands.IngestTextDumpInput{
		SourceName: "sample dialogue",
		SourceType: text_chunk.ContentSourceTypeDialogue,
		Language:   "en",
		Text:       "A: I thought you were gone for good.\nB: I had unfinished business.\n\nA: You always do.",
		Topic:      "dialogue",
		Level:      "B2",
	})
	if err != nil {
		t.Fatalf("ingest dump: %v", err)
	}
	if len(result.Chunks) != 2 {
		t.Fatalf("expected two chunks, got %d", len(result.Chunks))
	}
	if result.Chunks[0].ContentHash == "" {
		t.Fatal("expected content hash")
	}
}
