package commands_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/app/commands"
	"github.com/k1raz/dictionary-tg/internal/apperrors"
	"github.com/k1raz/dictionary-tg/internal/infra/memory"
)

func TestAddWordIndexesWordForSearch(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	words := memory.NewWordRepository(store)
	embedder := memory.NewEmbeddingService()
	vector := memory.NewVectorIndex()

	addWord := commands.NewAddWordUseCase(words, embedder, vector)
	searchWords := commands.NewSearchWordsUseCase(words, embedder, vector)

	userID := uuid.New()
	_, err := addWord.Execute(ctx, commands.AddWordInput{
		UserID:      userID,
		Word:        "negotiate",
		Translation: "вести переговоры",
		Explanation: "to discuss something in order to reach an agreement",
		Example:     "We need to negotiate the contract terms.",
		Topic:       "business communication",
		Level:       "B2",
	})
	if err != nil {
		t.Fatalf("add word: %v", err)
	}

	result, err := searchWords.Execute(ctx, commands.SearchWordsInput{
		UserID: userID,
		Query:  "reach an agreement about contract terms",
		Mode:   commands.SearchModeUserOnly,
		Limit:  3,
	})
	if err != nil {
		t.Fatalf("search words: %v", err)
	}
	if len(result.Results) != 1 {
		t.Fatalf("expected one result, got %d", len(result.Results))
	}
	if result.Results[0].Word.Word != "negotiate" {
		t.Fatalf("expected negotiate, got %q", result.Results[0].Word.Word)
	}
}

func TestAddWordRequiresWord(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	addWord := commands.NewAddWordUseCase(
		memory.NewWordRepository(store),
		memory.NewEmbeddingService(),
		memory.NewVectorIndex(),
	)

	_, err := addWord.Execute(ctx, commands.AddWordInput{UserID: uuid.New()})
	if !errors.Is(err, apperrors.ErrWordRequired) {
		t.Fatalf("expected word required error, got %v", err)
	}
}
