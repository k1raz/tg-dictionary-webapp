package grammar

import (
	"time"

	"github.com/google/uuid"
)

type GrammarConcept struct {
	ID              uuid.UUID `json:"id,omitempty"`
	Rule            string    `json:"rule,omitempty"`
	Examples        []string  `json:"examples,omitempty"`
	TypicalMistakes []string  `json:"typical_mistakes,omitempty"`
	Level           string    `json:"level,omitempty"`
	Topic           string    `json:"topic,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

func New(rule string, examples, typicalMistakes []string, level, topic string) GrammarConcept {
	return GrammarConcept{
		ID:              uuid.New(),
		Rule:            rule,
		Examples:        examples,
		TypicalMistakes: typicalMistakes,
		Level:           level,
		Topic:           topic,
		CreatedAt:       time.Now().UTC(),
	}
}
