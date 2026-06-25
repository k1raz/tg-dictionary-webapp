package openai

import (
	"context"
	"strings"

	"github.com/k1raz/dictionary-tg/internal/ports"
	"github.com/k1raz/dictionary-tg/internal/prompt"
)

type WordEnricher struct {
	responses responsesService
}

func NewWordEnricher(baseURL, apiKey, model string) *WordEnricher {
	return &WordEnricher{responses: newResponsesService(baseURL, apiKey, model)}
}

func (e *WordEnricher) EnrichWord(ctx context.Context, input ports.WordEnrichmentInput) (*ports.EnrichedWord, error) {
	instance := prompt.NewWordEnrichment(prompt.WordEnrichmentEntity{
		Word:        input.Word,
		Translation: input.Translation,
		Explanation: input.Explanation,
		Example:     input.Example,
		UserNote:    input.UserNote,
		Level:       input.Level,
		Topic:       input.Topic,
	})

	var parsed wordEnrichmentResponse
	if err := e.responses.generateJSON(ctx, instance.Text, instance.Name, wordEnrichmentSchema(), 260, &parsed); err != nil {
		return nil, err
	}

	return &ports.EnrichedWord{
		Translation: strings.TrimSpace(parsed.Translation),
		Explanation: strings.TrimSpace(parsed.Explanation),
		Example:     strings.TrimSpace(parsed.Example),
		Level:       normalizeCEFRLevel(parsed.Level),
		Topic:       strings.TrimSpace(parsed.Topic),
	}, nil
}

type wordEnrichmentResponse struct {
	Translation string `json:"translation"`
	Explanation string `json:"explanation"`
	Example     string `json:"example"`
	Level       string `json:"level"`
	Topic       string `json:"topic"`
}

func wordEnrichmentSchema() schema {
	required := []string{"translation", "explanation", "example", "level", "topic"}
	return objectSchema(map[string]any{
		"translation": stringSchema(),
		"explanation": stringSchema(),
		"example":     stringSchema(),
		"level":       enumSchema("A1", "A2", "B1", "B2", "C1", "C2"),
		"topic":       stringSchema(),
	}, required)
}

func normalizeCEFRLevel(value string) string {
	value = strings.ToUpper(strings.TrimSpace(value))
	levels := []string{"A1", "A2", "B1", "B2", "C1", "C2"}
	for _, level := range levels {
		if strings.Contains(value, level) {
			return level
		}
	}
	return ""
}
