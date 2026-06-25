package services

import (
	"fmt"
	"strings"

	"github.com/k1raz/dictionary-tg/internal/domain/exercise"
	"github.com/k1raz/dictionary-tg/internal/domain/grammar"
	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
	"github.com/k1raz/dictionary-tg/internal/domain/text_chunk"
	"github.com/k1raz/dictionary-tg/internal/domain/user_mistake"
	"github.com/k1raz/dictionary-tg/internal/domain/word_entry"
)

const (
	EntityTypeWordEntry      = "word_entry"
	EntityTypeLexicalItem    = "lexical_item"
	EntityTypeUserMistake    = "user_mistake"
	EntityTypeTextChunk      = "text_chunk"
	EntityTypeGrammarConcept = "grammar_concept"
	EntityTypeExercise       = "exercise"
)

func BuildWordEmbeddingText(word word_entry.WordEntry) string {
	return joinNonEmpty(
		line("Word", word.Word),
		line("Translation", word.Translation),
		line("Meaning", word.Explanation),
		line("Example", word.Example),
		line("User note", word.UserNote),
		line("Topic", word.Topic),
		line("Level", word.Level),
	)
}

func BuildLexicalItemEmbeddingText(item lexical.LexicalItem) string {
	return joinNonEmpty(
		line("Text", item.Text),
		line("Translation", item.Translation),
		line("Meaning", item.Explanation),
		line("Example", item.Example),
		line("Topic", item.Topic),
		line("Level", item.Level),
	)
}

func BuildMistakeEmbeddingText(mistake user_mistake.UserMistake) string {
	return joinNonEmpty(
		line("Incorrect sentence", mistake.IncorrectSentence),
		line("Correct sentence", mistake.CorrectSentence),
		line("Explanation", mistake.Explanation),
		line("Error type", mistake.ErrorType),
	)
}

func BuildTextChunkEmbeddingText(chunk text_chunk.TextChunk, source *text_chunk.ContentSource) string {
	sourceName := ""
	if source != nil {
		sourceName = source.Name
	}

	return joinNonEmpty(
		line("Text", chunk.Text),
		line("Source", sourceName),
		line("Scene", chunk.Scene),
		line("Speaker", chunk.Speaker),
		line("Topic", chunk.Topic),
		line("Level", chunk.Level),
	)
}

func BuildGrammarEmbeddingText(concept grammar.GrammarConcept) string {
	return joinNonEmpty(
		line("Rule", concept.Rule),
		line("Examples", strings.Join(concept.Examples, "; ")),
		line("Typical mistakes", strings.Join(concept.TypicalMistakes, "; ")),
		line("Topic", concept.Topic),
		line("Level", concept.Level),
	)
}

func BuildExerciseEmbeddingText(ex exercise.Exercise) string {
	return joinNonEmpty(
		line("Type", string(ex.Type)),
		line("Question", ex.Question),
		line("Correct answer", ex.CorrectAnswer),
		line("Options", strings.Join(ex.Options, "; ")),
		line("Explanation", ex.Explanation),
		line("Topic", ex.Topic),
		line("Level", ex.Level),
	)
}

func line(label, value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	return fmt.Sprintf("%s: %s", label, value)
}

func joinNonEmpty(lines ...string) string {
	parts := make([]string, 0, len(lines))
	for _, current := range lines {
		if strings.TrimSpace(current) != "" {
			parts = append(parts, current)
		}
	}
	return strings.Join(parts, "\n")
}
