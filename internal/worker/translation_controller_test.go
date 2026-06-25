package worker

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type fakeTranslationRunner struct {
	started chan struct{}
}

func newFakeTranslationRunner() *fakeTranslationRunner {
	return &fakeTranslationRunner{started: make(chan struct{}, 1)}
}

func (r *fakeTranslationRunner) RunActive(ctx context.Context) error {
	r.started <- struct{}{}
	<-ctx.Done()
	return ctx.Err()
}

func (r *fakeTranslationRunner) Config() LexicalTranslationWorkerConfig {
	return LexicalTranslationWorkerConfig{
		Enabled:      true,
		WorkerCount:  2,
		BatchSize:    10,
		PollInterval: time.Minute,
		SourceLang:   "en",
		TargetLang:   "ru",
	}
}

func (r *fakeTranslationRunner) Stats() LexicalTranslationWorkerStats {
	return LexicalTranslationWorkerStats{Translated: 3}
}

func TestTranslationWorkerControllerStartStopStatus(t *testing.T) {
	runner := newFakeTranslationRunner()
	controller := NewTranslationWorkerController(runner, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := controller.Start(ctx); err != nil {
		t.Fatalf("start worker: %v", err)
	}
	select {
	case <-runner.started:
	case <-time.After(time.Second):
		t.Fatal("expected runner to start")
	}

	status := controller.Status()
	if !status.Running {
		t.Fatalf("expected worker to be running, got %#v", status)
	}
	if status.Stats.Translated != 3 {
		t.Fatalf("expected stats from runner, got %#v", status.Stats)
	}

	if !controller.Stop() {
		t.Fatal("expected stop to cancel running worker")
	}
	eventually(t, func() bool {
		return !controller.Status().Running
	})
}

func TestControlServerTranslationEndpoints(t *testing.T) {
	runner := newFakeTranslationRunner()
	controller := NewTranslationWorkerController(runner, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	handler := NewControlServer("", controller, nil).Handler(ctx)
	startResponse := httptest.NewRecorder()
	startRequest := httptest.NewRequest(http.MethodPost, "/translation-worker/start", nil)
	handler.ServeHTTP(startResponse, startRequest)
	if startResponse.Code != http.StatusOK {
		t.Fatalf("expected start status 200, got %d: %s", startResponse.Code, startResponse.Body.String())
	}

	statusResponse := httptest.NewRecorder()
	statusRequest := httptest.NewRequest(http.MethodGet, "/translation-worker/status", nil)
	handler.ServeHTTP(statusResponse, statusRequest)
	if statusResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", statusResponse.Code, statusResponse.Body.String())
	}

	var status TranslationWorkerStatus
	if err := json.NewDecoder(statusResponse.Body).Decode(&status); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if !status.Running {
		t.Fatalf("expected running worker status, got %#v", status)
	}

	stopResponse := httptest.NewRecorder()
	stopRequest := httptest.NewRequest(http.MethodPost, "/translation-worker/stop", nil)
	handler.ServeHTTP(stopResponse, stopRequest)
	if stopResponse.Code != http.StatusOK {
		t.Fatalf("expected stop status 200, got %d: %s", stopResponse.Code, stopResponse.Body.String())
	}
}

func eventually(t *testing.T, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition did not become true")
}
