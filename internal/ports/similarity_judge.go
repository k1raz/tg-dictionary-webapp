package ports

import "context"

type SimilarityJudge interface {
	AreWordsRelated(ctx context.Context, left, right string) (bool, error)
}
