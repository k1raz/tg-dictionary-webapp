package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/k1raz/dictionary-tg/internal/app/commands"
	"github.com/k1raz/dictionary-tg/internal/apperrors"
	"github.com/k1raz/dictionary-tg/internal/domain/text_chunk"
	"github.com/k1raz/dictionary-tg/internal/infra/openai"
	"github.com/k1raz/dictionary-tg/internal/infra/postgres"
)

type config struct {
	DatabaseURL         string
	OpenAIBaseURL       string
	OpenAIAPIKey        string
	EmbeddingModel      string
	EmbeddingDimensions int
	FilePath            string
	DirPath             string
	SourceName          string
	SourceType          text_chunk.ContentSourceType
	Language            string
	Topic               string
	Level               string
	BatchSize           int
	PollInterval        time.Duration
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("json ingestion stopped", "error", err)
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
	vector := postgres.NewVectorIndex(pool, embedder.Model(), embedder.Dimensions())
	sources := postgres.NewContentSourceRepository(pool)
	chunks := postgres.NewTextChunkRepository(pool)
	lexicalItems := postgres.NewLexicalItemRepository(pool)

	ingest := commands.NewIngestJSONCorpusUseCase(sources, chunks, lexicalItems, embedder, vector)
	if cfg.DirPath != "" {
		return runDirectoryWorker(ctx, logger, cfg, ingest)
	}
	return ingestFile(ctx, logger, cfg, ingest, cfg.FilePath, cfg.SourceName)
}

func runDirectoryWorker(ctx context.Context, logger *slog.Logger, cfg config, ingest *commands.IngestJSONCorpusUseCase) error {
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 10 * time.Second
	}
	logger.Info("json ingestion worker started", "dir", cfg.DirPath, "poll_interval", cfg.PollInterval.String())

	if err := processDirectoryOnce(ctx, logger, cfg, ingest); err != nil {
		logger.Error("initial json directory scan failed", "error", err)
	}

	ticker := time.NewTicker(cfg.PollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := processDirectoryOnce(ctx, logger, cfg, ingest); err != nil {
				logger.Error("json directory scan failed", "error", err)
			}
		}
	}
}

func processDirectoryOnce(ctx context.Context, logger *slog.Logger, cfg config, ingest *commands.IngestJSONCorpusUseCase) error {
	entries, err := os.ReadDir(cfg.DirPath)
	if err != nil {
		return fmt.Errorf("read ingest dir: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".json") {
			continue
		}

		path := filepath.Join(cfg.DirPath, entry.Name())
		info, err := entry.Info()
		if err != nil {
			logger.Error("stat json ingest file failed", "file", path, "error", err)
			continue
		}
		if time.Since(info.ModTime()) < 2*time.Second {
			continue
		}

		sourceName := cfg.SourceName
		if sourceName == "" {
			sourceName = strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		}
		if err := ingestFile(ctx, logger, cfg, ingest, path, sourceName); err != nil {
			logger.Error("json ingest file failed", "file", path, "error", err)
			if moveErr := moveIngestFile(path, filepath.Join(cfg.DirPath, "_failed")); moveErr != nil {
				logger.Error("move failed json ingest file failed", "file", path, "error", moveErr)
			}
			continue
		}
		if err := moveIngestFile(path, filepath.Join(cfg.DirPath, "_processed")); err != nil {
			logger.Error("move processed json ingest file failed", "file", path, "error", err)
		}
	}
	return nil
}

func moveIngestFile(path, targetDir string) error {
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return err
	}
	target := filepath.Join(targetDir, filepath.Base(path))
	if _, err := os.Stat(target); err == nil {
		ext := filepath.Ext(path)
		base := strings.TrimSuffix(filepath.Base(path), ext)
		target = filepath.Join(targetDir, fmt.Sprintf("%s-%d%s", base, time.Now().UnixNano(), ext))
	}
	return os.Rename(path, target)
}

func ingestFile(ctx context.Context, logger *slog.Logger, cfg config, ingest *commands.IngestJSONCorpusUseCase, filePath, sourceName string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("open json file: %w", err)
	}
	defer file.Close()

	startedAt := time.Now()
	logger.Info(
		"json ingestion started",
		"file", filePath,
		"source", sourceName,
		"type", cfg.SourceType,
		"language", cfg.Language,
		"batch_size", cfg.BatchSize,
	)

	result, err := ingest.Execute(ctx, commands.IngestJSONCorpusInput{
		SourceName: sourceName,
		SourceType: cfg.SourceType,
		Language:   cfg.Language,
		Topic:      cfg.Topic,
		Level:      cfg.Level,
		Reader:     file,
		BatchSize:  cfg.BatchSize,
	})
	if err != nil {
		return err
	}

	logger.Info(
		"json ingestion completed",
		"source_id", result.Source.ID.String(),
		"strings_read", result.StringsRead,
		"chunks_saved", result.ChunksSaved,
		"words_saved", result.WordsSaved,
		"skipped_empty", result.SkippedEmpty,
		"duration", time.Since(startedAt).String(),
	)
	return nil
}

func loadConfig() (config, error) {
	var cfg config
	flag.StringVar(&cfg.FilePath, "file", "", "path to JSON corpus file")
	flag.StringVar(&cfg.DirPath, "dir", "", "directory to poll for JSON corpus files")
	flag.StringVar(&cfg.SourceName, "source", "", "content source name")
	sourceType := flag.String("type", string(text_chunk.ContentSourceTypeDialogue), "content source type: game, article, subtitles, dialogue, other")
	flag.StringVar(&cfg.Language, "language", "en", "content language")
	flag.StringVar(&cfg.Topic, "topic", "", "optional topic metadata")
	flag.StringVar(&cfg.Level, "level", "", "optional CEFR metadata")
	flag.IntVar(&cfg.BatchSize, "batch", 64, "embedding batch size")
	poll := flag.Duration("poll", 10*time.Second, "directory polling interval")
	flag.Parse()
	cfg.PollInterval = *poll

	cfg.DatabaseURL = os.Getenv("DATABASE_URL")
	cfg.OpenAIBaseURL = envString("OPENAI_BASE_URL", openai.DefaultBaseURL)
	cfg.OpenAIAPIKey = os.Getenv("OPENAI_API_KEY")
	cfg.EmbeddingModel = envString("OPENAI_EMBEDDING_MODEL", envString("EMBEDDING_MODEL", openai.DefaultEmbeddingModel))

	dimensions, err := envInt("EMBEDDING_DIMENSIONS", openai.DefaultEmbeddingDimensions)
	if err != nil {
		return config{}, err
	}
	cfg.EmbeddingDimensions = dimensions

	if cfg.FilePath == "" && cfg.DirPath == "" {
		return config{}, apperrors.ErrFileOrDirRequired
	}
	if cfg.FilePath != "" && cfg.SourceName == "" {
		cfg.SourceName = cfg.FilePath
	}
	if cfg.DatabaseURL == "" {
		return config{}, apperrors.ErrDatabaseURLRequired
	}
	if cfg.OpenAIAPIKey == "" {
		return config{}, apperrors.ErrOpenAIAPIKeyRequired
	}
	cfg.SourceType = text_chunk.ContentSourceType(*sourceType)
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
