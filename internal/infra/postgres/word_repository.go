package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/k1raz/dictionary-tg/internal/domain/word_entry"
)

type WordRepository struct {
	pool *pgxpool.Pool
}

func NewWordRepository(pool *pgxpool.Pool) *WordRepository {
	return &WordRepository{pool: pool}
}

func (r *WordRepository) Save(ctx context.Context, word word_entry.WordEntry) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO word_entries (
			id, user_id, word, translation, explanation, example, user_note, level, topic, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (id) DO UPDATE SET
			word = EXCLUDED.word,
			translation = EXCLUDED.translation,
			explanation = EXCLUDED.explanation,
			example = EXCLUDED.example,
			user_note = EXCLUDED.user_note,
			level = EXCLUDED.level,
			topic = EXCLUDED.topic,
			updated_at = EXCLUDED.updated_at
	`, word.ID, word.UserID, word.Word, word.Translation, word.Explanation, word.Example, word.UserNote, word.Level, word.Topic, word.CreatedAt, word.UpdatedAt)
	if err != nil {
		return fmt.Errorf("save word entry: %w", err)
	}
	return nil
}

func (r *WordRepository) GetByID(ctx context.Context, id uuid.UUID) (*word_entry.WordEntry, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, user_id, word, translation, explanation, example, user_note, level, topic, created_at, updated_at
		FROM word_entries
		WHERE id = $1
	`, id)

	word, err := scanWord(row)
	if err != nil {
		return nil, fmt.Errorf("get word by id: %w", err)
	}
	return word, nil
}

func (r *WordRepository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `
		DELETE FROM word_entries
		WHERE user_id = $1 AND id = $2
	`, userID, id)
	if err != nil {
		return fmt.Errorf("delete word entry: %w", err)
	}
	return nil
}

func (r *WordRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]word_entry.WordEntry, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, word, translation, explanation, example, user_note, level, topic, created_at, updated_at
		FROM word_entries
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list words by user: %w", err)
	}
	defer rows.Close()

	words := make([]word_entry.WordEntry, 0, 64)
	for rows.Next() {
		word, err := scanWord(rows)
		if err != nil {
			return nil, fmt.Errorf("scan word: %w", err)
		}
		words = append(words, *word)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate words: %w", err)
	}
	return words, nil
}

func (r *WordRepository) OldestAndNewestByUser(ctx context.Context, userID uuid.UUID) (*word_entry.WordEntry, *word_entry.WordEntry, error) {
	rows, err := r.pool.Query(ctx, `
		(
			SELECT id, user_id, word, translation, explanation, example, user_note, level, topic, created_at, updated_at
			FROM word_entries
			WHERE user_id = $1
			ORDER BY created_at ASC
			LIMIT 1
		)
		UNION ALL
		(
			SELECT id, user_id, word, translation, explanation, example, user_note, level, topic, created_at, updated_at
			FROM word_entries
			WHERE user_id = $1
			ORDER BY created_at DESC
			LIMIT 1
		)
	`, userID)
	if err != nil {
		return nil, nil, fmt.Errorf("get oldest and newest words: %w", err)
	}
	defer rows.Close()

	words := make([]word_entry.WordEntry, 0, 2)
	for rows.Next() {
		word, err := scanWord(rows)
		if err != nil {
			return nil, nil, fmt.Errorf("scan oldest/newest word: %w", err)
		}
		words = append(words, *word)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("iterate oldest/newest words: %w", err)
	}
	if len(words) == 0 {
		return nil, nil, pgx.ErrNoRows
	}
	oldest := words[0]
	newest := words[len(words)-1]
	return &oldest, &newest, nil
}

func (r *WordRepository) ListExerciseCandidates(ctx context.Context, userID uuid.UUID, limit int) ([]word_entry.WordEntry, error) {
	if limit <= 0 {
		limit = 20
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, word, translation, explanation, example, user_note, level, topic, created_at, updated_at
		FROM word_entries
		WHERE user_id = $1
			AND translation <> ''
		ORDER BY random()
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("list word exercise candidates: %w", err)
	}
	defer rows.Close()

	words := make([]word_entry.WordEntry, 0, limit)
	for rows.Next() {
		word, err := scanWord(rows)
		if err != nil {
			return nil, fmt.Errorf("scan word exercise candidate: %w", err)
		}
		words = append(words, *word)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate word exercise candidates: %w", err)
	}
	return words, nil
}

type wordScanner interface {
	Scan(dest ...any) error
}

func scanWord(row wordScanner) (*word_entry.WordEntry, error) {
	var word word_entry.WordEntry
	if err := row.Scan(
		&word.ID,
		&word.UserID,
		&word.Word,
		&word.Translation,
		&word.Explanation,
		&word.Example,
		&word.UserNote,
		&word.Level,
		&word.Topic,
		&word.CreatedAt,
		&word.UpdatedAt,
	); err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}
	return &word, nil
}
