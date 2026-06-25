package exercise

import "testing"

func TestMakeSentenceAllowsShortCompleteSentence(t *testing.T) {
	result := CheckAnswer(AnswerCheckInput{
		Type:          TypeMakeSentence,
		Answer:        "I attend lectures daily.",
		RequiredWords: []string{"lecture"},
	})

	if !result.IsCorrect {
		t.Fatalf("expected short complete sentence to be accepted, got %#v", result)
	}
	if !result.GrammarOK {
		t.Fatalf("expected grammar to remain OK, got %#v", result)
	}
}

func TestTooShortIsNotGrammarError(t *testing.T) {
	result := CheckAnswer(AnswerCheckInput{
		Type:          TypeMakeSentence,
		Answer:        "lecture today",
		RequiredWords: []string{"lecture"},
	})

	if !result.TooShort {
		t.Fatalf("expected answer to be too short")
	}
	if !result.GrammarOK {
		t.Fatalf("too short should not be reported as grammar error")
	}
	if result.IsCorrect {
		t.Fatalf("expected too short answer to be incorrect")
	}
}

func TestOnlyKeywordsIsIncorrectEvenWhenLongEnough(t *testing.T) {
	result := CheckAnswer(AnswerCheckInput{
		Type:          TypeMakeSentence,
		Answer:        "offer contract client today",
		RequiredWords: []string{"offer", "contract", "client"},
	})

	if !result.OnlyKeywords {
		t.Fatalf("expected only-keywords answer to be marked, got %#v", result)
	}
	if result.TooShort {
		t.Fatalf("expected answer to be long enough for the minimum word check")
	}
	if result.IsCorrect {
		t.Fatalf("expected only-keywords answer to be incorrect")
	}
}

func TestRequiredWordsUsedAcceptsCommonForms(t *testing.T) {
	required := []string{"offer"}
	cases := []string{
		"I offer you a better deal today",
		"She offers them a better deal today",
		"He offered us a better deal yesterday",
		"They are offering us a better deal",
	}

	for _, input := range cases {
		if !RequiredWordsUsed(EnglishTokens(input), required) {
			t.Fatalf("expected %q to use required word %q", input, required[0])
		}
	}
}
