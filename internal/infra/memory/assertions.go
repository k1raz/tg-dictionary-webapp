package memory

import "github.com/k1raz/dictionary-tg/internal/ports"

var (
	_ ports.WordRepository           = (*WordRepository)(nil)
	_ ports.LexicalItemRepository    = (*LexicalItemRepository)(nil)
	_ ports.MistakeRepository        = (*MistakeRepository)(nil)
	_ ports.TextChunkRepository      = (*TextChunkRepository)(nil)
	_ ports.ContentSourceRepository  = (*ContentSourceRepository)(nil)
	_ ports.ExerciseRepository       = (*ExerciseRepository)(nil)
	_ ports.GrammarRepository        = (*GrammarRepository)(nil)
	_ ports.ReviewRepository         = (*ReviewRepository)(nil)
	_ ports.ReviewReminderRepository = (*ReviewRepository)(nil)
	_ ports.EmbeddingService         = (*EmbeddingService)(nil)
	_ ports.VectorIndex              = (*VectorIndex)(nil)
)
