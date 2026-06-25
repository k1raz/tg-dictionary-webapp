package postgres

import "github.com/k1raz/dictionary-tg/internal/ports"

var (
	_ ports.WordRepository           = (*WordRepository)(nil)
	_ ports.LexicalItemRepository    = (*LexicalItemRepository)(nil)
	_ ports.TextChunkRepository      = (*TextChunkRepository)(nil)
	_ ports.ContentSourceRepository  = (*ContentSourceRepository)(nil)
	_ ports.ExerciseRepository       = (*ExerciseRepository)(nil)
	_ ports.ReviewRepository         = (*ReviewRepository)(nil)
	_ ports.ReviewReminderRepository = (*ReviewRepository)(nil)
	_ ports.VectorIndex              = (*VectorIndex)(nil)
)
