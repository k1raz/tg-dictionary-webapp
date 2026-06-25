package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/k1raz/dictionary-tg/internal/app/commands"
	"github.com/k1raz/dictionary-tg/internal/apperrors"
	"github.com/k1raz/dictionary-tg/internal/httpapi"
	"github.com/k1raz/dictionary-tg/internal/infra/openai"
	"github.com/k1raz/dictionary-tg/internal/infra/postgres"
	redisqueue "github.com/k1raz/dictionary-tg/internal/infra/redis"
)

type config struct {
	Addr                  string
	DefaultTelegramUserID int64
	DatabaseURL           string
	OpenAIBaseURL         string
	OpenAIAPIKey          string
	EmbeddingModel        string
	EmbeddingDimensions   int
	ChatModel             string
	FastModel             string
	RedisAddr             string
	WordEnrichmentStream  string
	WordEnrichmentGroup   string
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	_ = godotenv.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	pool, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := postgres.Migrate(ctx, pool, cfg.EmbeddingDimensions); err != nil {
		return err
	}

	embedder := openai.NewEmbeddingService(cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, cfg.EmbeddingModel, cfg.EmbeddingDimensions)
	checker := openai.NewExerciseChecker(cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, cfg.ChatModel)
	wordEnricher := openai.NewWordEnricher(cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, cfg.ChatModel)
	similarityJudge := openai.NewSimilarityJudge(cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, cfg.FastModel)
	redisClient := redisqueue.NewClient(cfg.RedisAddr)
	defer redisClient.Close()
	enrichmentQueue := redisqueue.NewWordEnrichmentQueue(redisClient, cfg.WordEnrichmentStream, cfg.WordEnrichmentGroup)
	if err := enrichmentQueue.EnsureGroup(ctx); err != nil {
		return err
	}

	users := postgres.NewUserRepository(pool)
	words := postgres.NewWordRepository(pool)
	lexicalItems := postgres.NewLexicalItemRepository(pool)
	exercises := postgres.NewExerciseRepository(pool)
	answerResults := postgres.NewExerciseAnswerRepository(pool)
	examResults := postgres.NewExamResultRepository(pool)
	reviews := postgres.NewReviewRepository(pool)
	vector := postgres.NewVectorIndex(pool, embedder.Model(), embedder.Dimensions())

	addWord := commands.NewAddWordUseCase(words, embedder, vector).
		WithWordEnricher(wordEnricher).
		WithLexicalItems(lexicalItems).
		WithEnrichmentQueue(enrichmentQueue).
		WithSimilarityJudge(similarityJudge)
	searchWords := commands.NewSearchWordsUseCase(words, embedder, vector).WithLexicalItems(lexicalItems)
	reviewWord := commands.NewReviewWordUseCase(reviews)

	server := httpapi.NewServer(users, words, lexicalItems, exercises, answerResults, examResults, reviews, vector, addWord, searchWords, reviewWord, httpapi.Config{
		DefaultTelegramUserID: cfg.DefaultTelegramUserID,
		Checker:               checker,
		Logger:                logger,
	})
	return httpapi.Run(ctx, cfg.Addr, server.Handler(), logger)
}

func loadConfig() (config, error) {
	dimensions, err := envInt("EMBEDDING_DIMENSIONS", openai.DefaultEmbeddingDimensions)
	if err != nil {
		return config{}, err
	}
	defaultTelegramUserID, err := envInt64("API_DEFAULT_TELEGRAM_USER_ID", 1)
	if err != nil {
		return config{}, err
	}

	cfg := config{
		Addr:                  envString("API_ADDR", "127.0.0.1:8080"),
		DefaultTelegramUserID: defaultTelegramUserID,
		DatabaseURL:           os.Getenv("DATABASE_URL"),
		OpenAIBaseURL:         envString("OPENAI_BASE_URL", openai.DefaultBaseURL),
		OpenAIAPIKey:          os.Getenv("OPENAI_API_KEY"),
		EmbeddingModel:        envString("OPENAI_EMBEDDING_MODEL", envString("EMBEDDING_MODEL", openai.DefaultEmbeddingModel)),
		EmbeddingDimensions:   dimensions,
		ChatModel:             envString("OPENAI_CHAT_MODEL", openai.DefaultChatModel),
		FastModel:             envString("OPENAI_FAST_MODEL", openai.DefaultFastModel),
		RedisAddr:             envString("REDIS_ADDR", "localhost:6379"),
		WordEnrichmentStream:  envString("WORD_ENRICHMENT_STREAM", redisqueue.DefaultWordEnrichmentStream),
		WordEnrichmentGroup:   envString("WORD_ENRICHMENT_GROUP", redisqueue.DefaultWordEnrichmentGroup),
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
	return strconv.Atoi(value)
}

func envInt64(key string, fallback int64) (int64, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	return strconv.ParseInt(value, 10, 64)
}
