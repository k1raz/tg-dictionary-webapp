package workerapp

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	"github.com/k1raz/dictionary-tg/internal/apperrors"
	"github.com/k1raz/dictionary-tg/internal/infra/openai"
	redisqueue "github.com/k1raz/dictionary-tg/internal/infra/redis"
)

type Config struct {
	DatabaseURL           string
	OpenAIBaseURL         string
	OpenAIAPIKey          string
	EmbeddingModel        string
	EmbeddingDimensions   int
	ChatModel             string
	FastModel             string
	ReindexInterval       time.Duration
	ReindexLimit          int
	EmbeddingBatchSize    int
	RedisAddr             string
	WordEnrichmentStream  string
	WordEnrichmentGroup   string
	WorkerConsumer        string
	WorkerControlAddr     string
	TranslationEnabled    bool
	TranslationModel      string
	TranslationWorkers    int
	TranslationBatchSize  int
	TranslationInterval   time.Duration
	TranslationSourceLang string
	TranslationTargetLang string
}

func LoadConfig() (Config, error) {
	_ = godotenv.Load()

	dimensions, err := envInt("EMBEDDING_DIMENSIONS", openai.DefaultEmbeddingDimensions)
	if err != nil {
		return Config{}, err
	}
	limit, err := envInt("REINDEX_LIMIT", 500)
	if err != nil {
		return Config{}, err
	}
	batchSize, err := envInt("EMBEDDING_BATCH_SIZE", 64)
	if err != nil {
		return Config{}, err
	}
	interval, err := envDuration("REINDEX_INTERVAL", 10*time.Minute)
	if err != nil {
		return Config{}, err
	}
	translationWorkers, err := envInt("TRANSLATION_WORKERS", 4)
	if err != nil {
		return Config{}, err
	}
	translationBatchSize, err := envInt("TRANSLATION_BATCH_SIZE", 50)
	if err != nil {
		return Config{}, err
	}
	translationInterval, err := envDuration("TRANSLATION_POLL_INTERVAL", time.Minute)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		DatabaseURL:           os.Getenv("DATABASE_URL"),
		OpenAIBaseURL:         envString("OPENAI_BASE_URL", openai.DefaultBaseURL),
		OpenAIAPIKey:          os.Getenv("OPENAI_API_KEY"),
		EmbeddingModel:        envString("OPENAI_EMBEDDING_MODEL", envString("EMBEDDING_MODEL", openai.DefaultEmbeddingModel)),
		EmbeddingDimensions:   dimensions,
		ChatModel:             envString("OPENAI_CHAT_MODEL", openai.DefaultChatModel),
		FastModel:             envString("OPENAI_FAST_MODEL", openai.DefaultFastModel),
		ReindexInterval:       interval,
		ReindexLimit:          limit,
		EmbeddingBatchSize:    batchSize,
		RedisAddr:             envString("REDIS_ADDR", "localhost:6379"),
		WordEnrichmentStream:  envString("WORD_ENRICHMENT_STREAM", redisqueue.DefaultWordEnrichmentStream),
		WordEnrichmentGroup:   envString("WORD_ENRICHMENT_GROUP", redisqueue.DefaultWordEnrichmentGroup),
		WorkerConsumer:        envString("WORKER_CONSUMER", "worker-1"),
		WorkerControlAddr:     envString("WORKER_CONTROL_ADDR", "127.0.0.1:8081"),
		TranslationEnabled:    envBool("TRANSLATION_ENABLED", false),
		TranslationModel:      envString("OPENAI_TRANSLATION_MODEL", openai.DefaultFastModel),
		TranslationWorkers:    translationWorkers,
		TranslationBatchSize:  translationBatchSize,
		TranslationInterval:   translationInterval,
		TranslationSourceLang: envString("TRANSLATION_SOURCE_LANG", "en"),
		TranslationTargetLang: envString("TRANSLATION_TARGET_LANG", "ru"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, apperrors.ErrDatabaseURLRequired
	}
	if cfg.OpenAIAPIKey == "" {
		return Config{}, apperrors.ErrOpenAIAPIKeyRequired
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

func envBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envDuration(key string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	return time.ParseDuration(value)
}
