package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/app/commands"
	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
	"github.com/k1raz/dictionary-tg/internal/infra/memory"
	"github.com/k1raz/dictionary-tg/internal/infra/postgres"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

func TestServerImportWordsMetricsAndConfiguredExercise(t *testing.T) {
	handler := newTestServer(t).Handler()

	body, contentType := multipartBody(t, "words.txt", "negotiate | вести переговоры | to discuss terms | We need to negotiate terms. | note | B1 | business\n")
	importResponse := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/import/words", body)
	req.Header.Set("Content-Type", contentType)
	handler.ServeHTTP(importResponse, req)
	if importResponse.Code != http.StatusCreated {
		t.Fatalf("import status = %d, body = %s", importResponse.Code, importResponse.Body.String())
	}

	var imported importWordsResponse
	decodeTestJSON(t, importResponse.Body, &imported)
	if imported.Imported != 1 || imported.Skipped != 0 {
		t.Fatalf("unexpected import response: %#v", imported)
	}

	metricsResponse := httptest.NewRecorder()
	handler.ServeHTTP(metricsResponse, httptest.NewRequest(http.MethodGet, "/api/metrics", nil))
	if metricsResponse.Code != http.StatusOK {
		t.Fatalf("metrics status = %d, body = %s", metricsResponse.Code, metricsResponse.Body.String())
	}
	var metrics metricsResponseBody
	decodeTestJSON(t, metricsResponse.Body, &metrics)
	if metrics.LearnedCount != 1 {
		t.Fatalf("learnedCount = %d, want 1", metrics.LearnedCount)
	}

	exerciseRecorder := httptest.NewRecorder()
	handler.ServeHTTP(exerciseRecorder, jsonRequest(http.MethodPost, "/api/exercises/generate", `{"mode":"audition","difficulty":"B1","source":"personal"}`))
	if exerciseRecorder.Code != http.StatusCreated {
		t.Fatalf("exercise status = %d, body = %s", exerciseRecorder.Code, exerciseRecorder.Body.String())
	}
	var exercise exerciseResponse
	decodeTestJSON(t, exerciseRecorder.Body, &exercise)
	if exercise.Type != "audition" {
		t.Fatalf("exercise type = %q, want audition", exercise.Type)
	}
	if exercise.RequiredWord != "negotiate" {
		t.Fatalf("required word = %q, want negotiate", exercise.RequiredWord)
	}
}

func TestServerCheckExerciseUsesConfiguredChecker(t *testing.T) {
	handler := newTestServer(t).Handler()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, jsonRequest(http.MethodPost, "/api/exercises/check", `{"type":"make_sentence","answer":"We negotiate terms today.","correct_answer":"negotiate"}`))
	if response.Code != http.StatusOK {
		t.Fatalf("check status = %d, body = %s", response.Code, response.Body.String())
	}
	var result exerciseResultResponse
	decodeTestJSON(t, response.Body, &result)
	if !strings.Contains(result.Feedback, "llm feedback") {
		t.Fatalf("feedback = %q, want llm feedback merged", result.Feedback)
	}
	if !result.IsCorrect {
		t.Fatalf("is_correct = false, want true")
	}

	metricsRecorder := httptest.NewRecorder()
	handler.ServeHTTP(metricsRecorder, httptest.NewRequest(http.MethodGet, "/api/metrics", nil))
	if metricsRecorder.Code != http.StatusOK {
		t.Fatalf("metrics status = %d, body = %s", metricsRecorder.Code, metricsRecorder.Body.String())
	}
	var metrics metricsResponseBody
	decodeTestJSON(t, metricsRecorder.Body, &metrics)
	if metrics.SentencesComposedCount != 1 {
		t.Fatalf("sentencesComposedCount = %d, want 1", metrics.SentencesComposedCount)
	}
	if metrics.CorrectAnswersCount != 1 || metrics.IncorrectAnswersCount != 0 {
		t.Fatalf("answer metrics = %d/%d, want 1/0", metrics.CorrectAnswersCount, metrics.IncorrectAnswersCount)
	}

}

func TestServerSearchReturnsPersonalWordsWithoutVectorMatch(t *testing.T) {
	handler := newTestServer(t).Handler()

	body, contentType := multipartBody(t, "words.txt", "hello | привет | greeting | Hello there. | note | A1 | dialogue\n")
	importResponse := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/import/words", body)
	req.Header.Set("Content-Type", contentType)
	handler.ServeHTTP(importResponse, req)
	if importResponse.Code != http.StatusCreated {
		t.Fatalf("import status = %d, body = %s", importResponse.Code, importResponse.Body.String())
	}

	searchResponse := httptest.NewRecorder()
	handler.ServeHTTP(searchResponse, httptest.NewRequest(http.MethodGet, "/api/search?q=&mode=user_only&limit=20", nil))
	if searchResponse.Code != http.StatusOK {
		t.Fatalf("search status = %d, body = %s", searchResponse.Code, searchResponse.Body.String())
	}

	var results []searchResultResponse
	decodeTestJSON(t, searchResponse.Body, &results)
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1: %#v", len(results), results)
	}
	if results[0].Word != "hello" || results[0].Source != "personal" {
		t.Fatalf("unexpected search result: %#v", results[0])
	}
}

func TestServerLikeLexicalItemSavesPersonalWord(t *testing.T) {
	server := newTestServer(t)
	handler := server.Handler()
	item, err := server.lexical.GetByText(context.Background(), "mitigate")
	if err != nil {
		t.Fatalf("get lexical item: %v", err)
	}

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/lexical/"+item.ID.String()+"/like", nil))
	if response.Code != http.StatusCreated {
		t.Fatalf("like status = %d, body = %s", response.Code, response.Body.String())
	}

	var liked likeLexicalResponse
	decodeTestJSON(t, response.Body, &liked)
	if liked.Word.Word != "mitigate" || liked.Word.Translation != "смягчать" {
		t.Fatalf("unexpected liked word: %#v", liked)
	}

	duplicateResponse := httptest.NewRecorder()
	handler.ServeHTTP(duplicateResponse, httptest.NewRequest(http.MethodPost, "/api/lexical/"+item.ID.String()+"/like", nil))
	if duplicateResponse.Code != http.StatusOK {
		t.Fatalf("duplicate like status = %d, body = %s", duplicateResponse.Code, duplicateResponse.Body.String())
	}
	var duplicate likeLexicalResponse
	decodeTestJSON(t, duplicateResponse.Body, &duplicate)
	if !duplicate.AlreadyExists {
		t.Fatalf("already_exists = false, want true")
	}
}

func TestServerLearnNewGeneratesOptionsAndSavesAnswer(t *testing.T) {
	server := newTestServer(t)
	handler := server.Handler()

	generateResponse := httptest.NewRecorder()
	handler.ServeHTTP(generateResponse, jsonRequest(http.MethodPost, "/api/learn-new/generate", `{"count":1,"difficulty":"B1","topic":"business"}`))
	if generateResponse.Code != http.StatusCreated {
		t.Fatalf("generate learn new status = %d, body = %s", generateResponse.Code, generateResponse.Body.String())
	}

	var session learnNewSessionResponse
	decodeTestJSON(t, generateResponse.Body, &session)
	if len(session.Items) != 1 {
		t.Fatalf("generated items = %d, want 1: %#v", len(session.Items), session)
	}
	if len(session.Items[0].Options) != 3 {
		t.Fatalf("options = %d, want 3: %#v", len(session.Items[0].Options), session.Items[0].Options)
	}
	assertRealLearnNewOptions(t, session.Items...)

	var correctOption learnNewOptionResponse
	for _, option := range session.Items[0].Options {
		if option.Kind == "correct" {
			correctOption = option
			break
		}
	}
	if correctOption.ID == "" {
		t.Fatalf("correct option not found: %#v", session.Items[0].Options)
	}

	answerPayload, err := json.Marshal(learnNewAnswerRequest{
		LexicalItemID:       session.Items[0].ID,
		SelectedTranslation: correctOption.Translation,
	})
	if err != nil {
		t.Fatalf("marshal answer payload: %v", err)
	}
	answerResponse := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/learn-new/answer", bytes.NewReader(answerPayload))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(answerResponse, req)
	if answerResponse.Code != http.StatusOK {
		t.Fatalf("learn new answer status = %d, body = %s", answerResponse.Code, answerResponse.Body.String())
	}

	var answer learnNewAnswerResponse
	decodeTestJSON(t, answerResponse.Body, &answer)
	if !answer.IsCorrect {
		t.Fatalf("is_correct = false, want true")
	}
	if answer.Word.Word != session.Items[0].Word || answer.Word.Translation != session.Items[0].Translation {
		t.Fatalf("unexpected saved word: %#v, item: %#v", answer.Word, session.Items[0])
	}

	metricsRecorder := httptest.NewRecorder()
	handler.ServeHTTP(metricsRecorder, httptest.NewRequest(http.MethodGet, "/api/metrics", nil))
	if metricsRecorder.Code != http.StatusOK {
		t.Fatalf("metrics status = %d, body = %s", metricsRecorder.Code, metricsRecorder.Body.String())
	}
	var metrics metricsResponseBody
	decodeTestJSON(t, metricsRecorder.Body, &metrics)
	if metrics.CorrectAnswersCount != 1 || metrics.IncorrectAnswersCount != 0 {
		t.Fatalf("answer metrics = %d/%d, want 1/0", metrics.CorrectAnswersCount, metrics.IncorrectAnswersCount)
	}

	nextGenerateResponse := httptest.NewRecorder()
	handler.ServeHTTP(nextGenerateResponse, jsonRequest(http.MethodPost, "/api/learn-new/generate", `{"count":3,"difficulty":"B1","topic":"business"}`))
	if nextGenerateResponse.Code != http.StatusCreated {
		t.Fatalf("next generate learn new status = %d, body = %s", nextGenerateResponse.Code, nextGenerateResponse.Body.String())
	}
	var nextSession learnNewSessionResponse
	decodeTestJSON(t, nextGenerateResponse.Body, &nextSession)
	assertRealLearnNewOptions(t, nextSession.Items...)
	for _, item := range nextSession.Items {
		if item.ID == session.Items[0].ID || item.Word == session.Items[0].Word {
			t.Fatalf("learned word was generated again: first=%#v next=%#v", session.Items[0], nextSession.Items)
		}
	}
}

func TestServerCompleteExamIncrementsMetrics(t *testing.T) {
	handler := newTestServer(t).Handler()

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, jsonRequest(http.MethodPost, "/api/exams/completed", `{"title":"Test exam","mode":"mixed","questions_count":3}`))
	if response.Code != http.StatusCreated {
		t.Fatalf("complete exam status = %d, body = %s", response.Code, response.Body.String())
	}

	metricsRecorder := httptest.NewRecorder()
	handler.ServeHTTP(metricsRecorder, httptest.NewRequest(http.MethodGet, "/api/metrics", nil))
	if metricsRecorder.Code != http.StatusOK {
		t.Fatalf("metrics status = %d, body = %s", metricsRecorder.Code, metricsRecorder.Body.String())
	}
	var metrics metricsResponseBody
	decodeTestJSON(t, metricsRecorder.Body, &metrics)
	if metrics.ExamsCompletedCount != 1 {
		t.Fatalf("examsCompletedCount = %d, want 1", metrics.ExamsCompletedCount)
	}
}

func newTestServer(t *testing.T) *Server {
	t.Helper()

	store := memory.NewStore()
	words := memory.NewWordRepository(store)
	lexicalItems := memory.NewLexicalItemRepository(store)
	exercises := memory.NewExerciseRepository(store)
	reviews := memory.NewReviewRepository(store)
	embedder := memory.NewEmbeddingService()
	vector := memory.NewVectorIndex()
	userID := uuid.New()

	seedItems := []lexical.LexicalItem{
		lexical.New("mitigate", "смягчать", "make less severe", "We can mitigate the risk.", "B1", "business", nil),
		lexical.New("negotiate", "вести переговоры", "to discuss terms", "They negotiate the contract.", "B1", "business", nil),
		lexical.New("invoice", "счет", "a payment request", "The invoice is overdue.", "B1", "business", nil),
		lexical.New("apple", "яблоко", "a fruit", "She eats an apple.", "A1", "food", nil),
	}
	for _, item := range seedItems {
		if err := lexicalItems.Save(context.Background(), item); err != nil {
			t.Fatalf("save lexical item: %v", err)
		}
	}

	addWord := commands.NewAddWordUseCase(words, embedder, vector).WithLexicalItems(lexicalItems)
	searchWords := commands.NewSearchWordsUseCase(words, embedder, vector).WithLexicalItems(lexicalItems)
	reviewWord := commands.NewReviewWordUseCase(reviews)

	return NewServer(
		fakeUserStore{userID: userID},
		words,
		lexicalItems,
		exercises,
		newFakeAnswerStore(),
		newFakeExamStore(),
		reviews,
		vector,
		addWord,
		searchWords,
		reviewWord,
		Config{
			DefaultTelegramUserID: 1,
			Checker:               fakeChecker{},
			Logger:                slog.New(slog.NewTextHandler(io.Discard, nil)),
		},
	)
}

type fakeUserStore struct {
	userID uuid.UUID
}

func (s fakeUserStore) GetOrCreateByTelegramID(ctx context.Context, telegramUserID int64, username, firstName, lastName string) (*postgres.User, error) {
	return &postgres.User{
		ID:             s.userID,
		TelegramUserID: telegramUserID,
		Username:       username,
		FirstName:      firstName,
		LastName:       lastName,
	}, nil
}

type fakeChecker struct{}

func (fakeChecker) CheckSentenceExercise(ctx context.Context, input ports.SentenceExerciseCheckInput) (*ports.SentenceExerciseCheckResult, error) {
	return &ports.SentenceExerciseCheckResult{
		IsCorrect:       true,
		GrammarOK:       true,
		UsesWords:       true,
		Feedback:        "llm feedback",
		AdvancedVariant: "We can negotiate the terms today.",
		AnswerLevel:     "B2",
	}, nil
}

type fakeAnswerStore struct {
	correct   map[string]int
	incorrect map[string]int
}

func newFakeAnswerStore() *fakeAnswerStore {
	return &fakeAnswerStore{
		correct:   make(map[string]int),
		incorrect: make(map[string]int),
	}
}

func (s *fakeAnswerStore) Save(ctx context.Context, userID, exerciseID uuid.UUID, exerciseType string, isCorrect bool) error {
	if isCorrect {
		s.correct[userID.String()+":"+exerciseType]++
	} else {
		s.incorrect[userID.String()+":"+exerciseType]++
	}
	return nil
}

func (s *fakeAnswerStore) CountCorrectByUserAndType(ctx context.Context, userID uuid.UUID, exerciseType string) (int, error) {
	return s.correct[userID.String()+":"+exerciseType], nil
}

func (s *fakeAnswerStore) CountByUserAndCorrect(ctx context.Context, userID uuid.UUID, isCorrect bool) (int, error) {
	count := 0
	suffix := ":"
	source := s.incorrect
	if isCorrect {
		source = s.correct
	}
	for key, value := range source {
		if strings.HasPrefix(key, userID.String()+suffix) {
			count += value
		}
	}
	return count, nil
}

type fakeExamStore struct {
	counts map[string]int
}

func newFakeExamStore() *fakeExamStore {
	return &fakeExamStore{counts: make(map[string]int)}
}

func (s *fakeExamStore) SaveCompleted(ctx context.Context, userID uuid.UUID, title, mode string, questionsCount int) error {
	s.counts[userID.String()]++
	return nil
}

func (s *fakeExamStore) CountCompletedByUser(ctx context.Context, userID uuid.UUID) (int, error) {
	return s.counts[userID.String()], nil
}

type metricsResponseBody struct {
	ActiveDays             int `json:"activeDays"`
	ReviewedCount          int `json:"reviewedCount"`
	LearnedCount           int `json:"learnedCount"`
	SentencesComposedCount int `json:"sentencesComposedCount"`
	ExamsCompletedCount    int `json:"examsCompletedCount"`
	CorrectAnswersCount    int `json:"correctAnswersCount"`
	IncorrectAnswersCount  int `json:"incorrectAnswersCount"`
}

func multipartBody(t *testing.T, filename, content string) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	if err := writer.WriteField("topic", "business"); err != nil {
		t.Fatalf("write topic field: %v", err)
	}
	file, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := file.Write([]byte(content)); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	return body, writer.FormDataContentType()
}

func jsonRequest(method, target, body string) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func decodeTestJSON(t *testing.T, reader *bytes.Buffer, target any) {
	t.Helper()
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		t.Fatalf("decode json: %v", err)
	}
}

func assertRealLearnNewOptions(t *testing.T, items ...learnNewItemResponse) {
	t.Helper()
	for _, item := range items {
		seen := make(map[string]struct{}, len(item.Options))
		for _, option := range item.Options {
			if option.Translation == "неточный перевод" || option.Translation == "другое значение" {
				t.Fatalf("generic fallback option generated for item %#v: %#v", item, item.Options)
			}
			key := normalizeAnswer(option.Translation)
			if _, ok := seen[key]; ok {
				t.Fatalf("duplicate option generated for item %#v: %#v", item, item.Options)
			}
			seen[key] = struct{}{}
		}
	}
}
