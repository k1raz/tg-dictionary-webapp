package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/k1raz/dictionary-tg/internal/app/commands"
	"github.com/k1raz/dictionary-tg/internal/apperrors"
	"github.com/k1raz/dictionary-tg/internal/infra/openai"
	"github.com/k1raz/dictionary-tg/internal/infra/postgres"
	redisqueue "github.com/k1raz/dictionary-tg/internal/infra/redis"
	"github.com/k1raz/dictionary-tg/internal/infra/telegram"
)

type config struct {
	TelegramToken        string
	DatabaseURL          string
	OpenAIBaseURL        string
	OpenAIAPIKey         string
	EmbeddingModel       string
	EmbeddingDimensions  int
	ChatModel            string
	FastModel            string
	RedisAddr            string
	WordEnrichmentStream string
	WordEnrichmentGroup  string
	ReminderInterval     time.Duration
	ReminderBatchSize    int
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("bot stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	_ = godotenv.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	config, err := loadConfig()
	if err != nil {
		return err
	}

	pool, err := postgres.Connect(ctx, config.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := postgres.Migrate(ctx, pool, config.EmbeddingDimensions); err != nil {
		return err
	}

	embedder := openai.NewEmbeddingService(
		config.OpenAIBaseURL,
		config.OpenAIAPIKey,
		config.EmbeddingModel,
		config.EmbeddingDimensions,
	)
	checker := openai.NewExerciseChecker(config.OpenAIBaseURL, config.OpenAIAPIKey, config.ChatModel)
	translator := openai.NewTranslator(config.OpenAIBaseURL, config.OpenAIAPIKey, config.FastModel)
	wordEnricher := openai.NewWordEnricher(config.OpenAIBaseURL, config.OpenAIAPIKey, config.ChatModel)
	similarityJudge := openai.NewSimilarityJudge(config.OpenAIBaseURL, config.OpenAIAPIKey, config.FastModel)
	redisClient := redisqueue.NewClient(config.RedisAddr)
	defer redisClient.Close()
	enrichmentQueue := redisqueue.NewWordEnrichmentQueue(redisClient, config.WordEnrichmentStream, config.WordEnrichmentGroup)
	if err := enrichmentQueue.EnsureGroup(ctx); err != nil {
		return err
	}

	users := postgres.NewUserRepository(pool)
	words := postgres.NewWordRepository(pool)
	lexicalItems := postgres.NewLexicalItemRepository(pool)
	textChunks := postgres.NewTextChunkRepository(pool)
	exercises := postgres.NewExerciseRepository(pool)
	reviews := postgres.NewReviewRepository(pool)
	vector := postgres.NewVectorIndex(pool, embedder.Model(), embedder.Dimensions())

	addWord := commands.NewAddWordUseCase(words, embedder, vector).
		WithWordEnricher(wordEnricher).
		WithLexicalItems(lexicalItems).
		WithEnrichmentQueue(enrichmentQueue).
		WithSimilarityJudge(similarityJudge)
	searchWords := commands.NewSearchWordsUseCase(words, embedder, vector).WithLexicalItems(lexicalItems)
	upsertLexicalItem := commands.NewUpsertLexicalItemUseCase(lexicalItems, wordEnricher, embedder, vector)
	generateExercise := commands.NewGenerateExerciseUseCase(exercises, words, nil)
	generateSentenceExercise := commands.NewGenerateSentenceExerciseUseCase(exercises, words).
		WithTextChunks(textChunks).
		WithLexicalItems(lexicalItems).
		WithTranslator(translator)
	reviewWord := commands.NewReviewWordUseCase(reviews)

	bot, err := telegram.NewBot(config.TelegramToken, users, words, addWord, searchWords, generateExercise, generateSentenceExercise, reviewWord, upsertLexicalItem, lexicalItems, embedder, checker, translator, logger)
	if err != nil {
		return err
	}
	bot.WithReviewReminders(reviews, telegram.ReviewReminderConfig{
		Interval:  config.ReminderInterval,
		BatchSize: config.ReminderBatchSize,
	})

	if err := bot.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

func loadConfig() (config, error) {
	dimensions, err := envInt("EMBEDDING_DIMENSIONS", openai.DefaultEmbeddingDimensions)
	if err != nil {
		return config{}, err
	}
	reminderInterval, err := envDuration("TELEGRAM_REVIEW_REMINDER_INTERVAL", 10*time.Minute)
	if err != nil {
		return config{}, err
	}
	reminderBatchSize, err := envInt("TELEGRAM_REVIEW_REMINDER_BATCH_SIZE", 100)
	if err != nil {
		return config{}, err
	}

	cfg := config{
		TelegramToken:        os.Getenv("TELEGRAM_BOT_TOKEN"),
		DatabaseURL:          os.Getenv("DATABASE_URL"),
		OpenAIBaseURL:        envString("OPENAI_BASE_URL", openai.DefaultBaseURL),
		OpenAIAPIKey:         os.Getenv("OPENAI_API_KEY"),
		EmbeddingModel:       envString("OPENAI_EMBEDDING_MODEL", envString("EMBEDDING_MODEL", openai.DefaultEmbeddingModel)),
		EmbeddingDimensions:  dimensions,
		ChatModel:            envString("OPENAI_CHAT_MODEL", openai.DefaultChatModel),
		FastModel:            envString("OPENAI_FAST_MODEL", openai.DefaultFastModel),
		RedisAddr:            envString("REDIS_ADDR", "localhost:6379"),
		WordEnrichmentStream: envString("WORD_ENRICHMENT_STREAM", redisqueue.DefaultWordEnrichmentStream),
		WordEnrichmentGroup:  envString("WORD_ENRICHMENT_GROUP", redisqueue.DefaultWordEnrichmentGroup),
		ReminderInterval:     reminderInterval,
		ReminderBatchSize:    reminderBatchSize,
	}

	if cfg.TelegramToken == "" {
		return config{}, apperrors.ErrTelegramTokenRequired
	}
	if cfg.DatabaseURL == "" {
		return config{}, apperrors.ErrDatabaseURLRequired
	}
	if cfg.OpenAIAPIKey == "" {
		return config{}, apperrors.ErrOpenAIAPIKeyRequired
	}
	return cfg, nil
}

func envString(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func envInt(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}
	return parsed, nil
}

func envDuration(key string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, err
	}
	return parsed, nil
}
