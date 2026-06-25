package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/domain/exercise"
	"github.com/k1raz/dictionary-tg/internal/domain/grammar"
	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
	"github.com/k1raz/dictionary-tg/internal/domain/review"
	"github.com/k1raz/dictionary-tg/internal/domain/text_chunk"
	"github.com/k1raz/dictionary-tg/internal/domain/user_mistake"
	"github.com/k1raz/dictionary-tg/internal/domain/word_entry"
)

type WordRepository interface {
	Save(ctx context.Context, word word_entry.WordEntry) error
	GetByID(ctx context.Context, id uuid.UUID) (*word_entry.WordEntry, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]word_entry.WordEntry, error)
	OldestAndNewestByUser(ctx context.Context, userID uuid.UUID) (*word_entry.WordEntry, *word_entry.WordEntry, error)
}

type LexicalItemRepository interface {
	Save(ctx context.Context, item lexical.LexicalItem) error
	GetByID(ctx context.Context, id uuid.UUID) (*lexical.LexicalItem, error)
	GetByText(ctx context.Context, text string) (*lexical.LexicalItem, error)
	OldestAndNewest(ctx context.Context) (*lexical.LexicalItem, *lexical.LexicalItem, error)
}

type MistakeRepository interface {
	Save(ctx context.Context, mistake user_mistake.UserMistake) error
	GetByID(ctx context.Context, id uuid.UUID) (*user_mistake.UserMistake, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]user_mistake.UserMistake, error)
}

type TextChunkRepository interface {
	Save(ctx context.Context, chunk text_chunk.TextChunk) error
	SaveMany(ctx context.Context, chunks []text_chunk.TextChunk) error
	GetByID(ctx context.Context, id uuid.UUID) (*text_chunk.TextChunk, error)
	ListBySource(ctx context.Context, sourceID uuid.UUID) ([]text_chunk.TextChunk, error)
}

type ContentSourceRepository interface {
	Save(ctx context.Context, source text_chunk.ContentSource) error
	GetByID(ctx context.Context, id uuid.UUID) (*text_chunk.ContentSource, error)
}

type ExerciseRepository interface {
	Save(ctx context.Context, exercise exercise.Exercise) error
	GetByID(ctx context.Context, id uuid.UUID) (*exercise.Exercise, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]exercise.Exercise, error)
}

type GrammarRepository interface {
	Save(ctx context.Context, concept grammar.GrammarConcept) error
	GetByID(ctx context.Context, id uuid.UUID) (*grammar.GrammarConcept, error)
}

type ReviewRepository interface {
	Save(ctx context.Context, item review.ReviewItem) error
	GetDue(ctx context.Context, userID uuid.UUID, limit int) ([]review.ReviewItem, error)
}

type DueReviewReminder struct {
	UserID         uuid.UUID
	TelegramUserID int64
	DueCount       int
}

type ReviewReminderRepository interface {
	ListDueReminderUsers(ctx context.Context, limit int) ([]DueReviewReminder, error)
	MarkDueRemindersSent(ctx context.Context, userID uuid.UUID, sentAt time.Time) error
}
