package telegram

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/app/commands"
	appexercise "github.com/k1raz/dictionary-tg/internal/app/exercise"
	"github.com/k1raz/dictionary-tg/internal/apperrors"
	"github.com/k1raz/dictionary-tg/internal/domain/exercise"
	"github.com/k1raz/dictionary-tg/internal/domain/word_entry"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

func parseAddWord(userID uuid.UUID, payload string) (commands.AddWordInput, error) {
	parts := strings.Split(payload, "|")
	for idx := range parts {
		parts[idx] = strings.TrimSpace(parts[idx])
	}
	if len(parts) < 1 || parts[0] == "" {
		return commands.AddWordInput{}, apperrors.UserInputf(apperrors.CodeWordRequired, "Нужно минимум слово")
	}

	input := commands.AddWordInput{
		UserID:      userID,
		Word:        part(parts, 0),
		Translation: part(parts, 1),
		Explanation: part(parts, 2),
		Example:     part(parts, 3),
		UserNote:    part(parts, 4),
		Level:       part(parts, 5),
		Topic:       part(parts, 6),
	}
	return input, nil
}

func part(parts []string, idx int) string {
	if idx >= len(parts) {
		return ""
	}
	return parts[idx]
}

func renderAddWord(output *commands.AddWordOutput) string {
	lines := []string{
		"Сохранил слово:",
		fmt.Sprintf("*%s* - %s", escapeMarkdown(output.Word.Word), escapeMarkdown(output.Word.Translation)),
	}
	if output.Word.Explanation != "" {
		lines = append(lines, escapeMarkdown(output.Word.Explanation))
	}
	if len(output.Similar) > 0 {
		lines = append(lines, "", "Похожие из твоего словаря:")
		for _, result := range output.Similar {
			word := result.Metadata["word"]
			if word == "" {
				word = result.Text
			}
			lines = append(lines, fmt.Sprintf("- %s", escapeMarkdown(word)))
		}
	}
	return strings.Join(lines, "\n")
}

func renderSearch(output *commands.SearchWordsOutput) string {
	if len(output.Results) == 0 {
		return "Ничего не нашел в твоем словаре."
	}

	lines := []string{"Нашел:"}
	for _, result := range output.Results {
		if result.Word != nil {
			word := result.Word
			lines = append(lines, fmt.Sprintf(
				"- *%s* - %s",
				escapeMarkdown(word.Word),
				escapeMarkdown(word.Translation),
			))
			continue
		}
		if result.LexicalItem != nil {
			item := result.LexicalItem
			lines = append(lines, fmt.Sprintf(
				"- *%s* - %s",
				escapeMarkdown(item.Text),
				escapeMarkdown(item.Translation),
			))
		}
	}
	return strings.Join(lines, "\n")
}

func renderAutoAddedSearchResult(word word_entry.WordEntry) string {
	lines := []string{
		"Не нашел готовое совпадение, поэтому добавил слово через модель:",
		fmt.Sprintf("*%s* - %s", escapeMarkdown(word.Word), escapeMarkdown(word.Translation)),
	}
	if word.Explanation != "" {
		lines = append(lines, escapeMarkdown(word.Explanation))
	}
	return strings.Join(lines, "\n")
}

func renderExercisePrompt(sourceWord string, ex *exercise.Exercise) string {
	lines := []string{
		fmt.Sprintf("Упражнение по слову *%s*", escapeMarkdown(sourceWord)),
		"",
		escapeMarkdown(ex.Question),
	}
	if len(ex.Options) > 0 {
		lines = append(lines, "")
		for idx, option := range ex.Options {
			lines = append(lines, fmt.Sprintf("%d. %s", idx+1, escapeMarkdown(option)))
		}
	}
	lines = append(lines, "", "Напиши ответ следующим сообщением.")
	return strings.Join(lines, "\n")
}

func renderSentenceExercisePrompt(ex *exercise.Exercise, words, translations []string) string {
	lines := []string{
		"Упражнение",
		"",
		"Тема / смысл: " + escapeMarkdown(ex.Question),
		"",
		"Напиши одно полное английское предложение следующим сообщением.",
	}
	if len(words) > 0 {
		lines = append(lines, "", "Используй слово:")
		for idx, word := range words {
			translation := ""
			if idx < len(translations) {
				translation = translations[idx]
			}
			if strings.TrimSpace(translation) == "" {
				lines = append(lines, "- "+escapeMarkdown(word))
			} else {
				lines = append(lines, "- "+escapeMarkdown(word)+" - "+escapeMarkdown(translation))
			}
		}
	}
	lines = append(lines, "Можно использовать близкое по смыслу слово, если оно реально подходит.")
	lines = append(lines, "Минимум 6 английских слов; не просто форма слова.")
	return strings.Join(lines, "\n")
}

func renderGeneratedExercisePrompt(ex *exercise.Exercise, words, translations []string) string {
	if ex.Type != exercise.TypeMakeSentence {
		lines := []string{
			"Упражнение",
			"",
			escapeMarkdown(ex.Question),
			"",
			"Напиши ответ следующим сообщением.",
		}
		return strings.Join(lines, "\n")
	}
	return renderSentenceExercisePrompt(ex, words, translations)
}

func renderUntranslatedWordExercisePrompt(word string) string {
	return strings.Join([]string{
		"Упражнение",
		"",
		"Переведи слово на русский:",
		"*" + escapeMarkdown(word) + "*",
		"",
		"Если твой перевод совпадёт по смыслу с машинным переводом, я сохраню оба варианта в базу.",
	}, "\n")
}

func renderExerciseResult(userAnswer string, expected pendingExerciseAnswer) string {
	isCorrect := isExerciseAnswerCorrect(userAnswer, expected)
	status := "Неверно."
	if isCorrect {
		status = "Верно."
	}

	lines := []string{
		status,
		fmt.Sprintf("Твой ответ: %s", escapeMarkdown(strings.TrimSpace(userAnswer))),
	}
	if len(expected.RequiredWords) > 0 {
		lines = append(lines, "Целевые слова: *"+escapeMarkdown(strings.Join(expected.RequiredWords, ", "))+"*")
	} else {
		lines = append(lines, fmt.Sprintf("Правильный ответ: *%s*", escapeMarkdown(expected.CorrectAnswer)))
	}
	if expected.Explanation != "" {
		lines = append(lines, escapeMarkdown(expected.Explanation))
	}
	return strings.Join(lines, "\n")
}

func renderGrammarCheckResult(userAnswer string, expected pendingExerciseAnswer, result *ports.SentenceExerciseCheckResult) string {
	status := "Неверно."
	if result.IsCorrect {
		status = "Верно."
	}

	usesWords := "нет"
	if result.UsesWords {
		usesWords = "да"
	}
	grammarOK := "нет"
	if result.GrammarOK {
		grammarOK = "да"
	}

	lines := []string{
		status,
		fmt.Sprintf("Твой ответ: %s", escapeMarkdown(strings.TrimSpace(userAnswer))),
		"Целевые слова: *" + escapeMarkdown(strings.Join(expected.RequiredWords, ", ")) + "*",
		"Слова использованы: " + usesWords,
		"Грамматика: " + grammarOK,
	}
	answerLevel := result.AnswerLevel
	if answerLevel == "" {
		answerLevel = estimateAnswerLevel(userAnswer)
	}
	lines = append(lines, "Уровень: "+escapeMarkdown(answerLevel))
	if len(result.AcceptedAlternatives) > 0 {
		lines = append(lines, "Приняты похожие слова: "+escapeMarkdown(strings.Join(result.AcceptedAlternatives, "; ")))
	}
	if len(result.MissingWords) > 0 {
		lines = append(lines, "Не хватило слов: "+escapeMarkdown(strings.Join(result.MissingWords, ", ")))
	}
	if result.Feedback != "" && !result.IsCorrect {
		lines = append(lines, "Ошибка: "+escapeMarkdown(result.Feedback))
	}

	if result.Correction != "" && !result.IsCorrect {
		lines = append(lines, "Исправленный вариант: "+escapeMarkdown(result.Correction))
	}
	if result.IsCorrect {
		advancedVariant := result.AdvancedVariant
		if advancedVariant == "" {
			advancedVariant = fallbackAdvancedVariantFromAnswer(userAnswer)
		}
		if advancedVariant != "" {
			lines = append(lines, "Лучше C1: "+escapeMarkdown(advancedVariant))
		}
	}

	return strings.Join(lines, "\n")
}

func isExerciseAnswerCorrect(userAnswer string, expected pendingExerciseAnswer) bool {
	if len(expected.RequiredWords) == 0 {
		return strings.EqualFold(strings.TrimSpace(userAnswer), strings.TrimSpace(expected.CorrectAnswer))
	}

	result := localSentenceValidationForType(userAnswer, expected.RequiredWords, expected.ExerciseType)
	return result.IsCorrect
}

func localSentenceValidation(userAnswer string, requiredWords []string) ports.SentenceExerciseCheckResult {
	return localSentenceValidationForType(userAnswer, requiredWords, string(exercise.TypeMakeSentence))
}

func localSentenceValidationForType(userAnswer string, requiredWords []string, exerciseType string) ports.SentenceExerciseCheckResult {
	return appexercise.ToPortResult(exercise.CheckAnswer(exercise.AnswerCheckInput{
		Type:          exercise.Type(exerciseType),
		Answer:        userAnswer,
		RequiredWords: requiredWords,
	}))
}

func mergeCheckResults(local ports.SentenceExerciseCheckResult, llm *ports.SentenceExerciseCheckResult) ports.SentenceExerciseCheckResult {
	result := appexercise.MergeAndCleanResults(local, llm)
	if result.IsCorrect && result.AdvancedVariant == "" {
		result.AdvancedVariant = fallbackAdvancedVariant(result.Correction)
	}

	return result
}

func cleanCheckField(value string) string {
	return appexercise.CleanCheckField(value)
}

func cleanAnswerLevel(value string) string {
	return appexercise.CleanAnswerLevel(value)
}

func fallbackAdvancedVariant(value string) string {
	value = cleanCheckField(value)
	if value == "" {
		return ""
	}
	return value
}

func fallbackAdvancedVariantFromAnswer(answer string) string {
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return ""
	}
	normalized := strings.ToLower(answer)
	replacer := strings.NewReplacer(
		" by theme:", " with a focus on",
		" by theme ", " with a focus on ",
		" by topic:", " with a focus on",
		" by topic ", " with a focus on ",
		" english ", " English ",
	)
	improved := replacer.Replace(answer)
	if strings.Contains(normalized, "today we are starting") {
		improved = strings.Replace(improved, "Today we are starting", "Today, we are beginning", 1)
	}
	if improved == answer {
		return ""
	}
	return strings.TrimSpace(improved)
}

func estimateAnswerLevel(answer string) string {
	tokenCount := len(englishTokens(answer))
	switch {
	case tokenCount >= 18:
		return "B2"
	case tokenCount >= 10:
		return "B1"
	default:
		return "A2"
	}
}

func englishTokens(value string) []string {
	return exercise.EnglishTokens(value)
}

func requiredWordsUsed(tokens []string, requiredWords []string) bool {
	return exercise.RequiredWordsUsed(tokens, requiredWords)
}

func tokenMatchesRequiredPart(tokens []string, required string) bool {
	return exercise.TokenMatchesRequiredPart(tokens, required)
}

func normalizeEnglishWordForm(word string) string {
	return exercise.NormalizeEnglishWordForm(word)
}

func containsInappropriate(tokens []string) bool {
	return exercise.ContainsInappropriate(tokens)
}

func renderReviewScheduled(word string, dueAt time.Time) string {
	return fmt.Sprintf(
		"Поставил *%s* на повторение: %s",
		escapeMarkdown(word),
		escapeMarkdown(dueAt.Local().Format("2006-01-02 15:04")),
	)
}

func renderReviewReminder(count int) string {
	if count < 0 {
		count = 0
	}
	return fmt.Sprintf(
		"А ты сегодня занимался английским? Тебя ждут %d %s",
		count,
		reviewWordsNoun(count),
	)
}

func reviewWordsNoun(count int) string {
	count %= 100
	if count >= 11 && count <= 14 {
		return "слов"
	}
	switch count % 10 {
	case 1:
		return "слово"
	case 2, 3, 4:
		return "слова"
	default:
		return "слов"
	}
}

func escapeMarkdown(value string) string {
	replacer := strings.NewReplacer(
		"_", "\\_",
		"*", "\\*",
		"[", "\\[",
		"]", "\\]",
		"`", "\\`",
	)
	return replacer.Replace(value)
}
