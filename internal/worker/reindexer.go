package worker

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/app/services"
	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
	"github.com/k1raz/dictionary-tg/internal/infra/postgres"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

type vectorUpsertMany interface {
	UpsertMany(ctx context.Context, docs []ports.VectorDocument) error
}

type lexicalSaveAndGetter interface {
	SaveAndGet(ctx context.Context, item lexical.LexicalItem) (*lexical.LexicalItem, error)
}

type Reindexer struct {
	source    *postgres.ReindexSource
	lexical   ports.LexicalItemRepository
	embedder  ports.EmbeddingService
	vector    ports.VectorIndex
	logger    *slog.Logger
	model     string
	limit     int
	batchSize int
}

func NewReindexer(source *postgres.ReindexSource, lexical ports.LexicalItemRepository, embedder ports.EmbeddingService, vector ports.VectorIndex, logger *slog.Logger, model string, limit int, batchSize int) *Reindexer {
	if logger == nil {
		logger = slog.Default()
	}
	if limit <= 0 {
		limit = 500
	}
	if batchSize <= 0 {
		batchSize = 64
	}
	return &Reindexer{source: source, lexical: lexical, embedder: embedder, vector: vector, logger: logger, model: model, limit: limit, batchSize: batchSize}
}

func (r *Reindexer) RunLoop(ctx context.Context, interval time.Duration) error {
	if interval <= 0 {
		interval = 10 * time.Minute
	}

	if err := r.ReindexOnce(ctx); err != nil {
		r.logger.Error("initial reindex failed", "error", err)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := r.ReindexOnce(ctx); err != nil {
				r.logger.Error("reindex failed", "error", err)
			}
		}
	}
}

func (r *Reindexer) ReindexOnce(ctx context.Context) error {
	startedAt := time.Now()
	wordCount, err := r.reindexWordEntries(ctx)
	if err != nil {
		return err
	}
	lexicalCount, err := r.reindexLexicalItems(ctx)
	if err != nil {
		return err
	}

	r.logger.Info(
		"reindex completed",
		"word_entries", wordCount,
		"lexical_items", lexicalCount,
		"duration", time.Since(startedAt).String(),
	)
	return nil
}

func (r *Reindexer) reindexWordEntries(ctx context.Context) (int, error) {
	words, err := r.source.ListWordEntriesNeedingEmbedding(ctx, r.model, r.limit)
	if err != nil {
		return 0, err
	}
	if len(words) == 0 {
		return 0, nil
	}

	for _, word := range words {
		if r.lexical != nil {
			item := lexical.New(word.Word, word.Translation, word.Explanation, word.Example, word.Level, word.Topic, nil)
			if err := saveLexicalForReindex(ctx, r.lexical, item); err != nil {
				return 0, err
			}
		}
	}

	for start := 0; start < len(words); start += r.batchSize {
		end := min(start+r.batchSize, len(words))
		batch := words[start:end]

		texts := make([]string, 0, len(batch))
		for _, word := range batch {
			texts = append(texts, services.BuildWordEmbeddingText(word))
		}
		vectors, err := r.embedder.EmbedTexts(ctx, texts)
		if err != nil {
			return 0, err
		}

		docs := make([]ports.VectorDocument, 0, len(batch))
		for idx, word := range batch {
			userID := word.UserID
			docs = append(docs, ports.VectorDocument{
				ID:         uuid.New(),
				EntityID:   word.ID,
				EntityType: services.EntityTypeWordEntry,
				UserID:     &userID,
				Text:       texts[idx],
				Vector:     vectors[idx],
				Metadata:   wordMetadata(word.Word, word.Translation, word.Explanation, word.Example, word.UserNote, word.Level, word.Topic),
			})
		}
		if err := upsertVectorsForReindex(ctx, r.vector, docs); err != nil {
			return 0, err
		}
	}
	return len(words), nil
}

func (r *Reindexer) reindexLexicalItems(ctx context.Context) (int, error) {
	items, err := r.source.ListLexicalItemsNeedingEmbedding(ctx, r.model, r.limit)
	if err != nil {
		return 0, err
	}
	if len(items) == 0 {
		return 0, nil
	}

	for start := 0; start < len(items); start += r.batchSize {
		end := min(start+r.batchSize, len(items))
		batch := items[start:end]

		texts := make([]string, 0, len(batch))
		for _, item := range batch {
			texts = append(texts, services.BuildLexicalItemEmbeddingText(item))
		}
		vectors, err := r.embedder.EmbedTexts(ctx, texts)
		if err != nil {
			return 0, err
		}

		docs := make([]ports.VectorDocument, 0, len(batch))
		for idx, item := range batch {
			docs = append(docs, ports.VectorDocument{
				ID:         uuid.New(),
				EntityID:   item.ID,
				EntityType: services.EntityTypeLexicalItem,
				Text:       texts[idx],
				Vector:     vectors[idx],
				Metadata:   lexicalMetadata(item.Text, item.Translation, item.Explanation, item.Example, item.Level, item.Topic),
			})
		}
		if err := upsertVectorsForReindex(ctx, r.vector, docs); err != nil {
			return 0, err
		}
	}
	return len(items), nil
}

func saveLexicalForReindex(ctx context.Context, repo ports.LexicalItemRepository, item lexical.LexicalItem) error {
	if repoWithReturn, ok := repo.(lexicalSaveAndGetter); ok {
		_, err := repoWithReturn.SaveAndGet(ctx, item)
		return err
	}
	return repo.Save(ctx, item)
}

func upsertVectorsForReindex(ctx context.Context, index ports.VectorIndex, docs []ports.VectorDocument) error {
	if batchIndex, ok := index.(vectorUpsertMany); ok {
		return batchIndex.UpsertMany(ctx, docs)
	}
	for _, doc := range docs {
		if err := index.Upsert(ctx, doc); err != nil {
			return err
		}
	}
	return nil
}

func wordMetadata(word, translation, explanation, example, userNote, level, topic string) map[string]string {
	return map[string]string{
		"word":        word,
		"translation": translation,
		"explanation": explanation,
		"example":     example,
		"user_note":   userNote,
		"level":       level,
		"topic":       topic,
	}
}

func lexicalMetadata(text, translation, explanation, example, level, topic string) map[string]string {
	return map[string]string{
		"text":        text,
		"translation": translation,
		"explanation": explanation,
		"example":     example,
		"level":       level,
		"topic":       topic,
	}
}
