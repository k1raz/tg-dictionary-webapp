package lexical

import (
	"time"

	"github.com/google/uuid"
)

type LexicalItem struct {
	ID          uuid.UUID  `json:"id,omitempty"`
	Text        string     `json:"text,omitempty"`
	Translation string     `json:"translation,omitempty"`
	Explanation string     `json:"explanation,omitempty"`
	Example     string     `json:"example,omitempty"`
	Level       string     `json:"level,omitempty"`
	Topic       string     `json:"topic,omitempty"`
	SourceID    *uuid.UUID `json:"source_id,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

func New(text, translation, explanation, example, level, topic string, sourceID *uuid.UUID) LexicalItem {
	return LexicalItem{
		ID:          uuid.New(),
		Text:        text,
		Translation: translation,
		Explanation: explanation,
		Example:     example,
		Level:       level,
		Topic:       topic,
		SourceID:    sourceID,
		CreatedAt:   time.Now().UTC(),
	}
}
