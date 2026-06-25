package telegram

import (
	"strings"
	"testing"

	"github.com/k1raz/dictionary-tg/internal/ports"
)

func TestRequiredWordsUsedAcceptsCommonWordForms(t *testing.T) {
	required := []string{"offer"}
	cases := []string{
		"I offer you a better deal today",
		"She offers them a better deal today",
		"He offered us a better deal yesterday",
		"They are offering us a better deal",
	}

	for _, input := range cases {
		if !requiredWordsUsed(englishTokens(input), required) {
			t.Fatalf("expected %q to use required word %q", input, required[0])
		}
	}
}

func TestLearningWordsFiltersStopWordsAndNormalizesForms(t *testing.T) {
	got := learningWords("The company is offering better contracts for clients today.", 8)
	want := []string{"company", "offer", "better", "contract", "client", "today"}
	if len(got) != len(want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
	for idx := range want {
		if got[idx] != want[idx] {
			t.Fatalf("expected %v, got %v", want, got)
		}
	}
}

func TestMergeCheckResultsUsesLLMGrammarAndAdvancedVariant(t *testing.T) {
	local := ports.SentenceExerciseCheckResult{
		IsCorrect: true,
		GrammarOK: true,
		UsesWords: true,
	}
	llm := &ports.SentenceExerciseCheckResult{
		IsCorrect:       false,
		GrammarOK:       false,
		UsesWords:       true,
		Correction:      "I started learning English yesterday.",
		Feedback:        `Нельзя говорить "am start": нужен Past Simple.`,
		AdvancedVariant: "I began studying English yesterday.",
	}

	got := mergeCheckResults(local, llm)
	if got.IsCorrect {
		t.Fatal("expected grammar error from LLM to make answer incorrect")
	}
	if got.GrammarOK {
		t.Fatal("expected grammar to be false")
	}
	if got.Correction == "" || got.Feedback == "" {
		t.Fatalf("expected correction and feedback, got %#v", got)
	}
}

func TestRenderGrammarCheckResultShowsC1VariantOnlyForCorrectAnswer(t *testing.T) {
	expected := pendingExerciseAnswer{RequiredWords: []string{"start"}}
	result := &ports.SentenceExerciseCheckResult{
		IsCorrect:       true,
		GrammarOK:       true,
		UsesWords:       true,
		Feedback:        "empty string if correct",
		Correction:      "corrected English sentence, or empty string if not needed",
		AdvancedVariant: "I embarked on learning English yesterday.",
	}

	got := renderGrammarCheckResult("I started learning English yesterday", expected, result)
	if !strings.Contains(got, "Лучше C1:") {
		t.Fatalf("expected C1 suggestion, got %q", got)
	}
	if !strings.Contains(got, "Уровень:") {
		t.Fatalf("expected answer level, got %q", got)
	}
	if strings.Contains(got, "Ошибка:") || strings.Contains(got, "Исправленный вариант:") {
		t.Fatalf("did not expect error fields for correct answer, got %q", got)
	}
	if strings.Contains(got, "corrected English sentence") || strings.Contains(got, "empty string") {
		t.Fatalf("placeholder leaked into response: %q", got)
	}
}

func TestRenderGrammarCheckResultFallbackC1Variant(t *testing.T) {
	expected := pendingExerciseAnswer{RequiredWords: []string{"lecture"}}
	result := &ports.SentenceExerciseCheckResult{
		IsCorrect: true,
		GrammarOK: true,
		UsesWords: true,
	}

	got := renderGrammarCheckResult("Today we are starting the lecture by theme: Software Engineering", expected, result)
	if !strings.Contains(got, "Уровень:") {
		t.Fatalf("expected fallback level, got %q", got)
	}
	if !strings.Contains(got, "Лучше C1: Today, we are beginning the lecture with a focus on Software Engineering") {
		t.Fatalf("expected fallback C1 variant, got %q", got)
	}
}

func TestRenderReviewReminder(t *testing.T) {
	cases := map[int]string{
		1:  "А ты сегодня занимался английским? Тебя ждут 1 слово",
		2:  "А ты сегодня занимался английским? Тебя ждут 2 слова",
		5:  "А ты сегодня занимался английским? Тебя ждут 5 слов",
		11: "А ты сегодня занимался английским? Тебя ждут 11 слов",
		21: "А ты сегодня занимался английским? Тебя ждут 21 слово",
	}

	for count, want := range cases {
		if got := renderReviewReminder(count); got != want {
			t.Fatalf("renderReviewReminder(%d) = %q, want %q", count, got, want)
		}
	}
}
