package ports

import (
	"context"

	"github.com/google/uuid"
)

type WordEnrichmentJob struct {
	WordID uuid.UUID
}

type WordEnrichmentQueue interface {
	EnqueueWordEnrichment(ctx context.Context, job WordEnrichmentJob) error
}
