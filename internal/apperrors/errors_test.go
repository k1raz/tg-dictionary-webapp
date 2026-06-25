package apperrors

import (
	"errors"
	"testing"
)

func TestUserInputErrorMatchesByCode(t *testing.T) {
	err := UserInputf(CodeWordRequired, "Нужно минимум слово")

	if !errors.Is(err, ErrWordRequired) {
		t.Fatalf("expected errors.Is to match user input code")
	}
	if !IsUserInput(err) {
		t.Fatalf("expected error to be recognized as user input")
	}
}

func TestWrappedUserInputErrorKeepsCause(t *testing.T) {
	cause := errors.New("decode failed")
	err := WrapUserInput(CodeJSONCorpusReaderRequired, "json corpus reader is required", cause)

	if !errors.Is(err, cause) {
		t.Fatalf("expected wrapped cause to be discoverable")
	}
	if got := UserMessage(err, "fallback"); got != "json corpus reader is required" {
		t.Fatalf("expected user message, got %q", got)
	}
}

func TestUserMessageFallsBackForTechnicalError(t *testing.T) {
	got := UserMessage(errors.New("postgres is down"), "Не смог обработать команду")
	if got != "Не смог обработать команду" {
		t.Fatalf("expected fallback, got %q", got)
	}
}
