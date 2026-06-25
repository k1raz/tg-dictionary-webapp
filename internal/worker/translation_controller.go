package worker

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

type TranslationWorkerRunner interface {
	RunActive(ctx context.Context) error
	Config() LexicalTranslationWorkerConfig
	Stats() LexicalTranslationWorkerStats
}

type TranslationWorkerController struct {
	runner TranslationWorkerRunner
	logger *slog.Logger

	mu        sync.Mutex
	cancel    context.CancelFunc
	running   bool
	startedAt time.Time
	stoppedAt time.Time
	lastError string
}

type TranslationWorkerStatus struct {
	Running   bool                          `json:"running"`
	StartedAt *time.Time                    `json:"started_at,omitempty"`
	StoppedAt *time.Time                    `json:"stopped_at,omitempty"`
	LastError string                        `json:"last_error,omitempty"`
	Config    TranslationWorkerStatusConfig `json:"config"`
	Stats     LexicalTranslationWorkerStats `json:"stats"`
}

type TranslationWorkerStatusConfig struct {
	AutoStart    bool   `json:"auto_start"`
	WorkerCount  int    `json:"worker_count"`
	BatchSize    int    `json:"batch_size"`
	PollInterval string `json:"poll_interval"`
	SourceLang   string `json:"source_lang"`
	TargetLang   string `json:"target_lang"`
}

func NewTranslationWorkerController(runner TranslationWorkerRunner, logger *slog.Logger) *TranslationWorkerController {
	if logger == nil {
		logger = slog.Default()
	}
	return &TranslationWorkerController{runner: runner, logger: logger}
}

func (c *TranslationWorkerController) Start(ctx context.Context) error {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return nil
	}

	runCtx, cancel := context.WithCancel(ctx)
	c.cancel = cancel
	c.running = true
	c.startedAt = time.Now().UTC()
	c.stoppedAt = time.Time{}
	c.lastError = ""
	c.mu.Unlock()

	c.logger.Info("lexical translation worker control start")
	go c.run(runCtx)
	return nil
}

func (c *TranslationWorkerController) Stop() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.running || c.cancel == nil {
		return false
	}
	c.cancel()
	return true
}

func (c *TranslationWorkerController) Status() TranslationWorkerStatus {
	c.mu.Lock()
	status := TranslationWorkerStatus{
		Running:   c.running,
		LastError: c.lastError,
		Config:    statusConfig(c.runner.Config()),
		Stats:     c.runner.Stats(),
	}
	if !c.startedAt.IsZero() {
		startedAt := c.startedAt
		status.StartedAt = &startedAt
	}
	if !c.stoppedAt.IsZero() {
		stoppedAt := c.stoppedAt
		status.StoppedAt = &stoppedAt
	}
	c.mu.Unlock()
	return status
}

func (c *TranslationWorkerController) run(ctx context.Context) {
	err := c.runner.RunActive(ctx)

	c.mu.Lock()
	c.running = false
	c.cancel = nil
	c.stoppedAt = time.Now().UTC()
	if err != nil && !errors.Is(err, context.Canceled) {
		c.lastError = err.Error()
	}
	lastError := c.lastError
	c.mu.Unlock()

	if lastError != "" {
		c.logger.Error("lexical translation worker stopped", "error", lastError)
		return
	}
	c.logger.Info("lexical translation worker stopped")
}

func statusConfig(config LexicalTranslationWorkerConfig) TranslationWorkerStatusConfig {
	return TranslationWorkerStatusConfig{
		AutoStart:    config.Enabled,
		WorkerCount:  config.WorkerCount,
		BatchSize:    config.BatchSize,
		PollInterval: config.PollInterval.String(),
		SourceLang:   config.SourceLang,
		TargetLang:   config.TargetLang,
	}
}
