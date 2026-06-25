package exercise

import (
	"regexp"
	"strings"
)

type AnswerCheckInput struct {
	Type          Type
	Answer        string
	RequiredWords []string
	MinWords      int
}

type AnswerCheckResult struct {
	IsCorrect            bool
	GrammarOK            bool
	UsesWords            bool
	TooShort             bool
	OnlyKeywords         bool
	Inappropriate        bool
	AcceptedAlternatives []string
	MissingWords         []string
	Correction           string
	Feedback             string
	AdvancedVariant      string
	AnswerLevel          string
}

func CheckAnswer(input AnswerCheckInput) AnswerCheckResult {
	tokens := EnglishTokens(input.Answer)
	minWords := input.MinWords
	if minWords <= 0 {
		minWords = MinWordsForType(input.Type)
	}

	usesWords := RequiredWordsUsed(tokens, input.RequiredWords)
	missingWords := MissingRequiredWords(tokens, input.RequiredWords)
	tooShort := len(tokens) < minWords
	onlyKeywords := usesWords && len(tokens) <= len(input.RequiredWords)+1
	inappropriate := ContainsInappropriate(tokens)

	feedback := make([]string, 0)
	if !usesWords {
		feedback = append(feedback, "нужно использовать все целевые слова")
	}
	if tooShort {
		feedback = append(feedback, "предложение слишком короткое: напиши полное предложение минимум из "+itoa(minWords)+" английских слов")
	}
	if onlyKeywords {
		feedback = append(feedback, "ответ не должен состоять только из целевых слов")
	}
	if inappropriate {
		feedback = append(feedback, "ответ содержит неприемлемую лексику")
	}

	grammarOK := !inappropriate
	return AnswerCheckResult{
		IsCorrect:     usesWords && grammarOK && !tooShort && !onlyKeywords,
		GrammarOK:     grammarOK,
		UsesWords:     usesWords,
		TooShort:      tooShort,
		OnlyKeywords:  onlyKeywords,
		Inappropriate: inappropriate,
		MissingWords:  missingWords,
		Feedback:      strings.Join(feedback, "; "),
	}
}

func MinWordsForType(exerciseType Type) int {
	switch exerciseType {
	case TypeMakeSentence:
		return 4
	default:
		return 4
	}
}

var englishWordRegexp = regexp.MustCompile(`[A-Za-z']+`)

func EnglishTokens(value string) []string {
	matches := englishWordRegexp.FindAllString(strings.ToLower(value), -1)
	tokens := make([]string, 0, len(matches))
	for _, match := range matches {
		match = strings.Trim(match, "'")
		if match != "" {
			tokens = append(tokens, match)
		}
	}
	return tokens
}

func RequiredWordsUsed(tokens []string, requiredWords []string) bool {
	for _, word := range requiredWords {
		parts := EnglishTokens(word)
		if len(parts) == 0 {
			return false
		}
		for _, part := range parts {
			if !TokenMatchesRequiredPart(tokens, part) {
				return false
			}
		}
	}
	return true
}

func MissingRequiredWords(tokens []string, requiredWords []string) []string {
	missing := make([]string, 0)
	for _, word := range requiredWords {
		found := true
		for _, part := range EnglishTokens(word) {
			if !TokenMatchesRequiredPart(tokens, part) {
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

func TokenMatchesRequiredPart(tokens []string, required string) bool {
	required = strings.ToLower(strings.TrimSpace(required))
	for _, token := range tokens {
		if token == required {
			return true
		}
		if NormalizeEnglishWordForm(token) == NormalizeEnglishWordForm(required) {
			return true
		}
	}
	return false
}

func NormalizeEnglishWordForm(word string) string {
	word = strings.ToLower(strings.TrimSpace(word))
	switch {
	case strings.HasSuffix(word, "ies") && len(word) > 4:
		return strings.TrimSuffix(word, "ies") + "y"
	case strings.HasSuffix(word, "ing") && len(word) > 5:
		base := strings.TrimSuffix(word, "ing")
		if len(base) >= 2 && base[len(base)-1] == base[len(base)-2] {
			base = base[:len(base)-1]
		}
		return base
	case strings.HasSuffix(word, "ed") && len(word) > 4:
		base := strings.TrimSuffix(word, "ed")
		if len(base) >= 2 && base[len(base)-1] == base[len(base)-2] {
			base = base[:len(base)-1]
		}
		return base
	case hasInflectionalES(word):
		return strings.TrimSuffix(word, "es")
	case strings.HasSuffix(word, "s") && len(word) > 3:
		return strings.TrimSuffix(word, "s")
	default:
		return word
	}
}

func hasInflectionalES(word string) bool {
	if !strings.HasSuffix(word, "es") || len(word) <= 4 {
		return false
	}
	for _, suffix := range []string{"ches", "shes", "xes", "zes", "ses", "oes"} {
		if strings.HasSuffix(word, suffix) {
			return true
		}
	}
	return false
}

func ContainsInappropriate(tokens []string) bool {
	blocked := map[string]struct{}{
		"nigger": {},
	}
	for _, token := range tokens {
		if _, ok := blocked[token]; ok {
			return true
		}
	}
	return false
}

func itoa(value int) string {
	const digits = "0123456789"
	if value == 0 {
		return "0"
	}
	if value < 0 {
		return "-" + itoa(-value)
	}
	buf := make([]byte, 0, 8)
	for value > 0 {
		buf = append(buf, digits[value%10])
		value /= 10
	}
	for left, right := 0, len(buf)-1; left < right; left, right = left+1, right-1 {
		buf[left], buf[right] = buf[right], buf[left]
	}
	return string(buf)
}
