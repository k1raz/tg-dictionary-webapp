package ports

import "context"

type TextTranslator interface {
	TranslateText(ctx context.Context, text, sourceLang, targetLang string) (string, error)
}

type SentenceExerciseCheckInput struct {
	Answer        string
	RequiredWords []string
}

type SentenceExerciseCheckResult struct {
	IsCorrect            bool
	GrammarOK            bool
	UsesWords            bool
	TooShort             bool
	OnlyKeywords         bool
	Inappropriate        bool
	AcceptedAlternatives []string
	MissingWords         []string
	Correction           string
	Feedback             string
	AdvancedVariant      string
	AnswerLevel          string
}

type ExerciseAnswerChecker interface {
	CheckSentenceExercise(ctx context.Context, input SentenceExerciseCheckInput) (*SentenceExerciseCheckResult, error)
}
