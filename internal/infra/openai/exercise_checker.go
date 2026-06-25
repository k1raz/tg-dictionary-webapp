package openai

import (
	"context"
	"strings"

	"github.com/k1raz/dictionary-tg/internal/ports"
	"github.com/k1raz/dictionary-tg/internal/prompt"
)

type ExerciseChecker struct {
	responses responsesService
}

func NewExerciseChecker(baseURL, apiKey, model string) *ExerciseChecker {
	return &ExerciseChecker{responses: newResponsesService(baseURL, apiKey, model)}
}

func (c *ExerciseChecker) CheckSentenceExercise(ctx context.Context, input ports.SentenceExerciseCheckInput) (*ports.SentenceExerciseCheckResult, error) {
	instance := prompt.NewSentenceExerciseCheck(prompt.SentenceExerciseCheckEntity{
		RequiredWords: input.RequiredWords,
		Answer:        input.Answer,
	})

	var parsed sentenceCheckResponse
	if err := c.responses.generateJSON(ctx, instance.Text, instance.Name, sentenceCheckSchema(), 500, &parsed); err != nil {
		return nil, err
	}

	return &ports.SentenceExerciseCheckResult{
		IsCorrect:       parsed.GrammarOK && parsed.UsesWords && !parsed.TooShort && !parsed.OnlyKeywords && !parsed.Inappropriate,
		GrammarOK:       parsed.GrammarOK,
		UsesWords:       parsed.UsesWords,
		TooShort:        parsed.TooShort,
		OnlyKeywords:    parsed.OnlyKeywords,
		Inappropriate:   parsed.Inappropriate,
		Correction:      cleanCheckField(parsed.Correction),
		Feedback:        cleanCheckField(parsed.Feedback),
		AdvancedVariant: cleanCheckField(parsed.AdvancedVariant),
		AnswerLevel:     cleanAnswerLevel(parsed.AnswerLevel),
	}, nil
}

type sentenceCheckResponse struct {
	GrammarOK       bool   `json:"grammar_ok"`
	UsesWords       bool   `json:"uses_words"`
	TooShort        bool   `json:"too_short"`
	OnlyKeywords    bool   `json:"only_keywords"`
	Inappropriate   bool   `json:"inappropriate"`
	Correction      string `json:"correction"`
	Feedback        string `json:"feedback"`
	AdvancedVariant string `json:"advanced_variant"`
	AnswerLevel     string `json:"answer_level"`
}

func sentenceCheckSchema() schema {
	required := []string{
		"grammar_ok",
		"uses_words",
		"too_short",
		"only_keywords",
		"inappropriate",
		"correction",
		"feedback",
		"advanced_variant",
		"answer_level",
	}
	return objectSchema(map[string]any{
		"grammar_ok":       booleanSchema(),
		"uses_words":       booleanSchema(),
		"too_short":        booleanSchema(),
		"only_keywords":    booleanSchema(),
		"inappropriate":    booleanSchema(),
		"correction":       stringSchema(),
		"feedback":         stringSchema(),
		"advanced_variant": stringSchema(),
		"answer_level":     enumSchema("A1", "A2", "B1", "B2", "C1", "C2"),
	}, required)
}

func cleanCheckField(value string) string {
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

func cleanAnswerLevel(value string) string {
	value = strings.ToUpper(strings.TrimSpace(value))
	switch value {
	case "A1", "A2", "B1", "B2", "C1", "C2":
		return value
	default:
		return ""
	}
}
