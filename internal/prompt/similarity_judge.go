package prompt

import "fmt"

type SimilarityJudgeEntity struct {
	Left  string
	Right string
}

func NewSimilarityJudge(entity SimilarityJudgeEntity) Instance {
	return Instance{
		Name:   "similarity_judge",
		Format: FormatJSON,
		Text: fmt.Sprintf(`Decide whether these English vocabulary items are semantically related enough to show as "similar words" to a learner.

Left: %s
Right: %s

Return compact JSON only:
{"related": true}

Rules:
- related=true for synonyms, close paraphrases, same phrase family, or very close topic-specific alternatives.
- related=false for generic association, unrelated words, or words that only share broad language/domain.
- Be strict. For example terminal and agree are not related.
`, entity.Left, entity.Right),
	}
}
