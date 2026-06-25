package commands

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/app/services"
	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
	"github.com/k1raz/dictionary-tg/internal/domain/word_entry"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

type SearchMode string

const (
	SearchModeUserOnly   SearchMode = "user_only"
	SearchModeGlobalOnly SearchMode = "global_only"
	SearchModeMixed      SearchMode = "mixed"
)

type SearchWordsUseCase struct {
	words    ports.WordRepository
	lexical  ports.LexicalItemRepository
	embedder ports.EmbeddingService
	vector   ports.VectorIndex
	minScore float64
}

type SearchWordsInput struct {
	UserID uuid.UUID
	Query  string
	Mode   SearchMode
	Limit  int
}

type SearchWordsOutput struct {
	Results []SearchWordResult
}

type SearchWordResult struct {
	Word        *word_entry.WordEntry
	LexicalItem *lexical.LexicalItem
	Vector      ports.VectorSearchResult
}

func NewSearchWordsUseCase(words ports.WordRepository, embedder ports.EmbeddingService, vector ports.VectorIndex) *SearchWordsUseCase {
	return &SearchWordsUseCase{words: words, embedder: embedder, vector: vector, minScore: 0.38}
}

func (uc *SearchWordsUseCase) WithLexicalItems(lexical ports.LexicalItemRepository) *SearchWordsUseCase {
	uc.lexical = lexical
	return uc
}

func (uc *SearchWordsUseCase) Execute(ctx context.Context, input SearchWordsInput) (*SearchWordsOutput, error) {
	limit := input.Limit
	if limit <= 0 {
		limit = 10
	}

	queryVector, err := uc.embedder.EmbedText(ctx, input.Query)
	if err != nil {
		return nil, err
	}

	filter := ports.VectorFilter{}
	switch input.Mode {
	case SearchModeGlobalOnly:
		filter.EntityType = []string{services.EntityTypeLexicalItem}
	case SearchModeMixed:
		filter.EntityType = []string{services.EntityTypeWordEntry, services.EntityTypeLexicalItem}
		filter.UserID = &input.UserID
		filter.IncludeGlobal = true
	default:
		filter.EntityType = []string{services.EntityTypeWordEntry}
		filter.UserID = &input.UserID
	}

	vectorResults, err := uc.vector.Search(ctx, queryVector, filter, limit)
	if err != nil {
		return nil, err
	}

	results := make([]SearchWordResult, 0, len(vectorResults))
	seen := make(map[string]struct{})
	for _, result := range vectorResults {
		if result.Score < uc.minScore {
			continue
		}
		switch result.EntityType {
		case services.EntityTypeWordEntry:
			word := wordEntryFromVectorResult(input.UserID, result)
			if word == nil {
				var err error
				word, err = uc.words.GetByID(ctx, result.EntityID)
				if err != nil {
					continue
				}
			}
			key := normalizeSearchKey(word.Word)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			results = append(results, SearchWordResult{Word: word, Vector: result})
		case services.EntityTypeLexicalItem:
			if uc.lexical == nil {
				continue
			}
			item := lexicalItemFromVectorResult(result)
			if item == nil {
				var err error
				item, err = uc.lexical.GetByID(ctx, result.EntityID)
				if err != nil {
					continue
				}
			}
			key := normalizeSearchKey(item.Text)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			results = append(results, SearchWordResult{LexicalItem: item, Vector: result})
		}
	}

	return &SearchWordsOutput{Results: results}, nil
}

func normalizeSearchKey(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func wordEntryFromVectorResult(userID uuid.UUID, result ports.VectorSearchResult) *word_entry.WordEntry {
	word := strings.TrimSpace(result.Metadata["word"])
	if word == "" {
		return nil
	}
	if _, ok := result.Metadata["translation"]; !ok {
		return nil
	}
	now := time.Now().UTC()
	return &word_entry.WordEntry{
		ID:          result.EntityID,
		UserID:      userID,
		Word:        word,
		Translation: result.Metadata["translation"],
		Explanation: result.Metadata["explanation"],
		Example:     result.Metadata["example"],
		UserNote:    result.Metadata["user_note"],
		Level:       result.Metadata["level"],
		Topic:       result.Metadata["topic"],
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func lexicalItemFromVectorResult(result ports.VectorSearchResult) *lexical.LexicalItem {
	text := strings.TrimSpace(result.Metadata["text"])
	if text == "" {
		return nil
	}
	if _, ok := result.Metadata["translation"]; !ok {
		return nil
	}
	return &lexical.LexicalItem{
		ID:          result.EntityID,
		Text:        text,
		Translation: result.Metadata["translation"],
		Explanation: result.Metadata["explanation"],
		Example:     result.Metadata["example"],
		Level:       result.Metadata["level"],
		Topic:       result.Metadata["topic"],
		CreatedAt:   time.Now().UTC(),
	}
}
