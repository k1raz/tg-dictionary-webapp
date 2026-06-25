package commands

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/domain/exercise"
	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
	"github.com/k1raz/dictionary-tg/internal/domain/text_chunk"
	"github.com/k1raz/dictionary-tg/internal/domain/word_entry"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

type GenerateSentenceExerciseUseCase struct {
	exercises  ports.ExerciseRepository
	words      ports.WordRepository
	lexical    ports.LexicalItemRepository
	chunks     ports.TextChunkRepository
	translator ports.TextTranslator
}

type GenerateSentenceExerciseInput struct {
	UserID uuid.UUID
}

type GenerateSentenceExerciseOutput struct {
	Exercise exercise.Exercise
	Words    []word_entry.WordEntry
}

type wordExerciseCandidates interface {
	ListExerciseCandidates(ctx context.Context, userID uuid.UUID, limit int) ([]word_entry.WordEntry, error)
}

type lexicalExerciseCandidates interface {
	ListExerciseCandidates(ctx context.Context, limit int) ([]lexical.LexicalItem, error)
}

type textChunkExerciseCandidates interface {
	ListExerciseCandidates(ctx context.Context, limit int) ([]text_chunk.TextChunk, error)
}

func NewGenerateSentenceExerciseUseCase(exercises ports.ExerciseRepository, words ports.WordRepository) *GenerateSentenceExerciseUseCase {
	return &GenerateSentenceExerciseUseCase{exercises: exercises, words: words}
}

func (uc *GenerateSentenceExerciseUseCase) WithLexicalItems(lexical ports.LexicalItemRepository) *GenerateSentenceExerciseUseCase {
	uc.lexical = lexical
	return uc
}

func (uc *GenerateSentenceExerciseUseCase) WithTextChunks(chunks ports.TextChunkRepository) *GenerateSentenceExerciseUseCase {
	uc.chunks = chunks
	return uc
}

func (uc *GenerateSentenceExerciseUseCase) WithTranslator(translator ports.TextTranslator) *GenerateSentenceExerciseUseCase {
	uc.translator = translator
	return uc
}

func (uc *GenerateSentenceExerciseUseCase) Execute(ctx context.Context, input GenerateSentenceExerciseInput) (*GenerateSentenceExerciseOutput, error) {
	ex, words, err := uc.randomExercise(ctx, input.UserID)
	if err != nil {
		return nil, err
	}
	if err := uc.exercises.Save(ctx, ex); err != nil {
		return nil, err
	}

	return &GenerateSentenceExerciseOutput{Exercise: ex, Words: words}, nil
}

func (uc *GenerateSentenceExerciseUseCase) randomExercise(ctx context.Context, userID uuid.UUID) (exercise.Exercise, []word_entry.WordEntry, error) {
	modes := []func(context.Context, uuid.UUID) (exercise.Exercise, []word_entry.WordEntry, error){
		uc.wordTranslationExercise,
		uc.sentenceTranslationExercise,
		uc.makeSentenceExercise,
	}
	start := randomIndex(len(modes))
	var lastErr error
	for offset := range modes {
		mode := modes[(start+offset)%len(modes)]
		ex, words, err := mode(ctx, userID)
		if err == nil {
			return ex, words, nil
		}
		lastErr = err
	}
	return exercise.Exercise{}, nil, lastErr
}

func (uc *GenerateSentenceExerciseUseCase) makeSentenceExercise(ctx context.Context, userID uuid.UUID) (exercise.Exercise, []word_entry.WordEntry, error) {
	words, err := uc.exerciseWords(ctx, userID, false)
	if err != nil {
		return exercise.Exercise{}, nil, err
	}

	word := words[0]
	question := sentenceQuestionText(russianHint(word))

	return exercise.New(
		exercise.TypeMakeSentence,
		question,
		word.Word,
		[]string{},
		"Use the target meaning naturally in a complete English sentence.",
		word.Topic,
		word.Level,
		nil,
		"word_sentence",
	), []word_entry.WordEntry{word}, nil
}

func (uc *GenerateSentenceExerciseUseCase) wordTranslationExercise(ctx context.Context, userID uuid.UUID) (exercise.Exercise, []word_entry.WordEntry, error) {
	words, err := uc.exerciseWords(ctx, userID, false)
	if err != nil {
		return exercise.Exercise{}, nil, err
	}
	word := words[0]
	if strings.TrimSpace(word.Translation) == "" {
		return exercise.Exercise{}, nil, fmt.Errorf("word translation candidate has empty translation")
	}

	if randomIndex(2) == 0 {
		return exercise.New(
			exercise.TypeTranslation,
			"Переведи слово на русский: "+word.Word,
			word.Translation,
			[]string{},
			"",
			word.Topic,
			word.Level,
			&word.ID,
			"word_translation_en_ru",
		), []word_entry.WordEntry{word}, nil
	}

	return exercise.New(
		exercise.TypeTranslation,
		"Переведи слово на английский: "+word.Translation,
		word.Word,
		[]string{},
		"",
		word.Topic,
		word.Level,
		&word.ID,
		"word_translation_ru_en",
	), []word_entry.WordEntry{word}, nil
}

func (uc *GenerateSentenceExerciseUseCase) sentenceTranslationExercise(ctx context.Context, userID uuid.UUID) (exercise.Exercise, []word_entry.WordEntry, error) {
	if uc.chunks == nil || uc.translator == nil {
		return exercise.Exercise{}, nil, fmt.Errorf("sentence translation dependencies are not configured")
	}
	repo, ok := uc.chunks.(textChunkExerciseCandidates)
	if !ok {
		return exercise.Exercise{}, nil, fmt.Errorf("text chunks do not support exercise candidates")
	}
	candidates, err := repo.ListExerciseCandidates(ctx, 5)
	if err != nil {
		return exercise.Exercise{}, nil, err
	}
	for _, chunk := range candidates {
		text := strings.TrimSpace(chunk.Text)
		if !looksLikeSentence(text) {
			continue
		}
		translation, err := uc.translator.TranslateText(ctx, text, "en", "ru")
		if err != nil || strings.TrimSpace(translation) == "" || strings.EqualFold(strings.TrimSpace(translation), text) {
			continue
		}
		word := wordFromTextChunk(chunk)
		word.Translation = translation
		if randomIndex(2) == 0 {
			return exercise.New(
				exercise.TypeTranslation,
				"Переведи предложение на русский:\n"+text,
				translation,
				[]string{},
				"",
				chunk.Topic,
				chunk.Level,
				&chunk.ID,
				"sentence_translation_en_ru",
			), []word_entry.WordEntry{word}, nil
		}
		return exercise.New(
			exercise.TypeTranslation,
			"Переведи предложение на английский:\n"+translation,
			text,
			[]string{},
			"",
			chunk.Topic,
			chunk.Level,
			&chunk.ID,
			"sentence_translation_ru_en",
		), []word_entry.WordEntry{word}, nil
	}
	return exercise.Exercise{}, nil, fmt.Errorf("no sentence translation candidates")
}

func (uc *GenerateSentenceExerciseUseCase) exerciseWords(ctx context.Context, userID uuid.UUID, allowChunks bool) ([]word_entry.WordEntry, error) {
	if allowChunks && uc.chunks != nil {
		if repo, ok := uc.chunks.(textChunkExerciseCandidates); ok {
			candidates, err := repo.ListExerciseCandidates(ctx, 5)
			if err == nil && len(candidates) > 0 {
				return []word_entry.WordEntry{wordFromTextChunk(candidates[0])}, nil
			}
		}
	}

	words := make([]word_entry.WordEntry, 0, 16)
	if repo, ok := uc.words.(wordExerciseCandidates); ok {
		candidates, err := repo.ListExerciseCandidates(ctx, userID, 10)
		if err == nil && len(candidates) > 0 {
			for _, candidate := range candidates {
				words = append(words, normalizeWordEntry(candidate))
			}
		}
	}

	if uc.lexical != nil {
		if repo, ok := uc.lexical.(lexicalExerciseCandidates); ok {
			candidates, err := repo.ListExerciseCandidates(ctx, 20)
			if err == nil {
				for _, item := range candidates {
					words = append(words, wordFromLexical(item))
				}
			}
		}
	}

	words = shuffleWords(dedupeWords(words))
	if len(words) > 0 {
		return words, nil
	}

	oldest, newest, err := uc.words.OldestAndNewestByUser(ctx, userID)
	if err == nil {
		words := []word_entry.WordEntry{normalizeWordEntry(*oldest)}
		if newest.ID != oldest.ID {
			words = append(words, normalizeWordEntry(*newest))
		}
		return dedupeWords(words), nil
	}

	if uc.lexical == nil {
		return nil, err
	}

	globalOldest, globalNewest, globalErr := uc.lexical.OldestAndNewest(ctx)
	if globalErr != nil {
		return nil, globalErr
	}

	fallback := []word_entry.WordEntry{wordFromLexical(*globalOldest)}
	if globalNewest.ID != globalOldest.ID {
		fallback = append(fallback, wordFromLexical(*globalNewest))
	}
	return shuffleWords(dedupeWords(fallback)), nil
}

func looksLikeSentence(value string) bool {
	value = strings.TrimSpace(value)
	return len(value) >= 20 && strings.Contains(value, " ")
}

func randomIndex(n int) int {
	if n <= 1 {
		return 0
	}
	value, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return 0
	}
	return int(value.Int64())
}

func shuffleWords(words []word_entry.WordEntry) []word_entry.WordEntry {
	for idx := len(words) - 1; idx > 0; idx-- {
		swapWith := randomIndex(idx + 1)
		words[idx], words[swapWith] = words[swapWith], words[idx]
	}
	return words
}

func wordFromTextChunk(chunk text_chunk.TextChunk) word_entry.WordEntry {
	return word_entry.WordEntry{
		ID:        chunk.ID,
		Word:      strings.TrimSpace(chunk.Text),
		Example:   chunk.Text,
		Level:     chunk.Level,
		Topic:     chunk.Topic,
		CreatedAt: chunk.CreatedAt,
		UpdatedAt: chunk.CreatedAt,
	}
}

func wordFromLexical(item lexical.LexicalItem) word_entry.WordEntry {
	return word_entry.WordEntry{
		ID:          item.ID,
		Word:        normalizeTargetWord(item.Text),
		Translation: item.Translation,
		Explanation: item.Explanation,
		Example:     item.Example,
		Level:       item.Level,
		Topic:       item.Topic,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.CreatedAt,
	}
}

func normalizeWordEntry(word word_entry.WordEntry) word_entry.WordEntry {
	normalized := normalizeTargetWord(word.Word)
	if normalized != strings.ToLower(strings.TrimSpace(word.Word)) {
		word.Translation = ""
		word.Explanation = ""
	}
	word.Word = normalized
	return word
}

func normalizeTargetWord(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if strings.HasSuffix(value, "ied") && len(value) > 4 {
		return strings.TrimSuffix(value, "ied") + "y"
	}
	if strings.HasSuffix(value, "ated") && len(value) > 6 {
		return strings.TrimSuffix(value, "d")
	}
	if strings.HasSuffix(value, "ed") && len(value) > 5 {
		base := strings.TrimSuffix(value, "ed")
		if strings.HasSuffix(base, "at") || strings.HasSuffix(base, "it") {
			return base + "e"
		}
		return base
	}
	return value
}

func dedupeWords(words []word_entry.WordEntry) []word_entry.WordEntry {
	seen := make(map[string]struct{}, len(words))
	result := make([]word_entry.WordEntry, 0, len(words))
	for _, word := range words {
		key := strings.ToLower(strings.TrimSpace(word.Word))
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, word)
	}
	return result
}

func russianHint(word word_entry.WordEntry) string {
	if strings.TrimSpace(word.Translation) != "" {
		return strings.TrimSpace(word.Translation)
	}
	if strings.TrimSpace(word.Explanation) != "" {
		return strings.TrimSpace(word.Explanation)
	}
	return strings.TrimSpace(word.Word)
}

func sentenceQuestionText(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return value
	}
	if strings.ContainsAny(value[len(value)-1:], ".!?") {
		return value
	}
	return value + "."
}
