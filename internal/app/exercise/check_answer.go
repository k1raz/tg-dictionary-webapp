package exercise

import (
	"context"
	"strings"

	domain "github.com/k1raz/dictionary-tg/internal/domain/exercise"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

type CheckAnswerUseCase struct {
	checker ports.ExerciseAnswerChecker
}

type CheckAnswerInput struct {
	Type          domain.Type
	Answer        string
	RequiredWords []string
}

func NewCheckAnswerUseCase(checker ports.ExerciseAnswerChecker) *CheckAnswerUseCase {
	return &CheckAnswerUseCase{checker: checker}
}

func (uc *CheckAnswerUseCase) Execute(ctx context.Context, input CheckAnswerInput) (ports.SentenceExerciseCheckResult, error) {
	local := domain.CheckAnswer(domain.AnswerCheckInput{
		Type:          input.Type,
		Answer:        input.Answer,
		RequiredWords: input.RequiredWords,
	})
	result := ToPortResult(local)
	if uc.checker == nil {
		return result, nil
	}

	llm, err := uc.checker.CheckSentenceExercise(ctx, ports.SentenceExerciseCheckInput{
		Answer:        input.Answer,
		RequiredWords: input.RequiredWords,
	})
	if err != nil {
		return result, err
	}
	return MergeResults(result, llm), nil
}

func ToPortResult(result domain.AnswerCheckResult) ports.SentenceExerciseCheckResult {
	return ports.SentenceExerciseCheckResult{
		IsCorrect:            result.IsCorrect,
		GrammarOK:            result.GrammarOK,
		UsesWords:            result.UsesWords,
		TooShort:             result.TooShort,
		OnlyKeywords:         result.OnlyKeywords,
		Inappropriate:        result.Inappropriate,
		AcceptedAlternatives: result.AcceptedAlternatives,
		MissingWords:         result.MissingWords,
		Correction:           result.Correction,
		Feedback:             result.Feedback,
		AdvancedVariant:      result.AdvancedVariant,
		AnswerLevel:          result.AnswerLevel,
	}
}

func MergeResults(local ports.SentenceExerciseCheckResult, llm *ports.SentenceExerciseCheckResult) ports.SentenceExerciseCheckResult {
	if llm == nil {
		return local
	}

	result := *llm
	result.UsesWords = local.UsesWords
	result.TooShort = local.TooShort
	result.OnlyKeywords = local.OnlyKeywords
	result.Inappropriate = local.Inappropriate || llm.Inappropriate
	result.AcceptedAlternatives = local.AcceptedAlternatives
	result.MissingWords = local.MissingWords
	result.IsCorrect = local.IsCorrect && llm.GrammarOK && !llm.Inappropriate
	result.GrammarOK = local.GrammarOK && llm.GrammarOK
	result.Feedback = MergeFeedback(local.Feedback, llm.Feedback)
	return result
}

func MergeAndCleanResults(local ports.SentenceExerciseCheckResult, llm *ports.SentenceExerciseCheckResult) ports.SentenceExerciseCheckResult {
	result := MergeResults(local, llm)
	result.Correction = CleanCheckField(result.Correction)
	result.Feedback = CleanCheckField(result.Feedback)
	result.AdvancedVariant = CleanCheckField(result.AdvancedVariant)
	result.AnswerLevel = CleanAnswerLevel(result.AnswerLevel)
	return result
}

func MergeFeedback(values ...string) string {
	seen := make(map[string]struct{}, len(values))
	parts := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		key := strings.ToLower(value)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		parts = append(parts, value)
	}
	return strings.Join(parts, "; ")
}

func CleanCheckField(value string) string {
	value = strings.TrimSpace(value)
	lower := strings.ToLower(value)
	placeholders := []string{
		"corrected english sentence",
		"short russian explanation",
		"empty string",
		"not needed",
	}
	for _, placeholder := range placeholders {
		if strings.Contains(lower, placeholder) {
			return ""
		}
	}
	return value
}

func CleanAnswerLevel(value string) string {
	value = strings.ToUpper(strings.TrimSpace(value))
	switch value {
	case "A1", "A2", "B1", "B2", "C1", "C2":
		return value
	default:
		return ""
	}
}
