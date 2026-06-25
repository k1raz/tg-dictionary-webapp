package prompt

import "fmt"

type WordEnrichmentEntity struct {
	Word        string
	Translation string
	Explanation string
	Example     string
	UserNote    string
	Level       string
	Topic       string
}

func NewWordEnrichment(entity WordEnrichmentEntity) Instance {
	return Instance{
		Name:   "word_enrichment",
		Format: FormatJSON,
		Text: fmt.Sprintf(`Enrich an English vocabulary item for a Russian-speaking learner.

Input:
- word_or_phrase: %s
- translation_if_known: %s
- explanation_if_known: %s
- example_if_known: %s
- user_note_if_known: %s
- level_if_known: %s
- topic_if_known: %s

Return compact JSON only:
{
  "translation": "Russian translation",
  "explanation": "short English explanation",
  "example": "natural English example sentence",
  "level": "A1",
  "topic": "business communication"
}

Rules:
- Preserve known fields semantically.
- If level is unknown, estimate CEFR level for practical learner usage.
- Level must be exactly one of: A1, A2, B1, B2, C1, C2.
- If topic is unknown, infer one topic of at most 3 words.
- Return exactly the five keys shown above; no extra keys.
- Keep every value short. Example must be one complete sentence.
- Do not repeat words or phrases inside any value.
- Do not include markdown.
`, entity.Word, entity.Translation, entity.Explanation, entity.Example, entity.UserNote, entity.Level, entity.Topic),
	}
}
