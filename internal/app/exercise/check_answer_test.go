package exercise

import (
	"testing"

	"github.com/k1raz/dictionary-tg/internal/ports"
)

func TestMergeAndCleanResultsDropsPromptPlaceholders(t *testing.T) {
	local := ports.SentenceExerciseCheckResult{
		IsCorrect: true,
		GrammarOK: true,
		UsesWords: true,
	}
	llm := &ports.SentenceExerciseCheckResult{
		IsCorrect:       true,
		GrammarOK:       true,
		UsesWords:       true,
		Correction:      "corrected English sentence, or empty string if not needed",
		Feedback:        "empty string if correct",
		AdvancedVariant: "I began studying English yesterday.",
		AnswerLevel:     "b1",
	}

	got := MergeAndCleanResults(local, llm)
	if got.Correction != "" || got.Feedback != "" {
		t.Fatalf("expected placeholders to be removed, got %#v", got)
	}
	if got.AdvancedVariant != llm.AdvancedVariant {
		t.Fatalf("expected advanced variant to stay, got %q", got.AdvancedVariant)
	}
	if got.AnswerLevel != "B1" {
		t.Fatalf("expected normalized B1 level, got %q", got.AnswerLevel)
	}
}
