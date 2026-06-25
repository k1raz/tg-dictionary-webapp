package commands

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/app/services"
	"github.com/k1raz/dictionary-tg/internal/domain/review"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

type ReviewWordUseCase struct {
	reviews ports.ReviewRepository
}

func NewReviewWordUseCase(reviews ports.ReviewRepository) *ReviewWordUseCase {
	return &ReviewWordUseCase{reviews: reviews}
}

func (uc *ReviewWordUseCase) Schedule(ctx context.Context, userID, wordID uuid.UUID, dueAt time.Time) (*review.ReviewItem, error) {
	item := review.New(userID, wordID, services.EntityTypeWordEntry, dueAt)
	if err := uc.reviews.Save(ctx, item); err != nil {
		return nil, err
	}
	return &item, nil
}
