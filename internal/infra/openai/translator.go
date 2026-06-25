package openai

import (
	"context"
	"fmt"
	"strings"
)

type Translator struct {
	responses responsesService
}

func NewTranslator(baseURL, apiKey, model string) *Translator {
	if strings.TrimSpace(model) == "" {
		model = DefaultFastModel
	}
	return &Translator{responses: newResponsesService(baseURL, apiKey, model)}
}

func (t *Translator) TranslateText(ctx context.Context, text, sourceLang, targetLang string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", nil
	}
	if strings.TrimSpace(sourceLang) == "" {
		sourceLang = "en"
	}
	if strings.TrimSpace(targetLang) == "" {
		targetLang = "ru"
	}

	prompt := fmt.Sprintf(`Translate the text from %s to %s for a language-learning dictionary.

Text: %s

Rules:
- Preserve the meaning.
- Return a natural concise translation.
- Do not include explanations or alternatives.
`, sourceLang, targetLang, text)

	var parsed translationResponse
	if err := t.responses.generateJSON(ctx, prompt, "translate_text", translationSchema(), 120, &parsed); err != nil {
		return "", err
	}
	return strings.TrimSpace(parsed.Translation), nil
}

type translationResponse struct {
	Translation string `json:"translation"`
}

func translationSchema() schema {
	return objectSchema(map[string]any{
		"translation": stringSchema(),
	}, []string{"translation"})
}
