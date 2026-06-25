package commands

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/app/services"
	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

type UpsertLexicalItemUseCase struct {
	items    ports.LexicalItemRepository
	enricher ports.WordEnricher
	embedder ports.EmbeddingService
	vector   ports.VectorIndex
}

type UpsertLexicalItemInput struct {
	Text        string
	Translation string
	Explanation string
	Example     string
	Level       string
	Topic       string
}

func NewUpsertLexicalItemUseCase(items ports.LexicalItemRepository, enricher ports.WordEnricher, embedder ports.EmbeddingService, vector ports.VectorIndex) *UpsertLexicalItemUseCase {
	return &UpsertLexicalItemUseCase{items: items, enricher: enricher, embedder: embedder, vector: vector}
}

func (uc *UpsertLexicalItemUseCase) Execute(ctx context.Context, input UpsertLexicalItemInput) (*lexical.LexicalItem, error) {
	input.Text = strings.TrimSpace(input.Text)
	if input.Text == "" {
		return nil, nil
	}

	if uc.enricher != nil && needsLexicalEnrichment(input) {
		enriched, err := uc.enricher.EnrichWord(ctx, ports.WordEnrichmentInput{
			Word:        input.Text,
			Translation: input.Translation,
			Explanation: input.Explanation,
			Example:     input.Example,
			Level:       input.Level,
			Topic:       input.Topic,
		})
		if err == nil {
			if input.Translation == "" {
				input.Translation = enriched.Translation
			}
			if input.Explanation == "" {
				input.Explanation = enriched.Explanation
			}
			if input.Example == "" {
				input.Example = enriched.Example
			}
			if input.Level == "" {
				input.Level = enriched.Level
			}
			if input.Topic == "" {
				input.Topic = enriched.Topic
			}
		}
	}

	item := lexical.New(input.Text, input.Translation, input.Explanation, input.Example, input.Level, input.Topic, nil)
	saved, err := saveLexicalItem(ctx, uc.items, item)
	if err != nil {
		return nil, err
	}
	item = saved

	embeddingText := services.BuildLexicalItemEmbeddingText(item)
	vector, err := uc.embedder.EmbedText(ctx, embeddingText)
	if err != nil {
		return nil, err
	}

	if err := uc.vector.Upsert(ctx, ports.VectorDocument{
		ID:         uuid.New(),
		EntityID:   item.ID,
		EntityType: services.EntityTypeLexicalItem,
		Text:       embeddingText,
		Vector:     vector,
		Metadata:   lexicalVectorMetadata(item),
	}); err != nil {
		return nil, err
	}

	return &item, nil
}

func needsLexicalEnrichment(input UpsertLexicalItemInput) bool {
	return input.Translation == "" ||
		input.Explanation == "" ||
		input.Example == "" ||
		input.Level == "" ||
		input.Topic == ""
}
