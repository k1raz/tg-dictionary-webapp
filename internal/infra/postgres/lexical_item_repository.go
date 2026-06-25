package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
)

type LexicalItemRepository struct {
	pool *pgxpool.Pool
}

type LexicalTranslationOutboxItem struct {
	ID               uuid.UUID
	LexicalItemID    uuid.UUID
	Text             string
	Attempts         int
	InvalidRequested bool
}

func NewLexicalItemRepository(pool *pgxpool.Pool) *LexicalItemRepository {
	return &LexicalItemRepository{pool: pool}
}

const upsertLexicalItemReturningSQL = `
	INSERT INTO lexical_items (
		id, text, translation, explanation, example, level, topic, source_id, created_at
	)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	ON CONFLICT (text) DO UPDATE SET
		translation = COALESCE(NULLIF(EXCLUDED.translation, ''), lexical_items.translation),
		explanation = COALESCE(NULLIF(EXCLUDED.explanation, ''), lexical_items.explanation),
		example = COALESCE(NULLIF(EXCLUDED.example, ''), lexical_items.example),
		level = COALESCE(NULLIF(EXCLUDED.level, ''), lexical_items.level),
		topic = COALESCE(NULLIF(EXCLUDED.topic, ''), lexical_items.topic),
		source_id = COALESCE(EXCLUDED.source_id, lexical_items.source_id)
	RETURNING id, text, translation, explanation, example, level, topic, source_id, created_at
`

func (r *LexicalItemRepository) Save(ctx context.Context, item lexical.LexicalItem) error {
	_, err := r.pool.Exec(ctx, `
		WITH upserted AS (`+upsertLexicalItemReturningSQL+`)
		SELECT 1 FROM upserted
	`, item.ID, item.Text, item.Translation, item.Explanation, item.Example, item.Level, item.Topic, item.SourceID, item.CreatedAt)
	if err != nil {
		return fmt.Errorf("save lexical item: %w", err)
	}
	return nil
}

func (r *LexicalItemRepository) SaveAndGet(ctx context.Context, item lexical.LexicalItem) (*lexical.LexicalItem, error) {
	row := r.pool.QueryRow(ctx, upsertLexicalItemReturningSQL, item.ID, item.Text, item.Translation, item.Explanation, item.Example, item.Level, item.Topic, item.SourceID, item.CreatedAt)
	saved, err := scanLexicalItem(row)
	if err != nil {
		return nil, fmt.Errorf("save and get lexical item: %w", err)
	}
	return saved, nil
}

func (r *LexicalItemRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `
		DELETE FROM lexical_items
		WHERE id = $1
	`, id)
	if err != nil {
		return fmt.Errorf("delete lexical item: %w", err)
	}
	return nil
}

func (r *LexicalItemRepository) GetByID(ctx context.Context, id uuid.UUID) (*lexical.LexicalItem, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, text, translation, explanation, example, level, topic, source_id, created_at
		FROM lexical_items
		WHERE id = $1
	`, id)
	item, err := scanLexicalItem(row)
	if err != nil {
		return nil, fmt.Errorf("get lexical item by id: %w", err)
	}
	return item, nil
}

func (r *LexicalItemRepository) GetByText(ctx context.Context, text string) (*lexical.LexicalItem, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, text, translation, explanation, example, level, topic, source_id, created_at
		FROM lexical_items
		WHERE lower(text) = lower($1)
	`, text)
	item, err := scanLexicalItem(row)
	if err != nil {
		return nil, fmt.Errorf("get lexical item by text: %w", err)
	}
	return item, nil
}

func (r *LexicalItemRepository) OldestAndNewest(ctx context.Context) (*lexical.LexicalItem, *lexical.LexicalItem, error) {
	rows, err := r.pool.Query(ctx, `
		(
			SELECT id, text, translation, explanation, example, level, topic, source_id, created_at
			FROM lexical_items
			ORDER BY created_at ASC
			LIMIT 1
		)
		UNION ALL
		(
			SELECT id, text, translation, explanation, example, level, topic, source_id, created_at
			FROM lexical_items
			ORDER BY created_at DESC
			LIMIT 1
		)
	`)
	if err != nil {
		return nil, nil, fmt.Errorf("get oldest and newest lexical items: %w", err)
	}
	defer rows.Close()

	items := make([]lexical.LexicalItem, 0, 2)
	for rows.Next() {
		item, err := scanLexicalItem(rows)
		if err != nil {
			return nil, nil, fmt.Errorf("scan oldest/newest lexical item: %w", err)
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("iterate oldest/newest lexical items: %w", err)
	}
	if len(items) == 0 {
		return nil, nil, pgx.ErrNoRows
	}
	oldest := items[0]
	newest := items[len(items)-1]
	return &oldest, &newest, nil
}

func (r *LexicalItemRepository) ListExerciseCandidates(ctx context.Context, limit int) ([]lexical.LexicalItem, error) {
	if limit <= 0 {
		limit = 20
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, text, translation, explanation, example, level, topic, source_id, created_at
		FROM lexical_items
		WHERE translation <> ''
		ORDER BY random()
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("list lexical exercise candidates: %w", err)
	}
	defer rows.Close()

	items := make([]lexical.LexicalItem, 0, limit)
	for rows.Next() {
		item, err := scanLexicalItem(rows)
		if err != nil {
			return nil, fmt.Errorf("scan lexical exercise candidate: %w", err)
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate lexical exercise candidates: %w", err)
	}
	return items, nil
}

func (r *LexicalItemRepository) ListUntranslatedShard(ctx context.Context, limit, shardIndex, shardCount int) ([]lexical.LexicalItem, error) {
	if limit <= 0 {
		limit = 50
	}
	if shardCount <= 0 {
		shardCount = 1
	}
	if shardIndex < 0 {
		shardIndex = 0
	}
	if shardIndex >= shardCount {
		shardIndex = shardIndex % shardCount
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, text, translation, explanation, example, level, topic, source_id, created_at
		FROM lexical_items
		WHERE translation = ''
			AND mod(abs(hashtext(text)::bigint), $3::bigint) = $2::bigint
		ORDER BY created_at ASC
		LIMIT $1
	`, limit, shardIndex, shardCount)
	if err != nil {
		return nil, fmt.Errorf("list untranslated lexical shard: %w", err)
	}
	defer rows.Close()

	items := make([]lexical.LexicalItem, 0, limit)
	for rows.Next() {
		item, err := scanLexicalItem(rows)
		if err != nil {
			return nil, fmt.Errorf("scan untranslated lexical shard item: %w", err)
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate untranslated lexical shard items: %w", err)
	}
	return items, nil
}

func (r *LexicalItemRepository) ListUntranslatedExerciseCandidates(ctx context.Context, limit int) ([]lexical.LexicalItem, error) {
	if limit <= 0 {
		limit = 20
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, text, translation, explanation, example, level, topic, source_id, created_at
		FROM lexical_items
		WHERE translation = ''
			AND btrim(text) <> ''
		ORDER BY random()
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("list untranslated lexical exercise candidates: %w", err)
	}
	defer rows.Close()

	items := make([]lexical.LexicalItem, 0, limit)
	for rows.Next() {
		item, err := scanLexicalItem(rows)
		if err != nil {
			return nil, fmt.Errorf("scan untranslated lexical exercise candidate: %w", err)
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate untranslated lexical exercise candidates: %w", err)
	}
	return items, nil
}

func (r *LexicalItemRepository) EnqueueTranslationOutbox(ctx context.Context, item lexical.LexicalItem, reason string) error {
	return r.enqueueTranslationOutbox(ctx, item, reason, false)
}

func (r *LexicalItemRepository) EnqueueInvalidTranslationOutbox(ctx context.Context, item lexical.LexicalItem, reason string) error {
	return r.enqueueTranslationOutbox(ctx, item, reason, true)
}

func (r *LexicalItemRepository) enqueueTranslationOutbox(ctx context.Context, item lexical.LexicalItem, reason string, invalidRequested bool) error {
	reason = truncateText(reason, 1000)
	_, err := r.pool.Exec(ctx, `
		INSERT INTO lexical_translation_outbox (
			id, lexical_item_id, text, status, attempts, error, invalid_requested, next_attempt_at, created_at, updated_at
		)
		VALUES ($1, $2, $3, 'pending', 0, $4, $5, now(), now(), now())
		ON CONFLICT (lexical_item_id) DO UPDATE SET
			text = EXCLUDED.text,
			status = 'pending',
			error = EXCLUDED.error,
			invalid_requested = lexical_translation_outbox.invalid_requested OR EXCLUDED.invalid_requested,
			next_attempt_at = LEAST(lexical_translation_outbox.next_attempt_at, now()),
			updated_at = now()
	`, uuid.New(), item.ID, item.Text, reason, invalidRequested)
	if err != nil {
		return fmt.Errorf("enqueue lexical translation outbox: %w", err)
	}
	return nil
}

func (r *LexicalItemRepository) ListDueTranslationOutbox(ctx context.Context, limit int) ([]LexicalTranslationOutboxItem, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, lexical_item_id, text, attempts, invalid_requested
		FROM lexical_translation_outbox
		WHERE status = 'pending'
			AND next_attempt_at <= now()
		ORDER BY next_attempt_at ASC, created_at ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("list due lexical translation outbox: %w", err)
	}
	defer rows.Close()

	items := make([]LexicalTranslationOutboxItem, 0, limit)
	for rows.Next() {
		var item LexicalTranslationOutboxItem
		if err := rows.Scan(&item.ID, &item.LexicalItemID, &item.Text, &item.Attempts, &item.InvalidRequested); err != nil {
			return nil, fmt.Errorf("scan lexical translation outbox item: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate lexical translation outbox items: %w", err)
	}
	return items, nil
}

func (r *LexicalItemRepository) MarkTranslationOutboxDone(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE lexical_translation_outbox
		SET status = 'done',
			updated_at = now()
		WHERE id = $1
	`, id)
	if err != nil {
		return fmt.Errorf("mark lexical translation outbox done: %w", err)
	}
	return nil
}

func (r *LexicalItemRepository) MarkTranslationOutboxFailed(ctx context.Context, id uuid.UUID, errText string, nextAttempt time.Time) error {
	if nextAttempt.IsZero() {
		nextAttempt = time.Now().UTC().Add(time.Hour)
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE lexical_translation_outbox
		SET attempts = attempts + 1,
			error = $2,
			next_attempt_at = $3,
			updated_at = now()
		WHERE id = $1
	`, id, truncateText(errText, 1000), nextAttempt)
	if err != nil {
		return fmt.Errorf("mark lexical translation outbox failed: %w", err)
	}
	return nil
}

func truncateText(value string, limit int) string {
	if limit <= 0 {
		return ""
	}
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

type lexicalItemScanner interface {
	Scan(dest ...any) error
}

func scanLexicalItem(row lexicalItemScanner) (*lexical.LexicalItem, error) {
	var item lexical.LexicalItem
	if err := row.Scan(
		&item.ID,
		&item.Text,
		&item.Translation,
		&item.Explanation,
		&item.Example,
		&item.Level,
		&item.Topic,
		&item.SourceID,
		&item.CreatedAt,
	); err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}
	return &item, nil
}
