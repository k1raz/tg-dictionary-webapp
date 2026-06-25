package user_mistake

import (
	"time"

	"github.com/google/uuid"
)

// UserMistake stores a corrected user error for future review and similarity search.
type UserMistake struct {
	ID                uuid.UUID  `json:"id,omitempty"`
	UserID            uuid.UUID  `json:"user_id,omitempty"`
	IncorrectSentence string     `json:"incorrect_sentence,omitempty"`
	CorrectSentence   string     `json:"correct_sentence,omitempty"`
	Explanation       string     `json:"explanation,omitempty"`
	ErrorType         string     `json:"error_type,omitempty"`
	GrammarConceptID  *uuid.UUID `json:"grammar_concept_id,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

func New(userID uuid.UUID, incorrectSentence, correctSentence, explanation, errorType string, grammarConceptID *uuid.UUID) UserMistake {
	return UserMistake{
		ID:                uuid.New(),
		UserID:            userID,
		IncorrectSentence: incorrectSentence,
		CorrectSentence:   correctSentence,
		Explanation:       explanation,
		ErrorType:         errorType,
		GrammarConceptID:  grammarConceptID,
		CreatedAt:         time.Now().UTC(),
	}
}
