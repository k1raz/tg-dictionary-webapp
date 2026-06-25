package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/k1raz/dictionary-tg/internal/domain/text_chunk"
)

type ContentSourceRepository struct {
	pool *pgxpool.Pool
}

func NewContentSourceRepository(pool *pgxpool.Pool) *ContentSourceRepository {
	return &ContentSourceRepository{pool: pool}
}

func (r *ContentSourceRepository) Save(ctx context.Context, source text_chunk.ContentSource) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO content_sources (id, name, type, language, created_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			type = EXCLUDED.type,
			language = EXCLUDED.language
	`, source.ID, source.Name, source.Type, source.Language, source.CreatedAt)
	if err != nil {
		return fmt.Errorf("save content source: %w", err)
	}
	return nil
}

func (r *ContentSourceRepository) GetByID(ctx context.Context, id uuid.UUID) (*text_chunk.ContentSource, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, name, type, language, created_at
		FROM content_sources
		WHERE id = $1
	`, id)
	source, err := scanContentSource(row)
	if err != nil {
		return nil, fmt.Errorf("get content source by id: %w", err)
	}
	return source, nil
}

type contentSourceScanner interface {
	Scan(dest ...any) error
}

func scanContentSource(row contentSourceScanner) (*text_chunk.ContentSource, error) {
	var source text_chunk.ContentSource
	if err := row.Scan(
		&source.ID,
		&source.Name,
		&source.Type,
		&source.Language,
		&source.CreatedAt,
	); err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}
	return &source, nil
}
