package worker

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

type ControlServer struct {
	addr       string
	translator *TranslationWorkerController
	logger     *slog.Logger
}

func NewControlServer(addr string, translator *TranslationWorkerController, logger *slog.Logger) *ControlServer {
	if logger == nil {
		logger = slog.Default()
	}
	return &ControlServer{addr: addr, translator: translator, logger: logger}
}

func (s *ControlServer) Run(ctx context.Context) error {
	if s.addr == "" {
		<-ctx.Done()
		return ctx.Err()
	}

	server := &http.Server{
		Addr:              s.addr,
		Handler:           s.Handler(ctx),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			s.logger.Error("shutdown worker control server", "error", err)
		}
	}()

	s.logger.Info("worker control server started", "addr", s.addr)
	err := server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return ctx.Err()
	}
	return err
}

func (s *ControlServer) Handler(parent context.Context) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/translation-worker/status", s.handleTranslationStatus)
	mux.HandleFunc("/translation-worker/start", func(w http.ResponseWriter, r *http.Request) {
		s.handleTranslationStart(parent, w, r)
	})
	mux.HandleFunc("/translation-worker/stop", s.handleTranslationStop)
	return mux
}

func (s *ControlServer) handleTranslationStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w)
		return
	}
	writeJSON(w, http.StatusOK, s.translator.Status())
}

func (s *ControlServer) handleTranslationStart(parent context.Context, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w)
		return
	}
	if err := s.translator.Start(parent); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.translator.Status())
}

func (s *ControlServer) handleTranslationStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w)
		return
	}
	stopped := s.translator.Stop()
	status := s.translator.Status()
	writeJSON(w, http.StatusOK, struct {
		Stopped bool                    `json:"stopped"`
		Status  TranslationWorkerStatus `json:"status"`
	}{Stopped: stopped, Status: status})
}

func writeMethodNotAllowed(w http.ResponseWriter) {
	w.Header().Set("Allow", "GET, POST")
	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
