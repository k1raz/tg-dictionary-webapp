package telegram

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/app/commands"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

const semanticAlternativeThreshold = 0.58

func (b *Bot) applySemanticAlternatives(
	ctx context.Context,
	userID uuid.UUID,
	userAnswer string,
	requiredWords []string,
	current ports.SentenceExerciseCheckResult,
) (ports.SentenceExerciseCheckResult, error) {
	tokens := englishTokens(userAnswer)
	candidates := answerCandidateWords(tokens, requiredWords)
	if len(candidates) == 0 {
		return current, nil
	}

	missingWords := missingRequiredWords(tokens, requiredWords)
	accepted := make([]string, 0)
	for _, required := range missingWords {
		alternative, score, err := b.closestCandidate(ctx, required, candidates)
		if err != nil {
			return current, err
		}
		if score < semanticAlternativeThreshold {
			continue
		}

		accepted = append(accepted, fmt.Sprintf("%s -> %s (%.2f)", required, alternative, score))
		if err := b.saveAlternativeIfNeeded(ctx, userID, alternative); err != nil {
			return current, err
		}
	}

	if len(accepted) == 0 {
		return current, nil
	}

	current.AcceptedAlternatives = accepted
	current.MissingWords = nil
	current.UsesWords = true
	current.IsCorrect = current.GrammarOK && !current.TooShort && !current.OnlyKeywords && !current.Inappropriate
	return current, nil
}

func (b *Bot) closestCandidate(ctx context.Context, required string, candidates []string) (string, float64, error) {
	requiredVector, err := b.embedder.EmbedText(ctx, required)
	if err != nil {
		return "", 0, err
	}

	bestCandidate := ""
	bestScore := 0.0
	for _, candidate := range candidates {
		candidateVector, err := b.embedder.EmbedText(ctx, candidate)
		if err != nil {
			return "", 0, err
		}
		score := cosine(requiredVector, candidateVector)
		if score > bestScore {
			bestCandidate = candidate
			bestScore = score
		}
	}
	return bestCandidate, bestScore, nil
}

func (b *Bot) saveAlternativeIfNeeded(ctx context.Context, userID uuid.UUID, word string) error {
	found, err := b.findTopWord(ctx, userID, word)
	if err == nil && found != nil && strings.EqualFold(found.Word.Word, word) {
		return nil
	}

	_, err = b.addWord.Execute(ctx, commands.AddWordInput{
		UserID: userID,
		Word:   word,
	})
	if err != nil {
		return err
	}

	if b.lexical != nil {
		if _, err := b.lexical.Execute(ctx, commands.UpsertLexicalItemInput{Text: word}); err != nil {
			return err
		}
	}
	return nil
}

func answerCandidateWords(tokens []string, requiredWords []string) []string {
	required := make(map[string]struct{})
	for _, word := range requiredWords {
		for _, token := range englishTokens(word) {
			required[token] = struct{}{}
		}
	}

	seen := make(map[string]struct{})
	candidates := make([]string, 0)
	for _, token := range tokens {
		if len(token) < 3 || isStopWord(token) {
			continue
		}
		if _, ok := required[token]; ok {
			continue
		}
		if _, ok := seen[token]; ok {
			continue
		}
		seen[token] = struct{}{}
		candidates = append(candidates, token)
	}
	return candidates
}

func missingRequiredWords(tokens []string, requiredWords []string) []string {
	missing := make([]string, 0)

	for _, word := range requiredWords {
		found := true
		for _, part := range englishTokens(word) {
			if !tokenMatchesRequiredPart(tokens, part) {
				found = false
				break
			}
		}
		if !found {
			missing = append(missing, word)
		}
	}
	return missing
}

func cosine(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}

	var dot, normA, normB float64
	for idx := range a {
		av := float64(a[idx])
		bv := float64(b[idx])
		dot += av * bv
		normA += av * av
		normB += bv * bv
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func isStopWord(token string) bool {
	_, ok := stopWords[token]
	return ok
}

var stopWords = map[string]struct{}{
	"the": {}, "a": {}, "an": {}, "and": {}, "or": {}, "but": {}, "to": {}, "of": {}, "in": {},
	"on": {}, "at": {}, "for": {}, "with": {}, "without": {}, "from": {}, "into": {}, "by": {},
	"is": {}, "are": {}, "was": {}, "were": {}, "be": {}, "been": {}, "being": {}, "am": {},
	"i": {}, "you": {}, "he": {}, "she": {}, "it": {}, "we": {}, "they": {}, "me": {}, "him": {},
	"her": {}, "us": {}, "them": {}, "my": {}, "your": {}, "his": {}, "their": {}, "our": {},
	"this": {}, "that": {}, "these": {}, "those": {}, "can": {}, "could": {}, "should": {},
	"would": {}, "will": {}, "just": {}, "very": {}, "really": {}, "need": {}, "needs": {},
}
