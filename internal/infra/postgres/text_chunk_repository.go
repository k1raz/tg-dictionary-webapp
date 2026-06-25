package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/k1raz/dictionary-tg/internal/domain/text_chunk"
)

type TextChunkRepository struct {
	pool *pgxpool.Pool
}

func NewTextChunkRepository(pool *pgxpool.Pool) *TextChunkRepository {
	return &TextChunkRepository{pool: pool}
}

const upsertTextChunkSQL = `
	INSERT INTO text_chunks (
		id, source_id, text, speaker, scene, topic, level, "order", content_hash, created_at
	)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	ON CONFLICT (source_id, content_hash) DO UPDATE SET
		text = EXCLUDED.text,
		speaker = EXCLUDED.speaker,
		scene = EXCLUDED.scene,
		topic = COALESCE(NULLIF(EXCLUDED.topic, ''), text_chunks.topic),
		level = COALESCE(NULLIF(EXCLUDED.level, ''), text_chunks.level)
`

func (r *TextChunkRepository) Save(ctx context.Context, chunk text_chunk.TextChunk) error {
	_, err := r.pool.Exec(ctx, upsertTextChunkSQL, chunk.ID, chunk.SourceID, chunk.Text, chunk.Speaker, chunk.Scene, chunk.Topic, chunk.Level, chunk.Order, chunk.ContentHash, chunk.CreatedAt)
	if err != nil {
		return fmt.Errorf("save text chunk: %w", err)
	}
	return nil
}

func (r *TextChunkRepository) SaveMany(ctx context.Context, chunks []text_chunk.TextChunk) error {
	if len(chunks) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	for _, chunk := range chunks {
		batch.Queue(upsertTextChunkSQL, chunk.ID, chunk.SourceID, chunk.Text, chunk.Speaker, chunk.Scene, chunk.Topic, chunk.Level, chunk.Order, chunk.ContentHash, chunk.CreatedAt)
	}
	if err := r.pool.SendBatch(ctx, batch).Close(); err != nil {
		return fmt.Errorf("save text chunks batch: %w", err)
	}
	return nil
}

func (r *TextChunkRepository) GetByID(ctx context.Context, id uuid.UUID) (*text_chunk.TextChunk, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, source_id, text, speaker, scene, topic, level, "order", content_hash, created_at
		FROM text_chunks
		WHERE id = $1
	`, id)
	chunk, err := scanTextChunk(row)
	if err != nil {
		return nil, fmt.Errorf("get text chunk by id: %w", err)
	}
	return chunk, nil
}

func (r *TextChunkRepository) ListBySource(ctx context.Context, sourceID uuid.UUID) ([]text_chunk.TextChunk, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, source_id, text, speaker, scene, topic, level, "order", content_hash, created_at
		FROM text_chunks
		WHERE source_id = $1
		ORDER BY "order" ASC
	`, sourceID)
	if err != nil {
		return nil, fmt.Errorf("list text chunks by source: %w", err)
	}
	defer rows.Close()

	chunks := make([]text_chunk.TextChunk, 0, 64)
	for rows.Next() {
		chunk, err := scanTextChunk(rows)
		if err != nil {
			return nil, fmt.Errorf("scan text chunk: %w", err)
		}
		chunks = append(chunks, *chunk)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate text chunks: %w", err)
	}
	return chunks, nil
}

func (r *TextChunkRepository) ListExerciseCandidates(ctx context.Context, limit int) ([]text_chunk.TextChunk, error) {
	if limit <= 0 {
		limit = 20
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, source_id, text, speaker, scene, topic, level, "order", content_hash, created_at
		FROM text_chunks
		WHERE btrim(text) <> ''
		ORDER BY random()
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("list text chunk exercise candidates: %w", err)
	}
	defer rows.Close()

	chunks := make([]text_chunk.TextChunk, 0, limit)
	for rows.Next() {
		chunk, err := scanTextChunk(rows)
		if err != nil {
			return nil, fmt.Errorf("scan text chunk exercise candidate: %w", err)
		}
		chunks = append(chunks, *chunk)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate text chunk exercise candidates: %w", err)
	}
	return chunks, nil
}

type textChunkScanner interface {
	Scan(dest ...any) error
}

func scanTextChunk(row textChunkScanner) (*text_chunk.TextChunk, error) {
	var chunk text_chunk.TextChunk
	if err := row.Scan(
		&chunk.ID,
		&chunk.SourceID,
		&chunk.Text,
		&chunk.Speaker,
		&chunk.Scene,
		&chunk.Topic,
		&chunk.Level,
		&chunk.Order,
		&chunk.ContentHash,
		&chunk.CreatedAt,
	); err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}
	return &chunk, nil
}
