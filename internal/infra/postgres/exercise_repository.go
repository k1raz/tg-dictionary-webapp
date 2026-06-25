package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/k1raz/dictionary-tg/internal/domain/exercise"
)

type ExerciseRepository struct {
	pool *pgxpool.Pool
}

func NewExerciseRepository(pool *pgxpool.Pool) *ExerciseRepository {
	return &ExerciseRepository{pool: pool}
}

func (r *ExerciseRepository) Save(ctx context.Context, ex exercise.Exercise) error {
	options := ex.Options
	if options == nil {
		options = []string{}
	}

	_, err := r.pool.Exec(ctx, `
		INSERT INTO exercises (
			id, type, question, correct_answer, options, explanation, topic, level, source_entity_id, source_type, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (id) DO UPDATE SET
			type = EXCLUDED.type,
			question = EXCLUDED.question,
			correct_answer = EXCLUDED.correct_answer,
			options = EXCLUDED.options,
			explanation = EXCLUDED.explanation,
			topic = EXCLUDED.topic,
			level = EXCLUDED.level,
			source_entity_id = EXCLUDED.source_entity_id,
			source_type = EXCLUDED.source_type
	`, ex.ID, ex.Type, ex.Question, ex.CorrectAnswer, options, ex.Explanation, ex.Topic, ex.Level, ex.SourceEntityID, ex.SourceType, ex.CreatedAt)
	if err != nil {
		return fmt.Errorf("save exercise: %w", err)
	}
	return nil
}

func (r *ExerciseRepository) GetByID(ctx context.Context, id uuid.UUID) (*exercise.Exercise, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, type, question, correct_answer, options, explanation, topic, level, source_entity_id, source_type, created_at
		FROM exercises
		WHERE id = $1
	`, id)

	ex, err := scanExercise(row)
	if err != nil {
		return nil, fmt.Errorf("get exercise by id: %w", err)
	}
	return ex, nil
}

func (r *ExerciseRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]exercise.Exercise, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, type, question, correct_answer, options, explanation, topic, level, source_entity_id, source_type, created_at
		FROM exercises
		ORDER BY created_at DESC
		LIMIT 50
	`)
	if err != nil {
		return nil, fmt.Errorf("list exercises: %w", err)
	}
	defer rows.Close()

	exercises := make([]exercise.Exercise, 0, 50)
	for rows.Next() {
		ex, err := scanExercise(rows)
		if err != nil {
			return nil, fmt.Errorf("scan exercise: %w", err)
		}
		exercises = append(exercises, *ex)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate exercises: %w", err)
	}
	return exercises, nil
}

type exerciseScanner interface {
	Scan(dest ...any) error
}

func scanExercise(row exerciseScanner) (*exercise.Exercise, error) {
	var ex exercise.Exercise
	if err := row.Scan(
		&ex.ID,
		&ex.Type,
		&ex.Question,
		&ex.CorrectAnswer,
		&ex.Options,
		&ex.Explanation,
		&ex.Topic,
		&ex.Level,
		&ex.SourceEntityID,
		&ex.SourceType,
		&ex.CreatedAt,
	); err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}
	return &ex, nil
}
