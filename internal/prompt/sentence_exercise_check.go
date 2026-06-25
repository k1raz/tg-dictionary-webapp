package prompt

import (
	"fmt"
	"strings"
)

type SentenceExerciseCheckEntity struct {
	RequiredWords []string
	Answer        string
}

func NewSentenceExerciseCheck(entity SentenceExerciseCheckEntity) Instance {
	return Instance{
		Name:   "sentence_exercise_check",
		Format: FormatJSON,
		Text: fmt.Sprintf(`Check this English sentence written by a language learner.

Required words: %s
Student answer: %s

Return compact JSON only:
{
  "grammar_ok": true,
  "uses_words": true,
  "too_short": false,
  "only_keywords": false,
  "inappropriate": false,
  "correction": "",
  "feedback": "",
  "advanced_variant": "",
  "answer_level": "A1"
}

Rules:
- uses_words is true only if all required words are used in the answer.
- grammar_ok is true only if the sentence is grammatically acceptable.
- too_short is true if the answer is shorter than a complete meaningful sentence.
- only_keywords is true if the answer is just the target words or a word list.
- inappropriate is true for slurs, insults, hate speech, or obscene content.
- is not enough to output only the required words; the answer must be a real sentence.
- feedback must be in Russian, one short sentence, concrete and actionable.
- if there is a grammar error, explain the exact construction that is wrong.
- correction must contain a corrected English sentence when grammar_ok is false; otherwise it must be empty.
- advanced_variant must always contain a grammatically correct, natural C1-level rephrasing when uses_words is true, even if the student's sentence is already correct.
- answer_level must be one CEFR level for the student's answer: A1, A2, B1, B2, C1, or C2.
- never copy placeholder text from this prompt into any field.
`, strings.Join(entity.RequiredWords, ", "), entity.Answer),
	}
}
