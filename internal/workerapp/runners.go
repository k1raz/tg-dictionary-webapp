package workerapp

import (
	"context"
	"errors"
	"log/slog"

	"github.com/k1raz/dictionary-tg/internal/infra/openai"
	"github.com/k1raz/dictionary-tg/internal/infra/postgres"
	redisqueue "github.com/k1raz/dictionary-tg/internal/infra/redis"
	"github.com/k1raz/dictionary-tg/internal/worker"
)

func RunCombined(ctx context.Context, logger *slog.Logger, cfg Config) error {
	pool, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := postgres.Migrate(ctx, pool, cfg.EmbeddingDimensions); err != nil {
		return err
	}

	embedder := openai.NewEmbeddingService(cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, cfg.EmbeddingModel, cfg.EmbeddingDimensions)
	enricher := openai.NewWordEnricher(cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, cfg.ChatModel)
	vector := postgres.NewVectorIndex(pool, embedder.Model(), embedder.Dimensions())
	source := postgres.NewReindexSource(pool)
	lexicalItems := postgres.NewLexicalItemRepository(pool)
	words := postgres.NewWordRepository(pool)
	redisClient := redisqueue.NewClient(cfg.RedisAddr)
	defer func() { _ = redisClient.Close() }()
	enrichmentQueue := redisqueue.NewWordEnrichmentQueue(redisClient, cfg.WordEnrichmentStream, cfg.WordEnrichmentGroup)

	reindexer := worker.NewReindexer(source, lexicalItems, embedder, vector, logger, embedder.Model(), cfg.ReindexLimit, cfg.EmbeddingBatchSize)
	enrichmentWorker := worker.NewWordEnrichmentWorker(enrichmentQueue, words, lexicalItems, enricher, embedder, vector, logger)
	translationWorker := newTranslationWorker(logger, cfg, lexicalItems, cfg.TranslationEnabled)
	translationController := worker.NewTranslationWorkerController(translationWorker, logger)
	if cfg.TranslationEnabled {
		if err := translationController.Start(ctx); err != nil {
			return err
		}
	}
	controlServer := worker.NewControlServer(cfg.WorkerControlAddr, translationController, logger)

	errCh := make(chan error, 3)
	go func() { errCh <- reindexer.RunLoop(ctx, cfg.ReindexInterval) }()
	go func() { errCh <- enrichmentWorker.Run(ctx, cfg.WorkerConsumer) }()
	go func() { errCh <- controlServer.Run(ctx) }()

	return ignoreContextCanceled(<-errCh)
}

func RunReindexWorker(ctx context.Context, logger *slog.Logger, cfg Config) error {
	pool, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := postgres.Migrate(ctx, pool, cfg.EmbeddingDimensions); err != nil {
		return err
	}

	embedder := openai.NewEmbeddingService(cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, cfg.EmbeddingModel, cfg.EmbeddingDimensions)
	vector := postgres.NewVectorIndex(pool, embedder.Model(), embedder.Dimensions())
	source := postgres.NewReindexSource(pool)
	lexicalItems := postgres.NewLexicalItemRepository(pool)
	reindexer := worker.NewReindexer(source, lexicalItems, embedder, vector, logger, embedder.Model(), cfg.ReindexLimit, cfg.EmbeddingBatchSize)

	return ignoreContextCanceled(reindexer.RunLoop(ctx, cfg.ReindexInterval))
}

func RunEnrichmentWorker(ctx context.Context, logger *slog.Logger, cfg Config) error {
	pool, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := postgres.Migrate(ctx, pool, cfg.EmbeddingDimensions); err != nil {
		return err
	}

	embedder := openai.NewEmbeddingService(cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, cfg.EmbeddingModel, cfg.EmbeddingDimensions)
	enricher := openai.NewWordEnricher(cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, cfg.ChatModel)
	vector := postgres.NewVectorIndex(pool, embedder.Model(), embedder.Dimensions())
	lexicalItems := postgres.NewLexicalItemRepository(pool)
	words := postgres.NewWordRepository(pool)
	redisClient := redisqueue.NewClient(cfg.RedisAddr)
	defer func() { _ = redisClient.Close() }()
	enrichmentQueue := redisqueue.NewWordEnrichmentQueue(redisClient, cfg.WordEnrichmentStream, cfg.WordEnrichmentGroup)
	enrichmentWorker := worker.NewWordEnrichmentWorker(enrichmentQueue, words, lexicalItems, enricher, embedder, vector, logger)

	return ignoreContextCanceled(enrichmentWorker.Run(ctx, cfg.WorkerConsumer))
}

func RunTranslationWorker(ctx context.Context, logger *slog.Logger, cfg Config) error {
	pool, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := postgres.Migrate(ctx, pool, cfg.EmbeddingDimensions); err != nil {
		return err
	}

	lexicalItems := postgres.NewLexicalItemRepository(pool)
	translationWorker := newTranslationWorker(logger, cfg, lexicalItems, true)
	return ignoreContextCanceled(translationWorker.RunActive(ctx))
}

func newTranslationWorker(logger *slog.Logger, cfg Config, lexicalItems *postgres.LexicalItemRepository, enabled bool) *worker.LexicalTranslationWorker {
	translator := openai.NewTranslator(cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, cfg.TranslationModel)
	return worker.NewLexicalTranslationWorker(lexicalItems, translator, logger, worker.LexicalTranslationWorkerConfig{
		Enabled:      enabled,
		WorkerCount:  cfg.TranslationWorkers,
		BatchSize:    cfg.TranslationBatchSize,
		PollInterval: cfg.TranslationInterval,
		SourceLang:   cfg.TranslationSourceLang,
		TargetLang:   cfg.TranslationTargetLang,
	})
}

func ignoreContextCanceled(err error) error {
	if err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}
