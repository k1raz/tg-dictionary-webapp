package openai

import (
	"context"
	"strings"

	"github.com/k1raz/dictionary-tg/internal/prompt"
)

type SimilarityJudge struct {
	responses responsesService
}

func NewSimilarityJudge(baseURL, apiKey, model string) *SimilarityJudge {
	if strings.TrimSpace(model) == "" {
		model = DefaultFastModel
	}
	return &SimilarityJudge{responses: newResponsesService(baseURL, apiKey, model)}
}

func (j *SimilarityJudge) AreWordsRelated(ctx context.Context, left, right string) (bool, error) {
	left = strings.TrimSpace(left)
	right = strings.TrimSpace(right)
	if left == "" || right == "" {
		return false, nil
	}
	if strings.EqualFold(left, right) {
		return true, nil
	}

	instance := prompt.NewSimilarityJudge(prompt.SimilarityJudgeEntity{
		Left:  left,
		Right: right,
	})

	var parsed similarityJudgeResponse
	if err := j.responses.generateJSON(ctx, instance.Text, instance.Name, similarityJudgeSchema(), 80, &parsed); err != nil {
		return false, err
	}
	return parsed.Related, nil
}

type similarityJudgeResponse struct {
	Related bool `json:"related"`
}

func similarityJudgeSchema() schema {
	return objectSchema(map[string]any{
		"related": booleanSchema(),
	}, []string{"related"})
}
