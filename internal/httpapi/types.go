package httpapi

import (
	"strings"
	"time"

	"github.com/k1raz/dictionary-tg/internal/app/commands"
	"github.com/k1raz/dictionary-tg/internal/domain/exercise"
	"github.com/k1raz/dictionary-tg/internal/domain/review"
	"github.com/k1raz/dictionary-tg/internal/domain/word_entry"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

type addWordRequest struct {
	Word        string `json:"word"`
	Translation string `json:"translation"`
	Explanation string `json:"explanation"`
	Example     string `json:"example"`
	UserNote    string `json:"user_note"`
	Level       string `json:"level"`
	Topic       string `json:"topic"`
}

type updateWordRequest struct {
	Translation *string `json:"translation"`
	Explanation *string `json:"explanation"`
	Example     *string `json:"example"`
	UserNote    *string `json:"user_note"`
	Level       *string `json:"level"`
	Topic       *string `json:"topic"`
}

type wordResponse struct {
	ID          string         `json:"id"`
	Word        string         `json:"word"`
	Translation string         `json:"translation"`
	Explanation string         `json:"explanation"`
	Example     string         `json:"example"`
	UserNote    string         `json:"user_note"`
	Level       string         `json:"level"`
	Topic       string         `json:"topic"`
	Status      string         `json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	Similar     []wordResponse `json:"similar,omitempty"`
}

type searchResultResponse struct {
	ID          string  `json:"id"`
	Word        string  `json:"word"`
	Translation string  `json:"translation"`
	Explanation string  `json:"explanation"`
	Example     string  `json:"example"`
	Level       string  `json:"level"`
	Topic       string  `json:"topic"`
	Source      string  `json:"source"`
	Score       float64 `json:"score"`
	Status      string  `json:"status,omitempty"`
	UserNote    string  `json:"user_note,omitempty"`
	CreatedAt   string  `json:"created_at,omitempty"`
	UpdatedAt   string  `json:"updated_at,omitempty"`
}

type exerciseResponse struct {
	ID            string `json:"id"`
	Type          string `json:"type"`
	Question      string `json:"question"`
	RequiredWord  string `json:"required_word"`
	Translation   string `json:"translation"`
	Topic         string `json:"topic"`
	Level         string `json:"level"`
	CorrectAnswer string `json:"correct_answer"`
}

type checkExerciseRequest struct {
	ExerciseID    string `json:"exercise_id"`
	Type          string `json:"type"`
	Answer        string `json:"answer"`
	RequiredWord  string `json:"required_word"`
	CorrectAnswer string `json:"correct_answer"`
}

type exerciseResultResponse struct {
	IsCorrect           bool   `json:"is_correct"`
	RequiredWord        string `json:"required_word"`
	UsesWords           bool   `json:"uses_words"`
	GrammarOK           bool   `json:"grammar_ok"`
	AnswerLevel         string `json:"answer_level"`
	Feedback            string `json:"feedback"`
	Correction          string `json:"correction"`
	AdvancedVariant     string `json:"advanced_variant"`
	AcceptedAlternative string `json:"accepted_alternative"`
}

type reviewResponse struct {
	ID             string     `json:"id"`
	WordID         string     `json:"word_id"`
	DueAt          time.Time  `json:"due_at"`
	EaseFactor     float64    `json:"ease_factor"`
	Interval       int        `json:"interval"`
	Repetitions    int        `json:"repetitions"`
	LastReviewedAt *time.Time `json:"last_reviewed_at,omitempty"`
}

type reviewQueueItemResponse struct {
	ID             string       `json:"id"`
	ReviewID       string       `json:"review_id"`
	WordID         string       `json:"word_id"`
	DueAt          time.Time    `json:"due_at"`
	EaseFactor     float64      `json:"ease_factor"`
	Interval       int          `json:"interval"`
	Repetitions    int          `json:"repetitions"`
	LastReviewedAt *time.Time   `json:"last_reviewed_at,omitempty"`
	Word           wordResponse `json:"word"`
}

type scoreReviewRequest struct {
	Score string `json:"score"`
}

type generateExerciseRequest struct {
	Mode       string `json:"mode"`
	Difficulty string `json:"difficulty"`
	Source     string `json:"source"`
}

type completeExamRequest struct {
	Title          string `json:"title"`
	Mode           string `json:"mode"`
	QuestionsCount int    `json:"questions_count"`
}

type learnNewGenerateRequest struct {
	Count      int    `json:"count"`
	Difficulty string `json:"difficulty"`
	Topic      string `json:"topic"`
}

type learnNewSessionResponse struct {
	Items []learnNewItemResponse `json:"items"`
}

type learnNewItemResponse struct {
	ID          string                   `json:"id"`
	Word        string                   `json:"word"`
	Translation string                   `json:"translation"`
	Explanation string                   `json:"explanation"`
	Example     string                   `json:"example"`
	Level       string                   `json:"level"`
	Topic       string                   `json:"topic"`
	Options     []learnNewOptionResponse `json:"options"`
}

type learnNewOptionResponse struct {
	ID          string `json:"id"`
	Translation string `json:"translation"`
	Kind        string `json:"kind"`
}

type learnNewAnswerRequest struct {
	LexicalItemID       string `json:"lexical_item_id"`
	SelectedTranslation string `json:"selected_translation"`
	TimedOut            bool   `json:"timed_out"`
}

type learnNewAnswerResponse struct {
	IsCorrect     bool         `json:"is_correct"`
	Word          wordResponse `json:"word"`
	AlreadyExists bool         `json:"already_exists"`
}

type importWordsResponse struct {
	Imported int            `json:"imported"`
	Skipped  int            `json:"skipped"`
	Words    []wordResponse `json:"words"`
	Errors   []string       `json:"errors,omitempty"`
}

type likeLexicalResponse struct {
	Word          wordResponse `json:"word"`
	AlreadyExists bool         `json:"already_exists"`
}

type metricsResponse struct {
	ActiveDays             int `json:"activeDays"`
	ReviewedCount          int `json:"reviewedCount"`
	LearnedCount           int `json:"learnedCount"`
	SentencesComposedCount int `json:"sentencesComposedCount"`
	ExamsCompletedCount    int `json:"examsCompletedCount"`
	CorrectAnswersCount    int `json:"correctAnswersCount"`
	IncorrectAnswersCount  int `json:"incorrectAnswersCount"`
}

func toWordResponse(word word_entry.WordEntry, similar []ports.VectorSearchResult) wordResponse {
	response := wordResponse{
		ID:          word.ID.String(),
		Word:        word.Word,
		Translation: word.Translation,
		Explanation: word.Explanation,
		Example:     word.Example,
		UserNote:    word.UserNote,
		Level:       word.Level,
		Topic:       word.Topic,
		Status:      wordStatus(word),
		CreatedAt:   word.CreatedAt,
		UpdatedAt:   word.UpdatedAt,
	}
	if len(similar) > 0 {
		response.Similar = make([]wordResponse, 0, len(similar))
		for _, result := range similar {
			response.Similar = append(response.Similar, wordResponse{
				ID:          result.EntityID.String(),
				Word:        result.Metadata["word"],
				Translation: result.Metadata["translation"],
				Explanation: result.Metadata["explanation"],
				Example:     result.Metadata["example"],
				UserNote:    result.Metadata["user_note"],
				Level:       result.Metadata["level"],
				Topic:       result.Metadata["topic"],
				Status:      "complete",
			})
		}
	}
	return response
}

func toSearchResultResponse(result commands.SearchWordResult) searchResultResponse {
	if result.Word != nil {
		return toWordSearchResultResponse(*result.Word, result.Vector.Score)
	}
	if result.LexicalItem != nil {
		return searchResultResponse{
			ID:          result.LexicalItem.ID.String(),
			Word:        result.LexicalItem.Text,
			Translation: result.LexicalItem.Translation,
			Explanation: result.LexicalItem.Explanation,
			Example:     result.LexicalItem.Example,
			Level:       result.LexicalItem.Level,
			Topic:       result.LexicalItem.Topic,
			Source:      "global",
			Score:       result.Vector.Score,
		}
	}
	return searchResultResponse{}
}

func toWordSearchResultResponse(word word_entry.WordEntry, score float64) searchResultResponse {
	return searchResultResponse{
		ID:          word.ID.String(),
		Word:        word.Word,
		Translation: word.Translation,
		Explanation: word.Explanation,
		Example:     word.Example,
		Level:       word.Level,
		Topic:       word.Topic,
		Source:      "personal",
		Score:       score,
		Status:      wordStatus(word),
		UserNote:    word.UserNote,
		CreatedAt:   word.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   word.UpdatedAt.Format(time.RFC3339),
	}
}

func toExerciseResponse(ex exercise.Exercise, words []word_entry.WordEntry) exerciseResponse {
	translation := ""
	if len(words) > 0 {
		translation = words[0].Translation
	}
	return exerciseResponse{
		ID:            ex.ID.String(),
		Type:          string(ex.Type),
		Question:      ex.Question,
		RequiredWord:  ex.CorrectAnswer,
		Translation:   translation,
		Topic:         ex.Topic,
		Level:         ex.Level,
		CorrectAnswer: ex.CorrectAnswer,
	}
}

func toReviewResponse(item review.ReviewItem) reviewResponse {
	return reviewResponse{
		ID:             item.ID.String(),
		WordID:         item.EntityID.String(),
		DueAt:          item.DueAt,
		EaseFactor:     item.EaseFactor,
		Interval:       item.Interval,
		Repetitions:    item.Repetitions,
		LastReviewedAt: item.LastReviewedAt,
	}
}

func toReviewQueueItemResponse(item review.ReviewItem, word word_entry.WordEntry) reviewQueueItemResponse {
	return reviewQueueItemResponse{
		ID:             item.ID.String(),
		ReviewID:       item.ID.String(),
		WordID:         item.EntityID.String(),
		DueAt:          item.DueAt,
		EaseFactor:     item.EaseFactor,
		Interval:       item.Interval,
		Repetitions:    item.Repetitions,
		LastReviewedAt: item.LastReviewedAt,
		Word:           toWordResponse(word, nil),
	}
}

func applyWordPatch(word *word_entry.WordEntry, req updateWordRequest) {
	if req.Translation != nil {
		word.Translation = strings.TrimSpace(*req.Translation)
	}
	if req.Explanation != nil {
		word.Explanation = strings.TrimSpace(*req.Explanation)
	}
	if req.Example != nil {
		word.Example = strings.TrimSpace(*req.Example)
	}
	if req.UserNote != nil {
		word.UserNote = strings.TrimSpace(*req.UserNote)
	}
	if req.Level != nil {
		word.Level = strings.TrimSpace(*req.Level)
	}
	if req.Topic != nil {
		word.Topic = strings.TrimSpace(*req.Topic)
	}
	word.UpdatedAt = time.Now().UTC()
}

func wordStatus(word word_entry.WordEntry) string {
	if strings.TrimSpace(word.Translation) == "" ||
		strings.TrimSpace(word.Explanation) == "" ||
		strings.TrimSpace(word.Example) == "" ||
		strings.TrimSpace(word.Level) == "" ||
		strings.TrimSpace(word.Topic) == "" {
		return "enriching"
	}
	return "complete"
}

func scoreReview(item *review.ReviewItem, score string) {
	now := time.Now().UTC()
	item.LastReviewedAt = &now
	item.ReminderSentAt = nil
	item.Repetitions++
	switch score {
	case "easy":
		item.Interval = 7
		item.EaseFactor += 0.15
	case "good":
		item.Interval = 3
	case "hard":
		item.Interval = 1
		item.EaseFactor -= 0.1
	default:
		item.Interval = 0
		item.EaseFactor -= 0.2
	}
	if item.EaseFactor < 1.3 {
		item.EaseFactor = 1.3
	}
	if item.Interval == 0 {
		item.DueAt = now.Add(10 * time.Minute)
		return
	}
	item.DueAt = now.Add(time.Duration(item.Interval) * 24 * time.Hour)
}

func normalizeAnswer(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(value), " "))
}

func translationFeedback(ok bool) string {
	if ok {
		return "Ответ совпадает с правильным вариантом."
	}
	return "Ответ не совпал с правильным вариантом."
}

func correctionForAnswer(ok bool, correctAnswer string) string {
	if ok {
		return ""
	}
	return "Правильный ответ: " + correctAnswer
}

func fallbackFeedback(value string, ok bool) string {
	if strings.TrimSpace(value) != "" {
		return value
	}
	if ok {
		return "Предложение принято."
	}
	return "Проверь, что ответ содержит целевое слово и выглядит как полное английское предложение."
}

func fallbackString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
