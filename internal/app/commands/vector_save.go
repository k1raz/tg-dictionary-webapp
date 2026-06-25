package commands

import (
	"context"

	"github.com/k1raz/dictionary-tg/internal/ports"
)

type vectorUpsertMany interface {
	UpsertMany(ctx context.Context, docs []ports.VectorDocument) error
}

func upsertVectorDocuments(ctx context.Context, index ports.VectorIndex, docs []ports.VectorDocument) error {
	if len(docs) == 0 {
		return nil
	}
	if batchIndex, ok := index.(vectorUpsertMany); ok {
		return batchIndex.UpsertMany(ctx, docs)
	}
	for _, doc := range docs {
		if err := index.Upsert(ctx, doc); err != nil {
			return err
		}
	}
	return nil
}
