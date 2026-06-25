package word_entry

import (
	"time"

	"github.com/google/uuid"
)

// WordEntry is a user-owned word or phrase.
type WordEntry struct {
	ID          uuid.UUID `json:"id,omitempty"`
	UserID      uuid.UUID `json:"user_id,omitempty"`
	Word        string    `json:"word,omitempty"`
	Translation string    `json:"translation,omitempty"`
	Explanation string    `json:"explanation,omitempty"`
	Example     string    `json:"example,omitempty"`
	UserNote    string    `json:"user_note,omitempty"`
	Level       string    `json:"level,omitempty"`
	Topic       string    `json:"topic,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func New(userID uuid.UUID, word, translation, explanation, example, userNote, level, topic string) WordEntry {
	now := time.Now().UTC()

	return WordEntry{
		ID:          uuid.New(),
		UserID:      userID,
		Word:        word,
		Translation: translation,
		Explanation: explanation,
		Example:     example,
		UserNote:    userNote,
		Level:       level,
		Topic:       topic,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}
