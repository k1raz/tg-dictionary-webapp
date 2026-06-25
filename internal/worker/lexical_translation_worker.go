package worker

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
	"github.com/k1raz/dictionary-tg/internal/infra/postgres"
)

type untranslatedLexicalRepository interface {
	ListUntranslatedShard(ctx context.Context, limit, shardIndex, shardCount int) ([]lexical.LexicalItem, error)
	GetByID(ctx context.Context, id uuid.UUID) (*lexical.LexicalItem, error)
	Save(ctx context.Context, item lexical.LexicalItem) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type lexicalTranslationOutboxRepository interface {
	ListDueTranslationOutbox(ctx context.Context, limit int) ([]postgres.LexicalTranslationOutboxItem, error)
	MarkTranslationOutboxDone(ctx context.Context, id uuid.UUID) error
	MarkTranslationOutboxFailed(ctx context.Context, id uuid.UUID, errText string, nextAttempt time.Time) error
}

type textTranslator interface {
	TranslateText(ctx context.Context, text, sourceLang, targetLang string) (string, error)
}

type LexicalTranslationWorkerConfig struct {
	Enabled      bool
	WorkerCount  int
	BatchSize    int
	PollInterval time.Duration
	SourceLang   string
	TargetLang   string
}

type LexicalTranslationWorker struct {
	repo       untranslatedLexicalRepository
	translator textTranslator
	logger     *slog.Logger
	config     LexicalTranslationWorkerConfig
	counters   lexicalTranslationCounters
}

func NewLexicalTranslationWorker(repo untranslatedLexicalRepository, translator textTranslator, logger *slog.Logger, config LexicalTranslationWorkerConfig) *LexicalTranslationWorker {
	if logger == nil {
		logger = slog.Default()
	}
	if config.WorkerCount <= 0 {
		config.WorkerCount = 4
	}
	if config.BatchSize <= 0 {
		config.BatchSize = 50
	}
	if config.PollInterval <= 0 {
		config.PollInterval = time.Minute
	}
	if strings.TrimSpace(config.SourceLang) == "" {
		config.SourceLang = "en"
	}
	if strings.TrimSpace(config.TargetLang) == "" {
		config.TargetLang = "ru"
	}
	return &LexicalTranslationWorker{
		repo:       repo,
		translator: translator,
		logger:     logger,
		config:     config,
	}
}

func (w *LexicalTranslationWorker) Run(ctx context.Context) error {
	if !w.config.Enabled {
		<-ctx.Done()
		return ctx.Err()
	}
	return w.RunActive(ctx)
}

func (w *LexicalTranslationWorker) RunActive(ctx context.Context) error {
	errCh := make(chan error, w.config.WorkerCount+1)
	var wg sync.WaitGroup
	for shard := 0; shard < w.config.WorkerCount; shard++ {
		wg.Add(1)
		go func(shard int) {
			defer wg.Done()
			errCh <- w.runShard(ctx, shard)
		}(shard)
	}
	if _, ok := w.repo.(lexicalTranslationOutboxRepository); ok {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errCh <- w.runOutboxLoop(ctx)
		}()
	}

	go func() {
		wg.Wait()
		close(errCh)
	}()

	for err := range errCh {
		if err != nil && !errors.Is(err, context.Canceled) {
			return err
		}
	}
	return ctx.Err()
}

func (w *LexicalTranslationWorker) Config() LexicalTranslationWorkerConfig {
	return w.config
}

func (w *LexicalTranslationWorker) Stats() LexicalTranslationWorkerStats {
	return LexicalTranslationWorkerStats{
		Batches:         w.counters.batches.Load(),
		Translated:      w.counters.translated.Load(),
		Skipped:         w.counters.skipped.Load(),
		OutboxProcessed: w.counters.outboxProcessed.Load(),
		OutboxFailed:    w.counters.outboxFailed.Load(),
		Errors:          w.counters.errors.Load(),
	}
}

type LexicalTranslationWorkerStats struct {
	Batches         uint64 `json:"batches"`
	Translated      uint64 `json:"translated"`
	Skipped         uint64 `json:"skipped"`
	OutboxProcessed uint64 `json:"outbox_processed"`
	OutboxFailed    uint64 `json:"outbox_failed"`
	Errors          uint64 `json:"errors"`
}

type lexicalTranslationCounters struct {
	batches         atomic.Uint64
	translated      atomic.Uint64
	skipped         atomic.Uint64
	outboxProcessed atomic.Uint64
	outboxFailed    atomic.Uint64
	errors          atomic.Uint64
}

func (w *LexicalTranslationWorker) runOutboxLoop(ctx context.Context) error {
	repo, ok := w.repo.(lexicalTranslationOutboxRepository)
	if !ok {
		<-ctx.Done()
		return ctx.Err()
	}

	logger := w.logger.With("queue", "lexical_translation_outbox")
	logger.Info("lexical translation outbox worker started")

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		processed, err := w.processOutboxOnce(ctx, repo, &logger)
		if err != nil {
			w.counters.errors.Add(1)
			logger.Error("process lexical translation outbox", "error", err)
		}

		interval := time.Hour
		if processed > 0 {
			interval = time.Minute
		}
		if err := sleepContext(ctx, interval); err != nil {
			return err
		}
	}
}

func (w *LexicalTranslationWorker) processOutboxOnce(
	ctx context.Context,
	repo lexicalTranslationOutboxRepository,
	logger **slog.Logger,
) (int, error) {
	items, err := repo.ListDueTranslationOutbox(ctx, w.config.BatchSize)
	if err != nil {
		return 0, err
	}
	if len(items) == 0 {
		return 0, nil
	}

	processed := 0
	for _, outboxItem := range items {
		text := strings.TrimSpace(outboxItem.Text)
		if text == "" {
			if err := repo.MarkTranslationOutboxFailed(ctx, outboxItem.ID, "empty outbox text", nextOutboxAttempt(outboxItem.Attempts)); err != nil {
				return processed, err
			}
			w.counters.outboxFailed.Add(1)
			continue
		}

		translation, err := w.translator.TranslateText(ctx, text, w.config.SourceLang, w.config.TargetLang)
		if err != nil {
			if markErr := repo.MarkTranslationOutboxFailed(ctx, outboxItem.ID, err.Error(), nextOutboxAttempt(outboxItem.Attempts)); markErr != nil {
				return processed, markErr
			}
			w.counters.outboxFailed.Add(1)
			return processed, err
		}

		translation = strings.TrimSpace(translation)
		if translation == "" || strings.EqualFold(translation, text) {
			if outboxItem.InvalidRequested {
				if err := w.repo.Delete(ctx, outboxItem.LexicalItemID); err != nil {
					return processed, err
				}
				processed++
				(*logger).Info("invalid lexical item deleted after failed translation", "item_id", outboxItem.LexicalItemID, "text", text)
				continue
			}
			if err := repo.MarkTranslationOutboxFailed(ctx, outboxItem.ID, "empty or identical machine translation", nextOutboxAttempt(outboxItem.Attempts)); err != nil {
				return processed, err
			}
			w.counters.outboxFailed.Add(1)
			continue
		}

		item, err := w.repo.GetByID(ctx, outboxItem.LexicalItemID)
		if err != nil {
			if markErr := repo.MarkTranslationOutboxFailed(ctx, outboxItem.ID, err.Error(), nextOutboxAttempt(outboxItem.Attempts)); markErr != nil {
				return processed, markErr
			}
			w.counters.outboxFailed.Add(1)
			continue
		}
		item.Translation = translation
		if err := w.repo.Save(ctx, *item); err != nil {
			return processed, err
		}
		if err := repo.MarkTranslationOutboxDone(ctx, outboxItem.ID); err != nil {
			return processed, err
		}

		processed++
		w.counters.outboxProcessed.Add(1)
		(*logger).Info("lexical translation outbox item completed", "item_id", item.ID, "text", item.Text, "translation", translation)
	}
	(*logger).Info("lexical translation outbox batch completed", "items", len(items), "processed", processed)
	return processed, nil
}

func nextOutboxAttempt(attempts int) time.Time {
	delay := time.Hour
	if attempts > 0 {
		delay = time.Duration(1<<min(attempts, 4)) * time.Hour
	}
	if delay > 24*time.Hour {
		delay = 24 * time.Hour
	}
	return time.Now().UTC().Add(delay)
}

func (w *LexicalTranslationWorker) runShard(ctx context.Context, shard int) error {
	logger := w.logger.With("shard", shard, "shards", w.config.WorkerCount)
	logger.Info("lexical translation worker started")

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		translated, err := w.translateBatch(ctx, shard, &logger)
		if err != nil {
			w.counters.errors.Add(1)
			logger.Error("translate lexical batch", "error", err)
		}
		if translated == 0 {
			if err := sleepContext(ctx, w.config.PollInterval); err != nil {
				return err
			}
		}
	}
}

func (w *LexicalTranslationWorker) translateBatch(ctx context.Context, shard int, logger **slog.Logger) (int, error) {
	items, err := w.repo.ListUntranslatedShard(ctx, w.config.BatchSize, shard, w.config.WorkerCount)
	if err != nil {
		return 0, err
	}
	if len(items) == 0 {
		return 0, nil
	}
	w.counters.batches.Add(1)

	translated := 0
	skipped := 0
	for _, item := range items {
		text := strings.TrimSpace(item.Text)
		if text == "" || strings.TrimSpace(item.Translation) != "" {
			skipped++
			w.counters.skipped.Add(1)
			continue
		}

		translation, err := w.translator.TranslateText(ctx, text, w.config.SourceLang, w.config.TargetLang)
		if err != nil {
			return translated, err
		}

		translation = strings.TrimSpace(translation)
		if translation == "" || strings.EqualFold(translation, text) {
			skipped++
			w.counters.skipped.Add(1)
			(*logger).Debug("lexical item translation skipped", "item_id", item.ID, "text", item.Text, "translation", translation)
			continue
		}

		item.Translation = translation
		if err := w.repo.Save(ctx, item); err != nil {
			return translated, err
		}
		translated++
		w.counters.translated.Add(1)
		(*logger).Info("lexical item translated", "item_id", item.ID, "text", item.Text, "translation", item.Translation)
	}
	(*logger).Info("lexical translation batch completed", "items", len(items), "translated", translated, "skipped", skipped)
	return translated, nil
}

func sleepContext(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
