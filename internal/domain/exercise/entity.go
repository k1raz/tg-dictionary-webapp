package exercise

import (
	"time"

	"github.com/google/uuid"
)

type Type string

const (
	TypeMultipleChoice Type = "multiple_choice"
	TypeTranslation    Type = "translation"
	TypeFillBlank      Type = "fill_blank"
	TypeMakeSentence   Type = "make_sentence"
	TypeCorrectMistake Type = "correct_mistake"
)

type Exercise struct {
	ID             uuid.UUID  `json:"id,omitempty"`
	Type           Type       `json:"type,omitempty"`
	Question       string     `json:"question,omitempty"`
	CorrectAnswer  string     `json:"correct_answer,omitempty"`
	Options        []string   `json:"options,omitempty"`
	Explanation    string     `json:"explanation,omitempty"`
	Topic          string     `json:"topic,omitempty"`
	Level          string     `json:"level,omitempty"`
	SourceEntityID *uuid.UUID `json:"source_entity_id,omitempty"`
	SourceType     string     `json:"source_type,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

func New(
	exerciseType Type,
	question,
	correctAnswer string,
	options []string,
	explanation,
	topic,
	level string,
	sourceEntityID *uuid.UUID,
	sourceType string) Exercise {
	return Exercise{
		ID:             uuid.New(),
		Type:           exerciseType,
		Question:       question,
		CorrectAnswer:  correctAnswer,
		Options:        options,
		Explanation:    explanation,
		Topic:          topic,
		Level:          level,
		SourceEntityID: sourceEntityID,
		SourceType:     sourceType,
		CreatedAt:      time.Now().UTC(),
	}
}
