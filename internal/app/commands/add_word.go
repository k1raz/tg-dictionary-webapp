package commands

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/app/services"
	"github.com/k1raz/dictionary-tg/internal/apperrors"
	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
	"github.com/k1raz/dictionary-tg/internal/domain/word_entry"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

type AddWordUseCase struct {
	words           ports.WordRepository
	embedder        ports.EmbeddingService
	vector          ports.VectorIndex
	enricher        ports.WordEnricher
	lexical         ports.LexicalItemRepository
	queue           ports.WordEnrichmentQueue
	judge           ports.SimilarityJudge
	similarTop      int
	similarMinScore float64
}

type AddWordInput struct {
	UserID      uuid.UUID
	Word        string
	Translation string
	Explanation string
	Example     string
	UserNote    string
	Level       string
	Topic       string
}

type AddWordOutput struct {
	Word    word_entry.WordEntry
	Similar []ports.VectorSearchResult
}

func NewAddWordUseCase(words ports.WordRepository, embedder ports.EmbeddingService, vector ports.VectorIndex) *AddWordUseCase {
	return &AddWordUseCase{words: words, embedder: embedder, vector: vector, similarTop: 5, similarMinScore: 0.62}
}

func (uc *AddWordUseCase) WithWordEnricher(enricher ports.WordEnricher) *AddWordUseCase {
	uc.enricher = enricher
	return uc
}

func (uc *AddWordUseCase) WithLexicalItems(lexical ports.LexicalItemRepository) *AddWordUseCase {
	uc.lexical = lexical
	return uc
}

func (uc *AddWordUseCase) WithEnrichmentQueue(queue ports.WordEnrichmentQueue) *AddWordUseCase {
	uc.queue = queue
	return uc
}

func (uc *AddWordUseCase) WithSimilarityJudge(judge ports.SimilarityJudge) *AddWordUseCase {
	uc.judge = judge
	return uc
}

func (uc *AddWordUseCase) Execute(ctx context.Context, input AddWordInput) (*AddWordOutput, error) {
	enriched, err := uc.enrichInput(ctx, input)
	if err != nil {
		return nil, err
	}

	word := word_entry.New(
		enriched.UserID,
		enriched.Word,
		enriched.Translation,
		enriched.Explanation,
		enriched.Example,
		enriched.UserNote,
		enriched.Level,
		enriched.Topic,
	)

	if err := uc.words.Save(ctx, word); err != nil {
		return nil, err
	}

	embeddingText := services.BuildWordEmbeddingText(word)
	vector, err := uc.embedder.EmbedText(ctx, embeddingText)
	if err != nil {
		return nil, err
	}

	userID := word.UserID
	if err := uc.vector.Upsert(ctx, ports.VectorDocument{
		ID:         uuid.New(),
		EntityID:   word.ID,
		EntityType: services.EntityTypeWordEntry,
		UserID:     &userID,
		Text:       embeddingText,
		Vector:     vector,
		Metadata:   wordVectorMetadata(word),
	}); err != nil {
		return nil, err
	}

	if err := uc.upsertGlobalLexicalItem(ctx, word); err != nil {
		return nil, err
	}
	if uc.queue != nil && needsEnrichment(enriched) {
		if err := uc.queue.EnqueueWordEnrichment(ctx, ports.WordEnrichmentJob{WordID: word.ID}); err != nil {
			return nil, err
		}
	}

	similar, err := uc.vector.Search(ctx, vector, ports.VectorFilter{
		UserID:     &userID,
		EntityType: []string{services.EntityTypeWordEntry},
	}, uc.similarTop+1)
	if err != nil {
		return nil, err
	}

	filtered := make([]ports.VectorSearchResult, 0, uc.similarTop)
	seen := make(map[string]struct{})
	for _, result := range similar {
		if result.EntityID == word.ID {
			continue
		}
		if result.Score < uc.similarMinScore {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(result.Metadata["word"]))
		if key == "" {
			key = strings.ToLower(strings.TrimSpace(result.Text))
		}
		if _, ok := seen[key]; ok {
			continue
		}
		if uc.judge != nil {
			related, err := uc.judge.AreWordsRelated(ctx, word.Word, result.Metadata["word"])
			if err != nil || !related {
				continue
			}
		}
		seen[key] = struct{}{}
		filtered = append(filtered, result)
		if len(filtered) >= uc.similarTop {
			break
		}
	}

	return &AddWordOutput{Word: word, Similar: filtered}, nil
}

func (uc *AddWordUseCase) upsertGlobalLexicalItem(ctx context.Context, word word_entry.WordEntry) error {
	if uc.lexical == nil {
		return nil
	}

	item, err := saveLexicalItem(ctx, uc.lexical, lexical.New(
		word.Word,
		word.Translation,
		word.Explanation,
		word.Example,
		word.Level,
		word.Topic,
		nil,
	))
	if err != nil {
		return err
	}

	embeddingText := services.BuildLexicalItemEmbeddingText(item)
	vector, err := uc.embedder.EmbedText(ctx, embeddingText)
	if err != nil {
		return err
	}

	return uc.vector.Upsert(ctx, ports.VectorDocument{
		ID:         uuid.New(),
		EntityID:   item.ID,
		EntityType: services.EntityTypeLexicalItem,
		Text:       embeddingText,
		Vector:     vector,
		Metadata:   lexicalVectorMetadata(item),
	})
}

func (uc *AddWordUseCase) enrichInput(ctx context.Context, input AddWordInput) (AddWordInput, error) {
	input.Word = strings.TrimSpace(input.Word)
	input.Translation = strings.TrimSpace(input.Translation)
	input.Explanation = strings.TrimSpace(input.Explanation)
	input.Example = strings.TrimSpace(input.Example)
	input.UserNote = strings.TrimSpace(input.UserNote)
	input.Level = strings.TrimSpace(input.Level)
	input.Topic = strings.TrimSpace(input.Topic)

	if input.Word == "" {
		return input, apperrors.ErrWordRequired
	}
	if uc.lexical != nil {
		if item, err := uc.lexical.GetByText(ctx, input.Word); err == nil {
			if input.Translation == "" {
				input.Translation = item.Translation
			}
			if input.Explanation == "" {
				input.Explanation = item.Explanation
			}
			if input.Example == "" {
				input.Example = item.Example
			}
			if input.Level == "" {
				input.Level = item.Level
			}
			if input.Topic == "" {
				input.Topic = item.Topic
			}
		}
	}
	return input, nil
}

func needsEnrichment(input AddWordInput) bool {
	return input.Translation == "" ||
		input.Explanation == "" ||
		input.Example == "" ||
		input.Level == "" ||
		input.Topic == ""
}
