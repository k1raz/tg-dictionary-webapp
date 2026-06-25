package commands

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/app/services"
	"github.com/k1raz/dictionary-tg/internal/domain/exercise"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

type GenerateExerciseUseCase struct {
	exercises ports.ExerciseRepository
	words     ports.WordRepository
	llm       ports.LLMService
}

type GenerateExerciseInput struct {
	UserID     uuid.UUID
	EntityID   uuid.UUID
	EntityType string
	Topic      string
	Level      string
}

func NewGenerateExerciseUseCase(exercises ports.ExerciseRepository, words ports.WordRepository, llm ports.LLMService) *GenerateExerciseUseCase {
	return &GenerateExerciseUseCase{exercises: exercises, words: words, llm: llm}
}

func (uc *GenerateExerciseUseCase) Execute(ctx context.Context, input GenerateExerciseInput) (*exercise.Exercise, error) {
	if uc.llm != nil {
		generated, err := uc.llm.GenerateExercise(ctx, ports.ExerciseInput{
			UserID:     input.UserID,
			EntityID:   input.EntityID,
			EntityType: input.EntityType,
			Topic:      input.Topic,
			Level:      input.Level,
		})
		if err != nil {
			return nil, err
		}
		if err := uc.exercises.Save(ctx, *generated); err != nil {
			return nil, err
		}
		return generated, nil
	}

	if input.EntityType != services.EntityTypeWordEntry {
		return nil, fmt.Errorf("fallback exercise generation supports only %s", services.EntityTypeWordEntry)
	}

	word, err := uc.words.GetByID(ctx, input.EntityID)
	if err != nil {
		return nil, err
	}

	question := fmt.Sprintf("Translate into English: %s", word.Translation)
	if word.Translation == "" {
		question = fmt.Sprintf("Use this word in a sentence: %s", word.Word)
	}

	ex := exercise.New(
		exercise.TypeTranslation,
		question,
		word.Word,
		[]string{},
		word.Explanation,
		word.Topic,
		word.Level,
		&word.ID,
		services.EntityTypeWordEntry,
	)
	if err := uc.exercises.Save(ctx, ex); err != nil {
		return nil, err
	}
	return &ex, nil
}
