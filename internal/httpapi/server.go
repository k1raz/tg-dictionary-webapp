package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/app/commands"
	answercheck "github.com/k1raz/dictionary-tg/internal/app/exercise"
	"github.com/k1raz/dictionary-tg/internal/app/services"
	domainexercise "github.com/k1raz/dictionary-tg/internal/domain/exercise"
	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
	"github.com/k1raz/dictionary-tg/internal/domain/review"
	"github.com/k1raz/dictionary-tg/internal/domain/word_entry"
	"github.com/k1raz/dictionary-tg/internal/infra/postgres"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

type userStore interface {
	GetOrCreateByTelegramID(ctx context.Context, telegramUserID int64, username, firstName, lastName string) (*postgres.User, error)
}

type wordStore interface {
	ports.WordRepository
	Delete(ctx context.Context, userID, id uuid.UUID) error
}

type reviewStore interface {
	ports.ReviewRepository
	GetByIDForUser(ctx context.Context, userID, id uuid.UUID) (*review.ReviewItem, error)
}

type reviewListStore interface {
	ListByUser(ctx context.Context, userID uuid.UUID) ([]review.ReviewItem, error)
}

type wordExerciseStore interface {
	ListExerciseCandidates(ctx context.Context, userID uuid.UUID, limit int) ([]word_entry.WordEntry, error)
}

type lexicalExerciseStore interface {
	ListExerciseCandidates(ctx context.Context, limit int) ([]lexical.LexicalItem, error)
}

type answerResultStore interface {
	Save(ctx context.Context, userID, exerciseID uuid.UUID, exerciseType string, isCorrect bool) error
	CountCorrectByUserAndType(ctx context.Context, userID uuid.UUID, exerciseType string) (int, error)
	CountByUserAndCorrect(ctx context.Context, userID uuid.UUID, isCorrect bool) (int, error)
}

type examResultStore interface {
	SaveCompleted(ctx context.Context, userID uuid.UUID, title, mode string, questionsCount int) error
	CountCompletedByUser(ctx context.Context, userID uuid.UUID) (int, error)
}

type Server struct {
	users                 userStore
	words                 wordStore
	lexical               ports.LexicalItemRepository
	exercises             ports.ExerciseRepository
	answerResults         answerResultStore
	examResults           examResultStore
	reviews               reviewStore
	vector                ports.VectorIndex
	addWord               *commands.AddWordUseCase
	searchWords           *commands.SearchWordsUseCase
	reviewWord            *commands.ReviewWordUseCase
	checkAnswer           *answercheck.CheckAnswerUseCase
	defaultTelegramUserID int64
	logger                *slog.Logger
}

type Config struct {
	DefaultTelegramUserID int64
	Checker               ports.ExerciseAnswerChecker
	Logger                *slog.Logger
}

func NewServer(
	users userStore,
	words wordStore,
	lexical ports.LexicalItemRepository,
	exercises ports.ExerciseRepository,
	answerResults answerResultStore,
	examResults examResultStore,
	reviews reviewStore,
	vector ports.VectorIndex,
	addWord *commands.AddWordUseCase,
	searchWords *commands.SearchWordsUseCase,
	reviewWord *commands.ReviewWordUseCase,
	cfg Config,
) *Server {
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	defaultTelegramUserID := cfg.DefaultTelegramUserID
	if defaultTelegramUserID == 0 {
		defaultTelegramUserID = 1
	}
	return &Server{
		users:                 users,
		words:                 words,
		lexical:               lexical,
		exercises:             exercises,
		answerResults:         answerResults,
		examResults:           examResults,
		reviews:               reviews,
		vector:                vector,
		addWord:               addWord,
		searchWords:           searchWords,
		reviewWord:            reviewWord,
		checkAnswer:           answercheck.NewCheckAnswerUseCase(cfg.Checker),
		defaultTelegramUserID: defaultTelegramUserID,
		logger:                logger,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/words", s.handleListWords)
	mux.HandleFunc("POST /api/words", s.handleAddWord)
	mux.HandleFunc("PATCH /api/words/{id}", s.handleUpdateWord)
	mux.HandleFunc("DELETE /api/words/{id}", s.handleDeleteWord)
	mux.HandleFunc("POST /api/import/words", s.handleImportWords)
	mux.HandleFunc("POST /api/lexical/{id}/like", s.handleLikeLexicalItem)
	mux.HandleFunc("GET /api/search", s.handleSearch)
	mux.HandleFunc("POST /api/exercises/generate", s.handleGenerateExercise)
	mux.HandleFunc("POST /api/exercises/check", s.handleCheckExercise)
	mux.HandleFunc("POST /api/learn-new/generate", s.handleGenerateLearnNew)
	mux.HandleFunc("POST /api/learn-new/answer", s.handleLearnNewAnswer)
	mux.HandleFunc("POST /api/exams/completed", s.handleCompleteExam)
	mux.HandleFunc("GET /api/metrics", s.handleMetrics)
	mux.HandleFunc("GET /api/reviews/due", s.handleDueReviews)
	mux.HandleFunc("POST /api/reviews/{wordID}/schedule", s.handleScheduleReview)
	mux.HandleFunc("POST /api/reviews/{reviewID}/score", s.handleScoreReview)
	return s.withCORS(s.withLogging(mux))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleListWords(w http.ResponseWriter, r *http.Request) {
	user, ok := s.userFromRequest(w, r)
	if !ok {
		return
	}
	words, err := s.words.ListByUser(r.Context(), user.ID)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	response := make([]wordResponse, 0, len(words))
	for _, word := range words {
		response = append(response, toWordResponse(word, nil))
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleAddWord(w http.ResponseWriter, r *http.Request) {
	user, ok := s.userFromRequest(w, r)
	if !ok {
		return
	}
	var req addWordRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	output, err := s.addWord.Execute(r.Context(), commands.AddWordInput{
		UserID:      user.ID,
		Word:        req.Word,
		Translation: req.Translation,
		Explanation: req.Explanation,
		Example:     req.Example,
		UserNote:    req.UserNote,
		Level:       req.Level,
		Topic:       req.Topic,
	})
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, toWordResponse(output.Word, output.Similar))
}

func (s *Server) handleUpdateWord(w http.ResponseWriter, r *http.Request) {
	user, ok := s.userFromRequest(w, r)
	if !ok {
		return
	}
	wordID, ok := parseUUIDPathValue(w, r, "id")
	if !ok {
		return
	}
	var req updateWordRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	word, err := s.words.GetByID(r.Context(), wordID)
	if err != nil {
		s.writeError(w, http.StatusNotFound, err)
		return
	}
	if word.UserID != user.ID {
		s.writeError(w, http.StatusNotFound, fmt.Errorf("word not found"))
		return
	}
	applyWordPatch(word, req)
	if err := s.words.Save(r.Context(), *word); err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, toWordResponse(*word, nil))
}

func (s *Server) handleDeleteWord(w http.ResponseWriter, r *http.Request) {
	user, ok := s.userFromRequest(w, r)
	if !ok {
		return
	}
	wordID, ok := parseUUIDPathValue(w, r, "id")
	if !ok {
		return
	}
	word, err := s.words.GetByID(r.Context(), wordID)
	if err != nil {
		s.writeError(w, http.StatusNotFound, err)
		return
	}
	if word.UserID != user.ID {
		s.writeError(w, http.StatusNotFound, fmt.Errorf("word not found"))
		return
	}
	if err := s.words.Delete(r.Context(), user.ID, wordID); err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	if err := s.vector.DeleteByEntity(r.Context(), services.EntityTypeWordEntry, wordID); err != nil {
		s.logger.Warn("delete word vector", "word_id", wordID, "error", err)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleImportWords(w http.ResponseWriter, r *http.Request) {
	user, ok := s.userFromRequest(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Errorf("invalid multipart form"))
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Errorf("file is required"))
		return
	}
	defer file.Close()

	topic := strings.TrimSpace(r.FormValue("topic"))
	records, err := ParseWordImport(file, header.Filename, topic)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}

	existingWords, err := s.words.ListByUser(r.Context(), user.ID)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	seen := make(map[string]struct{}, len(existingWords)+len(records))
	for _, word := range existingWords {
		seen[strings.ToLower(strings.TrimSpace(word.Word))] = struct{}{}
	}

	response := importWordsResponse{Words: make([]wordResponse, 0, len(records))}
	for _, record := range records {
		key := strings.ToLower(strings.TrimSpace(record.Word))
		if key == "" {
			response.Skipped++
			continue
		}
		if _, ok := seen[key]; ok {
			response.Skipped++
			continue
		}
		seen[key] = struct{}{}
		output, err := s.addWord.Execute(r.Context(), commands.AddWordInput{
			UserID:      user.ID,
			Word:        record.Word,
			Translation: record.Translation,
			Explanation: record.Explanation,
			Example:     record.Example,
			UserNote:    record.UserNote,
			Level:       record.Level,
			Topic:       record.Topic,
		})
		if err != nil {
			response.Skipped++
			response.Errors = append(response.Errors, err.Error())
			continue
		}
		response.Imported++
		response.Words = append(response.Words, toWordResponse(output.Word, output.Similar))
	}
	writeJSON(w, http.StatusCreated, response)
}

func (s *Server) handleLikeLexicalItem(w http.ResponseWriter, r *http.Request) {
	user, ok := s.userFromRequest(w, r)
	if !ok {
		return
	}
	itemID, ok := parseUUIDPathValue(w, r, "id")
	if !ok {
		return
	}
	item, err := s.lexical.GetByID(r.Context(), itemID)
	if err != nil {
		s.writeError(w, http.StatusNotFound, fmt.Errorf("lexical item not found"))
		return
	}
	word, alreadyExists, err := s.saveLexicalItemToPersonal(r.Context(), user.ID, *item, "Понравилось в общей базе")
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	status := http.StatusCreated
	if alreadyExists {
		status = http.StatusOK
	}
	writeJSON(w, status, likeLexicalResponse{Word: toWordResponse(word, nil), AlreadyExists: alreadyExists})
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	user, ok := s.userFromRequest(w, r)
	if !ok {
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 20
	}
	mode := commands.SearchMode(r.URL.Query().Get("mode"))
	if mode == "" {
		mode = commands.SearchModeMixed
	}
	if query == "" {
		response, err := s.searchFallbackResults(r.Context(), user.ID, query, mode, limit)
		if err != nil {
			s.writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, response)
		return
	}
	output, err := s.searchWords.Execute(r.Context(), commands.SearchWordsInput{
		UserID: user.ID,
		Query:  query,
		Mode:   mode,
		Limit:  limit,
	})
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	response := make([]searchResultResponse, 0, len(output.Results))
	for _, result := range output.Results {
		response = append(response, toSearchResultResponse(result))
	}
	response = s.mergeSearchFallbackResults(r.Context(), user.ID, query, mode, limit, response)
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleGenerateExercise(w http.ResponseWriter, r *http.Request) {
	user, ok := s.userFromRequest(w, r)
	if !ok {
		return
	}
	var req generateExerciseRequest
	if !decodeJSONAllowEmpty(w, r, &req) {
		return
	}
	ex, sourceWord, err := s.generateConfiguredExercise(r.Context(), user.ID, req)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	if s.exercises != nil {
		if err := s.exercises.Save(r.Context(), ex); err != nil {
			s.writeError(w, http.StatusInternalServerError, err)
			return
		}
	}
	writeJSON(w, http.StatusCreated, toExerciseResponse(ex, []word_entry.WordEntry{sourceWord}))
}

func (s *Server) handleCheckExercise(w http.ResponseWriter, r *http.Request) {
	user, ok := s.userFromRequest(w, r)
	if !ok {
		return
	}
	var req checkExerciseRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	answer := strings.TrimSpace(req.Answer)
	if answer == "" {
		s.writeError(w, http.StatusBadRequest, fmt.Errorf("answer is required"))
		return
	}
	correctAnswer := strings.TrimSpace(req.CorrectAnswer)
	if correctAnswer == "" {
		correctAnswer = strings.TrimSpace(req.RequiredWord)
	}

	if req.Type == string(domainexercise.TypeTranslation) || req.Type == "audition" {
		isCorrect := normalizeAnswer(answer) == normalizeAnswer(correctAnswer)
		result := exerciseResultResponse{
			IsCorrect:       isCorrect,
			RequiredWord:    correctAnswer,
			UsesWords:       isCorrect,
			GrammarOK:       isCorrect,
			AnswerLevel:     "",
			Feedback:        translationFeedback(isCorrect),
			Correction:      correctionForAnswer(isCorrect, correctAnswer),
			AdvancedVariant: "",
		}
		s.saveAnswerResult(r.Context(), user.ID, req, isCorrect)
		writeJSON(w, http.StatusOK, result)
		return
	}

	result, err := s.checkAnswer.Execute(r.Context(), answercheck.CheckAnswerInput{
		Type:          domainexercise.Type(req.Type),
		Answer:        answer,
		RequiredWords: []string{correctAnswer},
	})
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	acceptedAlternative := ""
	if len(result.AcceptedAlternatives) > 0 {
		acceptedAlternative = result.AcceptedAlternatives[0]
	}
	response := exerciseResultResponse{
		IsCorrect:           result.IsCorrect,
		RequiredWord:        correctAnswer,
		UsesWords:           result.UsesWords,
		GrammarOK:           result.GrammarOK,
		AnswerLevel:         result.AnswerLevel,
		Feedback:            fallbackFeedback(result.Feedback, result.IsCorrect),
		Correction:          result.Correction,
		AdvancedVariant:     result.AdvancedVariant,
		AcceptedAlternative: acceptedAlternative,
	}
	s.saveAnswerResult(r.Context(), user.ID, req, result.IsCorrect)
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleGenerateLearnNew(w http.ResponseWriter, r *http.Request) {
	user, ok := s.userFromRequest(w, r)
	if !ok {
		return
	}
	var req learnNewGenerateRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Count <= 0 {
		req.Count = 3
	}
	if req.Count > 25 {
		req.Count = 25
	}

	items, err := s.learningCandidates(r.Context(), user.ID, req.Count, req.Difficulty, req.Topic)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	if len(items) == 0 {
		s.writeError(w, http.StatusNotFound, fmt.Errorf("no words found for this learning exam"))
		return
	}

	allOptions := s.globalExerciseCandidatesWithLimit(r.Context(), 200)
	sessionOptionTranslations := make(map[string]struct{})
	response := learnNewSessionResponse{Items: make([]learnNewItemResponse, 0, len(items))}
	for _, item := range items {
		responseItem := toLearnNewItemResponse(item, allOptions, sessionOptionTranslations)
		for _, option := range responseItem.Options {
			if strings.TrimSpace(option.Translation) != "" {
				sessionOptionTranslations[normalizeAnswer(option.Translation)] = struct{}{}
			}
		}
		response.Items = append(response.Items, responseItem)
	}
	writeJSON(w, http.StatusCreated, response)
}

func (s *Server) handleLearnNewAnswer(w http.ResponseWriter, r *http.Request) {
	user, ok := s.userFromRequest(w, r)
	if !ok {
		return
	}
	var req learnNewAnswerRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	itemID, err := uuid.Parse(strings.TrimSpace(req.LexicalItemID))
	if err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Errorf("invalid lexical_item_id"))
		return
	}
	item, err := s.lexical.GetByID(r.Context(), itemID)
	if err != nil {
		s.writeError(w, http.StatusNotFound, fmt.Errorf("lexical item not found"))
		return
	}

	isCorrect := !req.TimedOut && normalizeAnswer(req.SelectedTranslation) == normalizeAnswer(item.Translation)
	s.saveAnswerResult(r.Context(), user.ID, checkExerciseRequest{ExerciseID: item.ID.String(), Type: "learn_new"}, isCorrect)

	word, alreadyExists, err := s.saveLexicalItemToPersonal(r.Context(), user.ID, *item, "Изучено через экзамен \"Узнаю новое\"")
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, learnNewAnswerResponse{
		IsCorrect:     isCorrect,
		Word:          toWordResponse(word, nil),
		AlreadyExists: alreadyExists,
	})
}

func (s *Server) handleCompleteExam(w http.ResponseWriter, r *http.Request) {
	user, ok := s.userFromRequest(w, r)
	if !ok {
		return
	}
	var req completeExamRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.QuestionsCount <= 0 {
		s.writeError(w, http.StatusBadRequest, fmt.Errorf("questions_count is required"))
		return
	}
	if s.examResults != nil {
		if err := s.examResults.SaveCompleted(r.Context(), user.ID, req.Title, req.Mode, req.QuestionsCount); err != nil {
			s.writeError(w, http.StatusInternalServerError, err)
			return
		}
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "completed"})
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	user, ok := s.userFromRequest(w, r)
	if !ok {
		return
	}
	words, err := s.words.ListByUser(r.Context(), user.ID)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}

	learnedCount := 0
	activeDays := make(map[string]struct{})
	for _, word := range words {
		if wordStatus(word) == "complete" {
			learnedCount++
		}
		if !word.CreatedAt.IsZero() {
			activeDays[word.CreatedAt.Format("2006-01-02")] = struct{}{}
		}
	}

	reviewedCount := 0
	if repo, ok := s.reviews.(reviewListStore); ok {
		reviews, err := repo.ListByUser(r.Context(), user.ID)
		if err != nil {
			s.writeError(w, http.StatusInternalServerError, err)
			return
		}
		for _, item := range reviews {
			reviewedCount += item.Repetitions
			if item.LastReviewedAt != nil {
				activeDays[item.LastReviewedAt.Format("2006-01-02")] = struct{}{}
			}
		}
	}

	sentencesComposedCount := 0
	correctAnswersCount := 0
	incorrectAnswersCount := 0
	if s.answerResults != nil {
		count, err := s.answerResults.CountCorrectByUserAndType(r.Context(), user.ID, string(domainexercise.TypeMakeSentence))
		if err != nil {
			s.writeError(w, http.StatusInternalServerError, err)
			return
		}
		sentencesComposedCount = count
		correctAnswersCount, err = s.answerResults.CountByUserAndCorrect(r.Context(), user.ID, true)
		if err != nil {
			s.writeError(w, http.StatusInternalServerError, err)
			return
		}
		incorrectAnswersCount, err = s.answerResults.CountByUserAndCorrect(r.Context(), user.ID, false)
		if err != nil {
			s.writeError(w, http.StatusInternalServerError, err)
			return
		}
	}

	examsCompletedCount := 0
	if s.examResults != nil {
		count, err := s.examResults.CountCompletedByUser(r.Context(), user.ID)
		if err != nil {
			s.writeError(w, http.StatusInternalServerError, err)
			return
		}
		examsCompletedCount = count
	}

	writeJSON(w, http.StatusOK, metricsResponse{
		ActiveDays:             len(activeDays),
		ReviewedCount:          reviewedCount,
		LearnedCount:           learnedCount,
		SentencesComposedCount: sentencesComposedCount,
		ExamsCompletedCount:    examsCompletedCount,
		CorrectAnswersCount:    correctAnswersCount,
		IncorrectAnswersCount:  incorrectAnswersCount,
	})
}

func (s *Server) handleDueReviews(w http.ResponseWriter, r *http.Request) {
	user, ok := s.userFromRequest(w, r)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := s.reviews.GetDue(r.Context(), user.ID, limit)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	response := make([]reviewQueueItemResponse, 0, len(items))
	for _, item := range items {
		if item.EntityType != services.EntityTypeWordEntry {
			continue
		}
		word, err := s.words.GetByID(r.Context(), item.EntityID)
		if err != nil {
			continue
		}
		response = append(response, toReviewQueueItemResponse(item, *word))
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleScheduleReview(w http.ResponseWriter, r *http.Request) {
	user, ok := s.userFromRequest(w, r)
	if !ok {
		return
	}
	wordID, ok := parseUUIDPathValue(w, r, "wordID")
	if !ok {
		return
	}
	word, err := s.words.GetByID(r.Context(), wordID)
	if err != nil || word.UserID != user.ID {
		s.writeError(w, http.StatusNotFound, fmt.Errorf("word not found"))
		return
	}
	item, err := s.reviewWord.Schedule(r.Context(), user.ID, wordID, time.Now().UTC().Add(24*time.Hour))
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, toReviewResponse(*item))
}

func (s *Server) handleScoreReview(w http.ResponseWriter, r *http.Request) {
	user, ok := s.userFromRequest(w, r)
	if !ok {
		return
	}
	reviewID, ok := parseUUIDPathValue(w, r, "reviewID")
	if !ok {
		return
	}
	var req scoreReviewRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	item, err := s.reviews.GetByIDForUser(r.Context(), user.ID, reviewID)
	if err != nil {
		s.writeError(w, http.StatusNotFound, err)
		return
	}
	scoreReview(item, req.Score)
	if err := s.reviews.Save(r.Context(), *item); err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, toReviewResponse(*item))
}

func (s *Server) saveAnswerResult(ctx context.Context, userID uuid.UUID, req checkExerciseRequest, isCorrect bool) {
	if s.answerResults == nil {
		return
	}
	exerciseID := uuid.Nil
	if strings.TrimSpace(req.ExerciseID) != "" {
		parsed, err := uuid.Parse(req.ExerciseID)
		if err == nil {
			exerciseID = parsed
		}
	}
	if err := s.answerResults.Save(ctx, userID, exerciseID, req.Type, isCorrect); err != nil {
		s.logger.Warn("save exercise answer result", "error", err)
	}
}

func (s *Server) saveLexicalItemToPersonal(ctx context.Context, userID uuid.UUID, item lexical.LexicalItem, note string) (word_entry.WordEntry, bool, error) {
	words, err := s.words.ListByUser(ctx, userID)
	if err != nil {
		return word_entry.WordEntry{}, false, err
	}
	for _, word := range words {
		if strings.EqualFold(strings.TrimSpace(word.Word), strings.TrimSpace(item.Text)) {
			return word, true, nil
		}
	}
	output, err := s.addWord.Execute(ctx, commands.AddWordInput{
		UserID:      userID,
		Word:        item.Text,
		Translation: item.Translation,
		Explanation: item.Explanation,
		Example:     item.Example,
		UserNote:    note,
		Level:       item.Level,
		Topic:       item.Topic,
	})
	if err != nil {
		return word_entry.WordEntry{}, false, err
	}
	return output.Word, false, nil
}

func (s *Server) learningCandidates(ctx context.Context, userID uuid.UUID, count int, difficulty, topic string) ([]lexical.LexicalItem, error) {
	knownWords := make(map[string]struct{})
	if userID != uuid.Nil {
		personalWords, err := s.words.ListByUser(ctx, userID)
		if err != nil {
			return nil, err
		}
		for _, word := range personalWords {
			knownWords[normalizeAnswer(word.Word)] = struct{}{}
		}
	}
	words := s.globalExerciseCandidatesWithLimit(ctx, max(200, count*20))
	rand.Shuffle(len(words), func(i, j int) {
		words[i], words[j] = words[j], words[i]
	})
	items := make([]lexical.LexicalItem, 0, len(words))
	difficulty = strings.TrimSpace(difficulty)
	topic = strings.ToLower(strings.TrimSpace(topic))
	for _, word := range words {
		if strings.TrimSpace(word.Word) == "" || strings.TrimSpace(word.Translation) == "" {
			continue
		}
		if _, exists := knownWords[normalizeAnswer(word.Word)]; exists {
			continue
		}
		if difficulty != "" && word.Level != "" && !strings.EqualFold(word.Level, difficulty) {
			continue
		}
		if topic != "" {
			value := strings.ToLower(strings.TrimSpace(word.Topic))
			if !strings.Contains(value, topic) && !strings.Contains(topic, value) {
				continue
			}
		}
		items = append(items, lexical.LexicalItem{
			ID:          word.ID,
			Text:        word.Word,
			Translation: word.Translation,
			Explanation: word.Explanation,
			Example:     word.Example,
			Level:       word.Level,
			Topic:       word.Topic,
			CreatedAt:   word.CreatedAt,
		})
		if len(items) >= count {
			return items, nil
		}
	}
	if len(items) > 0 || topic == "" {
		return items, nil
	}
	return items, nil
}

func toLearnNewItemResponse(item lexical.LexicalItem, pool []word_entry.WordEntry, sessionUsed map[string]struct{}) learnNewItemResponse {
	options := []learnNewOptionResponse{
		{ID: uuid.NewString(), Translation: item.Translation, Kind: "correct"},
	}
	localUsed := map[string]struct{}{normalizeAnswer(item.Translation): {}}
	used := make(map[string]struct{}, len(sessionUsed)+3)
	for key := range sessionUsed {
		used[key] = struct{}{}
	}
	used[normalizeAnswer(item.Translation)] = struct{}{}
	near := optionTranslation(pool, item, true, used)
	if near == "" {
		near = optionTranslation(pool, item, true, localUsed)
	}
	if near != "" {
		options = append(options, learnNewOptionResponse{ID: uuid.NewString(), Translation: near, Kind: "near"})
		used[normalizeAnswer(near)] = struct{}{}
		localUsed[normalizeAnswer(near)] = struct{}{}
	}
	wrong := optionTranslation(pool, item, false, used)
	if wrong == "" {
		wrong = optionTranslation(pool, item, false, localUsed)
	}
	if wrong != "" {
		options = append(options, learnNewOptionResponse{ID: uuid.NewString(), Translation: wrong, Kind: "wrong"})
	}
	for len(options) < 3 {
		fallback := "другое значение"
		if len(options) == 2 {
			fallback = "неточный перевод"
		}
		options = append(options, learnNewOptionResponse{ID: uuid.NewString(), Translation: fallback, Kind: "wrong"})
	}
	rand.Shuffle(len(options), func(i, j int) {
		options[i], options[j] = options[j], options[i]
	})
	return learnNewItemResponse{
		ID:          item.ID.String(),
		Word:        item.Text,
		Translation: item.Translation,
		Explanation: item.Explanation,
		Example:     item.Example,
		Level:       item.Level,
		Topic:       item.Topic,
		Options:     options,
	}
}

func optionTranslation(pool []word_entry.WordEntry, item lexical.LexicalItem, preferRelated bool, used map[string]struct{}) string {
	matches := make([]string, 0, len(pool))
	fallbacks := make([]string, 0, len(pool))
	for _, candidate := range pool {
		if candidate.ID == item.ID || strings.TrimSpace(candidate.Translation) == "" {
			continue
		}
		key := normalizeAnswer(candidate.Translation)
		if _, ok := used[key]; ok {
			continue
		}
		fallbacks = append(fallbacks, candidate.Translation)
		sameTopic := item.Topic != "" && strings.EqualFold(item.Topic, candidate.Topic)
		sameLevel := item.Level != "" && strings.EqualFold(item.Level, candidate.Level)
		if preferRelated == (sameTopic || sameLevel) {
			matches = append(matches, candidate.Translation)
		}
	}
	if len(matches) > 0 {
		return matches[rand.IntN(len(matches))]
	}
	if len(fallbacks) > 0 {
		return fallbacks[rand.IntN(len(fallbacks))]
	}
	return ""
}

func (s *Server) mergeSearchFallbackResults(ctx context.Context, userID uuid.UUID, query string, mode commands.SearchMode, limit int, existing []searchResultResponse) []searchResultResponse {
	if len(existing) >= limit {
		return existing
	}
	fallback, err := s.searchFallbackResults(ctx, userID, query, mode, limit)
	if err != nil {
		s.logger.Warn("build search fallback results", "error", err)
		return existing
	}
	seen := make(map[string]struct{}, len(existing)+len(fallback))
	for _, item := range existing {
		seen[item.Source+":"+item.ID] = struct{}{}
	}
	for _, item := range fallback {
		key := item.Source + ":" + item.ID
		if _, ok := seen[key]; ok {
			continue
		}
		existing = append(existing, item)
		seen[key] = struct{}{}
		if len(existing) >= limit {
			break
		}
	}
	return existing
}

func (s *Server) searchFallbackResults(ctx context.Context, userID uuid.UUID, query string, mode commands.SearchMode, limit int) ([]searchResultResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	results := make([]searchResultResponse, 0, limit)
	if mode != commands.SearchModeGlobalOnly {
		words, err := s.words.ListByUser(ctx, userID)
		if err != nil {
			return nil, err
		}
		for _, word := range words {
			score, ok := textMatchScore(query, word.Word, word.Translation, word.Explanation, word.Topic, word.UserNote)
			if !ok {
				continue
			}
			item := toWordSearchResultResponse(word, score)
			results = append(results, item)
			if len(results) >= limit {
				return results, nil
			}
		}
	}
	return results, nil
}

func textMatchScore(query string, values ...string) (float64, bool) {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return 1, true
	}
	haystack := strings.ToLower(strings.Join(values, " "))
	if strings.Contains(haystack, query) {
		return 0.99, true
	}
	queryParts := strings.Fields(query)
	if len(queryParts) == 0 {
		return 1, true
	}
	matches := 0
	for _, part := range queryParts {
		if strings.Contains(haystack, part) {
			matches++
		}
	}
	if matches == 0 {
		return 0, false
	}
	return 0.55 + 0.4*float64(matches)/float64(len(queryParts)), true
}

func (s *Server) generateConfiguredExercise(ctx context.Context, userID uuid.UUID, req generateExerciseRequest) (domainexercise.Exercise, word_entry.WordEntry, error) {
	mode := normalizeExerciseMode(req.Mode)
	if mode == "mixed" {
		modes := []string{string(domainexercise.TypeTranslation), string(domainexercise.TypeMakeSentence), "audition"}
		mode = modes[rand.IntN(len(modes))]
	}

	word, err := s.exerciseCandidate(ctx, userID, req.Source, req.Difficulty)
	if err != nil {
		return domainexercise.Exercise{}, word_entry.WordEntry{}, err
	}
	level := strings.TrimSpace(req.Difficulty)
	if level == "" {
		level = word.Level
	}

	switch mode {
	case string(domainexercise.TypeMakeSentence):
		question := fmt.Sprintf("Составьте английское предложение со словом: %q", word.Word)
		if word.Translation != "" {
			question += " (" + word.Translation + ")"
		}
		ex := domainexercise.New(
			domainexercise.TypeMakeSentence,
			question,
			word.Word,
			[]string{},
			"Use the target word naturally in a complete English sentence.",
			word.Topic,
			level,
			&word.ID,
			services.EntityTypeWordEntry,
		)
		return ex, word, nil
	case "audition":
		ex := domainexercise.New(
			domainexercise.Type("audition"),
			"Прослушайте аудиозапись и напишите услышанное английское слово.",
			word.Word,
			[]string{},
			"Listen and type the target English word.",
			word.Topic,
			level,
			&word.ID,
			services.EntityTypeWordEntry,
		)
		return ex, word, nil
	default:
		question := "Переведите слово на английский: " + word.Translation
		correctAnswer := word.Word
		if strings.TrimSpace(word.Translation) == "" {
			question = "Переведите слово на русский: " + word.Word
			correctAnswer = word.Translation
		}
		ex := domainexercise.New(
			domainexercise.TypeTranslation,
			question,
			correctAnswer,
			[]string{},
			word.Explanation,
			word.Topic,
			level,
			&word.ID,
			services.EntityTypeWordEntry,
		)
		return ex, word, nil
	}
}

func (s *Server) exerciseCandidate(ctx context.Context, userID uuid.UUID, source, difficulty string) (word_entry.WordEntry, error) {
	source = strings.TrimSpace(source)
	var candidates []word_entry.WordEntry
	if source != "global" {
		candidates = append(candidates, s.personalExerciseCandidates(ctx, userID)...)
	}
	if source != "personal" {
		candidates = append(candidates, s.globalExerciseCandidates(ctx)...)
	}
	candidates = filterExerciseCandidates(candidates, difficulty)
	if len(candidates) == 0 {
		return word_entry.WordEntry{}, fmt.Errorf("no words available for exercise")
	}
	return candidates[rand.IntN(len(candidates))], nil
}

func (s *Server) personalExerciseCandidates(ctx context.Context, userID uuid.UUID) []word_entry.WordEntry {
	if repo, ok := s.words.(wordExerciseStore); ok {
		if words, err := repo.ListExerciseCandidates(ctx, userID, 30); err == nil {
			return words
		}
	}
	words, err := s.words.ListByUser(ctx, userID)
	if err != nil {
		return nil
	}
	return words
}

func (s *Server) globalExerciseCandidates(ctx context.Context) []word_entry.WordEntry {
	return s.globalExerciseCandidatesWithLimit(ctx, 30)
}

func (s *Server) globalExerciseCandidatesWithLimit(ctx context.Context, limit int) []word_entry.WordEntry {
	repo, ok := s.lexical.(lexicalExerciseStore)
	if !ok {
		return nil
	}
	items, err := repo.ListExerciseCandidates(ctx, limit)
	if err != nil {
		return nil
	}
	words := make([]word_entry.WordEntry, 0, len(items))
	for _, item := range items {
		words = append(words, word_entry.WordEntry{
			ID:          item.ID,
			Word:        item.Text,
			Translation: item.Translation,
			Explanation: item.Explanation,
			Example:     item.Example,
			Level:       item.Level,
			Topic:       item.Topic,
			CreatedAt:   item.CreatedAt,
			UpdatedAt:   item.CreatedAt,
		})
	}
	return words
}

func filterExerciseCandidates(candidates []word_entry.WordEntry, difficulty string) []word_entry.WordEntry {
	filtered := make([]word_entry.WordEntry, 0, len(candidates))
	difficulty = strings.TrimSpace(difficulty)
	for _, candidate := range candidates {
		if strings.TrimSpace(candidate.Word) == "" {
			continue
		}
		if difficulty != "" && candidate.Level != "" && !strings.EqualFold(candidate.Level, difficulty) {
			continue
		}
		filtered = append(filtered, candidate)
	}
	if len(filtered) > 0 || difficulty == "" {
		return filtered
	}
	for _, candidate := range candidates {
		if strings.TrimSpace(candidate.Word) != "" {
			filtered = append(filtered, candidate)
		}
	}
	return filtered
}

func normalizeExerciseMode(mode string) string {
	switch strings.TrimSpace(mode) {
	case string(domainexercise.TypeTranslation), string(domainexercise.TypeMakeSentence), "audition", "mixed":
		return strings.TrimSpace(mode)
	default:
		return "mixed"
	}
}

func (s *Server) userFromRequest(w http.ResponseWriter, r *http.Request) (*postgres.User, bool) {
	telegramUserID := s.defaultTelegramUserID
	if value := strings.TrimSpace(r.Header.Get("X-Telegram-User-Id")); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			s.writeError(w, http.StatusBadRequest, fmt.Errorf("invalid X-Telegram-User-Id"))
			return nil, false
		}
		telegramUserID = parsed
	}
	user, err := s.users.GetOrCreateByTelegramID(
		r.Context(),
		telegramUserID,
		r.Header.Get("X-Telegram-Username"),
		fallbackString(r.Header.Get("X-Telegram-First-Name"), "Web"),
		r.Header.Get("X-Telegram-Last-Name"),
	)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return nil, false
	}
	return user, true
}

func (s *Server) withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		s.logger.Info("api request", "method", r.Method, "path", r.URL.Path, "duration", time.Since(start))
	})
}

func (s *Server) withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Telegram-User-Id, X-Telegram-Username, X-Telegram-First-Name, X-Telegram-Last-Name")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) writeError(w http.ResponseWriter, status int, err error) {
	if status >= 500 {
		s.logger.Error("api error", "error", err)
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return false
	}
	return true
}

func decodeJSONAllowEmpty(w http.ResponseWriter, r *http.Request, target any) bool {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(target); err != nil {
		if errors.Is(err, io.EOF) {
			return true
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return false
	}
	return true
}

func parseUUIDPathValue(w http.ResponseWriter, r *http.Request, key string) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue(key))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid uuid"})
		return uuid.Nil, false
	}
	return id, true
}

func Run(ctx context.Context, addr string, handler http.Handler, logger *slog.Logger) error {
	if logger == nil {
		logger = slog.Default()
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("shutdown api server", "error", err)
		}
	}()
	logger.Info("api server started", "addr", addr)
	err := server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return ctx.Err()
	}
	return err
}
