package review

import (
	"time"

	"github.com/google/uuid"
)

type ReviewItem struct {
	ID             uuid.UUID  `json:"id,omitempty"`
	UserID         uuid.UUID  `json:"user_id,omitempty"`
	EntityID       uuid.UUID  `json:"entity_id,omitempty"`
	EntityType     string     `json:"entity_type,omitempty"`
	DueAt          time.Time  `json:"due_at"`
	EaseFactor     float64    `json:"ease_factor"`
	Interval       int        `json:"interval"`
	Repetitions    int        `json:"repetitions"`
	LastReviewedAt *time.Time `json:"last_reviewed_at,omitempty"`
	ReminderSentAt *time.Time `json:"reminder_sent_at,omitempty"`
}

func New(userID, entityID uuid.UUID, entityType string, dueAt time.Time) ReviewItem {
	return ReviewItem{
		ID:          uuid.New(),
		UserID:      userID,
		EntityID:    entityID,
		EntityType:  entityType,
		DueAt:       dueAt.UTC(),
		EaseFactor:  2.5,
		Interval:    0,
		Repetitions: 0,
	}
}
