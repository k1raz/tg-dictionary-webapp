package commands

import (
	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
	"github.com/k1raz/dictionary-tg/internal/domain/word_entry"
)

func wordVectorMetadata(word word_entry.WordEntry) map[string]string {
	return map[string]string{
		"word":        word.Word,
		"translation": word.Translation,
		"explanation": word.Explanation,
		"example":     word.Example,
		"user_note":   word.UserNote,
		"level":       word.Level,
		"topic":       word.Topic,
	}
}

func lexicalVectorMetadata(item lexical.LexicalItem) map[string]string {
	return map[string]string{
		"text":        item.Text,
		"translation": item.Translation,
		"explanation": item.Explanation,
		"example":     item.Example,
		"level":       item.Level,
		"topic":       item.Topic,
	}
}
