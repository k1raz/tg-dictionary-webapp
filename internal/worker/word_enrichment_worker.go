package worker

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/app/services"
	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
	"github.com/k1raz/dictionary-tg/internal/domain/word_entry"
	redisqueue "github.com/k1raz/dictionary-tg/internal/infra/redis"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

type WordEnrichmentWorker struct {
	queue    *redisqueue.WordEnrichmentQueue
	words    ports.WordRepository
	lexical  ports.LexicalItemRepository
	enricher ports.WordEnricher
	embedder ports.EmbeddingService
	vector   ports.VectorIndex
	logger   *slog.Logger
}

func NewWordEnrichmentWorker(
	queue *redisqueue.WordEnrichmentQueue,
	words ports.WordRepository,
	lexical ports.LexicalItemRepository,
	enricher ports.WordEnricher,
	embedder ports.EmbeddingService,
	vector ports.VectorIndex,
	logger *slog.Logger,
) *WordEnrichmentWorker {
	if logger == nil {
		logger = slog.Default()
	}
	return &WordEnrichmentWorker{
		queue:    queue,
		words:    words,
		lexical:  lexical,
		enricher: enricher,
		embedder: embedder,
		vector:   vector,
		logger:   logger,
	}
}

func (w *WordEnrichmentWorker) Run(ctx context.Context, consumer string) error {
	if err := w.queue.EnsureGroup(ctx); err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		messages, err := w.queue.Read(ctx, consumer, 10, 5*time.Second)
		if err != nil {
			w.logger.Error("read word enrichment jobs", "error", err)
			continue
		}
		for _, message := range messages {
			if err := w.process(ctx, message.Job.WordID); err != nil {
				w.logger.Error("process word enrichment job", "word_id", message.Job.WordID, "error", err)
				continue
			}
			if err := w.queue.Ack(ctx, message.ID); err != nil {
				w.logger.Error("ack word enrichment job", "message_id", message.ID, "error", err)
			}
		}
	}
}

func (w *WordEnrichmentWorker) process(ctx context.Context, wordID uuid.UUID) error {
	word, err := w.words.GetByID(ctx, wordID)
	if err != nil {
		return err
	}
	if !needsWordEnrichment(*word) {
		return nil
	}

	enriched, err := w.enricher.EnrichWord(ctx, ports.WordEnrichmentInput{
		Word:        word.Word,
		Translation: word.Translation,
		Explanation: word.Explanation,
		Example:     word.Example,
		UserNote:    word.UserNote,
		Level:       word.Level,
		Topic:       word.Topic,
	})
	if err != nil {
		return err
	}

	if strings.TrimSpace(word.Translation) == "" {
		word.Translation = cleanEnrichedValue(enriched.Translation)
	}
	if strings.TrimSpace(word.Explanation) == "" {
		word.Explanation = cleanEnrichedValue(enriched.Explanation)
	}
	if strings.TrimSpace(word.Example) == "" {
		word.Example = cleanEnrichedValue(enriched.Example)
	}
	if strings.TrimSpace(word.Level) == "" {
		word.Level = cleanEnrichedValue(enriched.Level)
	}
	if strings.TrimSpace(word.Topic) == "" {
		word.Topic = cleanEnrichedValue(enriched.Topic)
	}
	word.UpdatedAt = time.Now().UTC()

	if err := w.words.Save(ctx, *word); err != nil {
		return err
	}
	if err := w.upsertWordEmbedding(ctx, *word); err != nil {
		return err
	}
	if err := w.upsertLexical(ctx, *word); err != nil {
		return err
	}

	w.logger.Info("word enriched", "word_id", word.ID, "word", word.Word)
	return nil
}

func (w *WordEnrichmentWorker) upsertWordEmbedding(ctx context.Context, word word_entry.WordEntry) error {
	embeddingText := services.BuildWordEmbeddingText(word)
	vector, err := w.embedder.EmbedText(ctx, embeddingText)
	if err != nil {
		return err
	}
	userID := word.UserID
	return w.vector.Upsert(ctx, ports.VectorDocument{
		ID:         uuid.New(),
		EntityID:   word.ID,
		EntityType: services.EntityTypeWordEntry,
		UserID:     &userID,
		Text:       embeddingText,
		Vector:     vector,
		Metadata:   wordMetadata(word.Word, word.Translation, word.Explanation, word.Example, word.UserNote, word.Level, word.Topic),
	})
}

func (w *WordEnrichmentWorker) upsertLexical(ctx context.Context, word word_entry.WordEntry) error {
	item := lexical.New(
		word.Word,
		word.Translation,
		word.Explanation,
		word.Example,
		word.Level,
		word.Topic,
		nil,
	)
	if repoWithReturn, ok := w.lexical.(lexicalSaveAndGetter); ok {
		saved, err := repoWithReturn.SaveAndGet(ctx, item)
		if err != nil {
			return err
		}
		item = *saved
	} else {
		if err := w.lexical.Save(ctx, item); err != nil {
			return err
		}
		if existing, err := w.lexical.GetByText(ctx, item.Text); err == nil {
			item = *existing
		}
	}

	embeddingText := services.BuildLexicalItemEmbeddingText(item)
	vector, err := w.embedder.EmbedText(ctx, embeddingText)
	if err != nil {
		return err
	}
	return w.vector.Upsert(ctx, ports.VectorDocument{
		ID:         uuid.New(),
		EntityID:   item.ID,
		EntityType: services.EntityTypeLexicalItem,
		Text:       embeddingText,
		Vector:     vector,
		Metadata:   lexicalMetadata(item.Text, item.Translation, item.Explanation, item.Example, item.Level, item.Topic),
	})
}

func needsWordEnrichment(word word_entry.WordEntry) bool {
	return strings.TrimSpace(word.Translation) == "" ||
		strings.TrimSpace(word.Explanation) == "" ||
		strings.TrimSpace(word.Example) == "" ||
		strings.TrimSpace(word.Level) == "" ||
		strings.TrimSpace(word.Topic) == ""
}

func cleanEnrichedValue(value string) string {
	value = strings.TrimSpace(value)
	lower := strings.ToLower(value)
	invalid := []string{
		"explain the meaning",
		"corrected english sentence",
		"short feedback",
		"russian translation",
	}
	for _, marker := range invalid {
		if strings.Contains(lower, marker) {
			return ""
		}
	}
	return value
}
