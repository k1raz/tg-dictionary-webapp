package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ExerciseAnswerRepository struct {
	pool *pgxpool.Pool
}

func NewExerciseAnswerRepository(pool *pgxpool.Pool) *ExerciseAnswerRepository {
	return &ExerciseAnswerRepository{pool: pool}
}

func (r *ExerciseAnswerRepository) Save(ctx context.Context, userID, exerciseID uuid.UUID, exerciseType string, isCorrect bool) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO exercise_answer_results (id, user_id, exercise_id, exercise_type, is_correct, created_at)
		VALUES ($1, $2, $3, $4, $5, now())
	`, uuid.New(), userID, exerciseID, exerciseType, isCorrect)
	if err != nil {
		return fmt.Errorf("save exercise answer result: %w", err)
	}
	return nil
}

func (r *ExerciseAnswerRepository) CountCorrectByUserAndType(ctx context.Context, userID uuid.UUID, exerciseType string) (int, error) {
	var count int
	if err := r.pool.QueryRow(ctx, `
		SELECT count(*)
		FROM exercise_answer_results
		WHERE user_id = $1 AND exercise_type = $2 AND is_correct = true
	`, userID, exerciseType).Scan(&count); err != nil {
		return 0, fmt.Errorf("count correct exercise answer results: %w", err)
	}
	return count, nil
}

func (r *ExerciseAnswerRepository) CountByUserAndCorrect(ctx context.Context, userID uuid.UUID, isCorrect bool) (int, error) {
	var count int
	if err := r.pool.QueryRow(ctx, `
		SELECT count(*)
		FROM exercise_answer_results
		WHERE user_id = $1 AND is_correct = $2
	`, userID, isCorrect).Scan(&count); err != nil {
		return 0, fmt.Errorf("count exercise answer results by correctness: %w", err)
	}
	return count, nil
}

type ExamResultRepository struct {
	pool *pgxpool.Pool
}

func NewExamResultRepository(pool *pgxpool.Pool) *ExamResultRepository {
	return &ExamResultRepository{pool: pool}
}

func (r *ExamResultRepository) SaveCompleted(ctx context.Context, userID uuid.UUID, title, mode string, questionsCount int) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO exam_results (id, user_id, title, mode, questions_count, created_at)
		VALUES ($1, $2, $3, $4, $5, now())
	`, uuid.New(), userID, title, mode, questionsCount)
	if err != nil {
		return fmt.Errorf("save completed exam result: %w", err)
	}
	return nil
}

func (r *ExamResultRepository) CountCompletedByUser(ctx context.Context, userID uuid.UUID) (int, error) {
	var count int
	if err := r.pool.QueryRow(ctx, `
		SELECT count(*)
		FROM exam_results
		WHERE user_id = $1
	`, userID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count completed exam results: %w", err)
	}
	return count, nil
}
