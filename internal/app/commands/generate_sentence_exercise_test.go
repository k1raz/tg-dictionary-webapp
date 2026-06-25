package commands_test

import (
	"context"
	"testing"

	"github.com/k1raz/dictionary-tg/internal/app/commands"
	"github.com/k1raz/dictionary-tg/internal/domain/exercise"
	"github.com/k1raz/dictionary-tg/internal/domain/text_chunk"
	"github.com/k1raz/dictionary-tg/internal/infra/memory"
)

type fakeTranslator struct{}

func (fakeTranslator) TranslateText(ctx context.Context, text, sourceLang, targetLang string) (string, error) {
	return "Русский перевод.", nil
}

func TestGenerateSentenceExerciseUsesImportedTextChunkForTranslation(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	chunks := memory.NewTextChunkRepository(store)
	source := text_chunk.NewContentSource("result", text_chunk.ContentSourceTypeDialogue, "en")
	phrase := text_chunk.New(source.ID, "A creature who no longer knows if he is a man or woman.", "", "", "dialogue", "", 1)
	if err := chunks.Save(ctx, phrase); err != nil {
		t.Fatalf("save text chunk: %v", err)
	}

	uc := commands.NewGenerateSentenceExerciseUseCase(
		memory.NewExerciseRepository(store),
		memory.NewWordRepository(store),
	).WithTextChunks(chunks).WithTranslator(fakeTranslator{})

	output, err := uc.Execute(ctx, commands.GenerateSentenceExerciseInput{})
	if err != nil {
		t.Fatalf("generate sentence exercise: %v", err)
	}
	if len(output.Words) != 1 {
		t.Fatalf("expected one phrase, got %d", len(output.Words))
	}
	if output.Exercise.Type != exercise.TypeTranslation {
		t.Fatalf("expected translation exercise, got %q", output.Exercise.Type)
	}
	if output.Words[0].Word != phrase.Text {
		t.Fatalf("expected imported phrase %q, got %q", phrase.Text, output.Words[0].Word)
	}
	if output.Exercise.CorrectAnswer == "" {
		t.Fatal("expected translated correct answer")
	}
}
