package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

type VectorIndex struct {
	pool       *pgxpool.Pool
	model      string
	dimensions int
}

const upsertVectorDocumentSQL = `
	INSERT INTO embeddings (id, entity_id, entity_type, user_id, text, embedding, model, dimensions, metadata)
	VALUES ($1, $2, $3, $4, $5, $6::vector, $7, $8, $9::jsonb)
	ON CONFLICT (entity_type, entity_id, model) DO UPDATE SET
		user_id = EXCLUDED.user_id,
		text = EXCLUDED.text,
		embedding = EXCLUDED.embedding,
		dimensions = EXCLUDED.dimensions,
		metadata = EXCLUDED.metadata,
		created_at = now()
`

func NewVectorIndex(pool *pgxpool.Pool, model string, dimensions int) *VectorIndex {
	if dimensions <= 0 {
		dimensions = DefaultEmbeddingDimensions
	}
	return &VectorIndex{pool: pool, model: model, dimensions: dimensions}
}

func (i *VectorIndex) Upsert(ctx context.Context, doc ports.VectorDocument) error {
	if doc.ID == uuid.Nil {
		doc.ID = uuid.New()
	}
	metadata, err := json.Marshal(doc.Metadata)
	if err != nil {
		return fmt.Errorf("marshal vector metadata: %w", err)
	}

	_, err = i.pool.Exec(ctx, upsertVectorDocumentSQL, doc.ID, doc.EntityID, doc.EntityType, doc.UserID, doc.Text, vectorLiteral(doc.Vector), i.model, i.dimensions, string(metadata))
	if err != nil {
		return fmt.Errorf("upsert vector document: %w", err)
	}
	return nil
}

func (i *VectorIndex) UpsertMany(ctx context.Context, docs []ports.VectorDocument) error {
	if len(docs) == 0 {
		return nil
	}

	batch := &pgx.Batch{}
	for _, doc := range docs {
		if doc.ID == uuid.Nil {
			doc.ID = uuid.New()
		}
		metadata, err := json.Marshal(doc.Metadata)
		if err != nil {
			return fmt.Errorf("marshal vector metadata: %w", err)
		}
		batch.Queue(upsertVectorDocumentSQL, doc.ID, doc.EntityID, doc.EntityType, doc.UserID, doc.Text, vectorLiteral(doc.Vector), i.model, i.dimensions, string(metadata))
	}
	if err := i.pool.SendBatch(ctx, batch).Close(); err != nil {
		return fmt.Errorf("upsert vector documents batch: %w", err)
	}
	return nil
}

func (i *VectorIndex) Search(ctx context.Context, queryVector []float32, filter ports.VectorFilter, limit int) ([]ports.VectorSearchResult, error) {
	if limit <= 0 {
		limit = 10
	}

	args := []any{vectorLiteral(queryVector), i.model}
	conditions := []string{"model = $2"}
	nextArg := 3

	if filter.UserID != nil {
		if filter.IncludeGlobal {
			conditions = append(conditions, fmt.Sprintf("(user_id = $%d OR user_id IS NULL)", nextArg))
		} else {
			conditions = append(conditions, fmt.Sprintf("user_id = $%d", nextArg))
		}
		args = append(args, *filter.UserID)
		nextArg++
	}
	if len(filter.EntityType) > 0 {
		conditions = append(conditions, fmt.Sprintf("entity_type = ANY($%d)", nextArg))
		args = append(args, filter.EntityType)
		nextArg++
	}
	if len(filter.Level) > 0 {
		conditions = append(conditions, fmt.Sprintf("metadata->>'level' = ANY($%d)", nextArg))
		args = append(args, filter.Level)
		nextArg++
	}
	if len(filter.Topic) > 0 {
		conditions = append(conditions, fmt.Sprintf("metadata->>'topic' = ANY($%d)", nextArg))
		args = append(args, filter.Topic)
		nextArg++
	}
	if filter.Language != "" {
		conditions = append(conditions, fmt.Sprintf("metadata->>'language' = $%d", nextArg))
		args = append(args, filter.Language)
		nextArg++
	}
	args = append(args, limit)

	query := fmt.Sprintf(`
		SELECT entity_id, entity_type, 1 - (embedding <=> $1::vector) AS score, text, metadata
		FROM embeddings
		WHERE %s
		ORDER BY embedding <=> $1::vector
		LIMIT $%d
	`, strings.Join(conditions, " AND "), nextArg)

	rows, err := i.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("search vector documents: %w", err)
	}
	defer rows.Close()

	results := make([]ports.VectorSearchResult, 0, limit)
	for rows.Next() {
		var result ports.VectorSearchResult
		var metadataBytes []byte
		if err := rows.Scan(&result.EntityID, &result.EntityType, &result.Score, &result.Text, &metadataBytes); err != nil {
			return nil, fmt.Errorf("scan vector search result: %w", err)
		}
		if len(metadataBytes) > 0 {
			if err := json.Unmarshal(metadataBytes, &result.Metadata); err != nil {
				return nil, fmt.Errorf("unmarshal vector metadata: %w", err)
			}
		}
		results = append(results, result)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate vector search results: %w", err)
	}
	return results, nil
}

func (i *VectorIndex) DeleteByEntity(ctx context.Context, entityType string, entityID uuid.UUID) error {
	_, err := i.pool.Exec(ctx, `
		DELETE FROM embeddings
		WHERE entity_type = $1 AND entity_id = $2 AND model = $3
	`, entityType, entityID, i.model)
	if err != nil {
		return fmt.Errorf("delete vector document: %w", err)
	}
	return nil
}

func vectorLiteral(vector []float32) string {
	if len(vector) == 0 {
		return "[]"
	}
	var builder strings.Builder
	builder.Grow(len(vector) * 12)
	builder.WriteByte('[')
	for _, value := range vector {
		if builder.Len() > 1 {
			builder.WriteByte(',')
		}
		builder.WriteString(strconv.FormatFloat(float64(value), 'f', -1, 32))
	}
	builder.WriteByte(']')
	return builder.String()
}
