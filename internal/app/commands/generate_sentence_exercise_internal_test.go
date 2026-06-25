package commands

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
	"github.com/k1raz/dictionary-tg/internal/domain/word_entry"
)

type failingWordRepository struct {
	err error
}

func (r failingWordRepository) Save(ctx context.Context, word word_entry.WordEntry) error {
	return nil
}

func (r failingWordRepository) GetByID(ctx context.Context, id uuid.UUID) (*word_entry.WordEntry, error) {
	return nil, r.err
}

func (r failingWordRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]word_entry.WordEntry, error) {
	return nil, r.err
}

func (r failingWordRepository) OldestAndNewestByUser(ctx context.Context, userID uuid.UUID) (*word_entry.WordEntry, *word_entry.WordEntry, error) {
	return nil, nil, r.err
}

type failingLexicalRepository struct {
	err error
}

func (r failingLexicalRepository) Save(ctx context.Context, item lexical.LexicalItem) error {
	return nil
}

func (r failingLexicalRepository) GetByID(ctx context.Context, id uuid.UUID) (*lexical.LexicalItem, error) {
	return nil, r.err
}

func (r failingLexicalRepository) GetByText(ctx context.Context, text string) (*lexical.LexicalItem, error) {
	return nil, r.err
}

func (r failingLexicalRepository) OldestAndNewest(ctx context.Context) (*lexical.LexicalItem, *lexical.LexicalItem, error) {
	return nil, nil, r.err
}

func TestExerciseWordsReturnsLexicalFallbackError(t *testing.T) {
	wordErr := errors.New("word fallback failed")
	lexicalErr := errors.New("lexical fallback failed")
	uc := NewGenerateSentenceExerciseUseCase(nil, failingWordRepository{err: wordErr}).
		WithLexicalItems(failingLexicalRepository{err: lexicalErr})

	_, err := uc.exerciseWords(context.Background(), uuid.New(), false)
	if !errors.Is(err, lexicalErr) {
		t.Fatalf("expected lexical fallback error, got %v", err)
	}
}
