package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const DefaultEmbeddingDimensions = 1024

func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return pool, nil
}

func Migrate(ctx context.Context, pool *pgxpool.Pool, dimensions int) error {
	if dimensions <= 0 {
		dimensions = DefaultEmbeddingDimensions
	}

	statements := []string{
		`CREATE EXTENSION IF NOT EXISTS vector`,
	}

	for _, statement := range statements {
		if _, err := pool.Exec(ctx, statement); err != nil {
			return fmt.Errorf("migrate postgres statement %q: %w", compact(statement), err)
		}
	}

	if err := ensureEmbeddingDimensions(ctx, pool, dimensions); err != nil {
		return err
	}

	statements = []string{
		`CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY,
			telegram_user_id BIGINT UNIQUE NOT NULL,
			username TEXT NOT NULL DEFAULT '',
			first_name TEXT NOT NULL DEFAULT '',
			last_name TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS word_entries (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			word TEXT NOT NULL,
			translation TEXT NOT NULL DEFAULT '',
			explanation TEXT NOT NULL DEFAULT '',
			example TEXT NOT NULL DEFAULT '',
			user_note TEXT NOT NULL DEFAULT '',
			level TEXT NOT NULL DEFAULT '',
			topic TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL,
			updated_at TIMESTAMPTZ NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS word_entries_user_idx ON word_entries(user_id)`,
		`CREATE INDEX IF NOT EXISTS word_entries_user_created_at_idx ON word_entries(user_id, created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS word_entries_updated_at_idx ON word_entries(updated_at ASC)`,
		`CREATE INDEX IF NOT EXISTS word_entries_user_enriched_created_at_idx ON word_entries(user_id, created_at DESC) WHERE translation <> ''`,
		`CREATE TABLE IF NOT EXISTS content_sources (
			id UUID PRIMARY KEY,
			name TEXT NOT NULL,
			type TEXT NOT NULL DEFAULT 'other',
			language TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS content_sources_name_idx ON content_sources(lower(name))`,
		`CREATE TABLE IF NOT EXISTS text_chunks (
			id UUID PRIMARY KEY,
			source_id UUID NOT NULL REFERENCES content_sources(id) ON DELETE CASCADE,
			text TEXT NOT NULL,
			speaker TEXT NOT NULL DEFAULT '',
			scene TEXT NOT NULL DEFAULT '',
			topic TEXT NOT NULL DEFAULT '',
			level TEXT NOT NULL DEFAULT '',
			"order" INT NOT NULL,
			content_hash TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS text_chunks_source_hash_idx ON text_chunks(source_id, content_hash)`,
		`CREATE INDEX IF NOT EXISTS text_chunks_source_order_idx ON text_chunks(source_id, "order")`,
		`CREATE TABLE IF NOT EXISTS lexical_items (
			id UUID PRIMARY KEY,
			text TEXT NOT NULL UNIQUE,
			translation TEXT NOT NULL DEFAULT '',
			explanation TEXT NOT NULL DEFAULT '',
			example TEXT NOT NULL DEFAULT '',
			level TEXT NOT NULL DEFAULT '',
			topic TEXT NOT NULL DEFAULT '',
			source_id UUID NULL,
			created_at TIMESTAMPTZ NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS lexical_items_text_idx ON lexical_items(lower(text))`,
		`CREATE INDEX IF NOT EXISTS lexical_items_created_at_idx ON lexical_items(created_at ASC)`,
		`CREATE INDEX IF NOT EXISTS lexical_items_enriched_created_at_idx ON lexical_items(created_at DESC) WHERE translation <> ''`,
		`CREATE INDEX IF NOT EXISTS lexical_items_needs_enrichment_idx ON lexical_items(created_at DESC) WHERE translation = '' OR explanation = '' OR example = '' OR level = '' OR topic = ''`,
		`CREATE TABLE IF NOT EXISTS lexical_translation_outbox (
			id UUID PRIMARY KEY,
			lexical_item_id UUID NOT NULL REFERENCES lexical_items(id) ON DELETE CASCADE,
			text TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'pending',
			attempts INT NOT NULL DEFAULT 0,
			error TEXT NOT NULL DEFAULT '',
			invalid_requested BOOLEAN NOT NULL DEFAULT false,
			next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`ALTER TABLE lexical_translation_outbox ADD COLUMN IF NOT EXISTS invalid_requested BOOLEAN NOT NULL DEFAULT false`,
		`CREATE UNIQUE INDEX IF NOT EXISTS lexical_translation_outbox_item_idx ON lexical_translation_outbox(lexical_item_id)`,
		`CREATE INDEX IF NOT EXISTS lexical_translation_outbox_due_idx ON lexical_translation_outbox(status, next_attempt_at)`,
		`CREATE TABLE IF NOT EXISTS exercises (
			id UUID PRIMARY KEY,
			type TEXT NOT NULL,
			question TEXT NOT NULL,
			correct_answer TEXT NOT NULL,
			options TEXT[] NOT NULL DEFAULT '{}',
			explanation TEXT NOT NULL DEFAULT '',
			topic TEXT NOT NULL DEFAULT '',
			level TEXT NOT NULL DEFAULT '',
			source_entity_id UUID NULL,
			source_type TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS exercises_source_idx ON exercises(source_type, source_entity_id)`,
		`CREATE INDEX IF NOT EXISTS exercises_created_at_idx ON exercises(created_at DESC)`,
		`CREATE TABLE IF NOT EXISTS exercise_answer_results (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			exercise_id UUID NULL,
			exercise_type TEXT NOT NULL DEFAULT '',
			is_correct BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE INDEX IF NOT EXISTS exercise_answer_results_user_type_idx ON exercise_answer_results(user_id, exercise_type, is_correct)`,
		`CREATE TABLE IF NOT EXISTS exam_results (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			title TEXT NOT NULL DEFAULT '',
			mode TEXT NOT NULL DEFAULT '',
			questions_count INT NOT NULL DEFAULT 0,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE INDEX IF NOT EXISTS exam_results_user_created_at_idx ON exam_results(user_id, created_at DESC)`,
		`CREATE TABLE IF NOT EXISTS review_items (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			entity_id UUID NOT NULL,
			entity_type TEXT NOT NULL,
			due_at TIMESTAMPTZ NOT NULL,
			ease_factor DOUBLE PRECISION NOT NULL,
			interval INT NOT NULL,
			repetitions INT NOT NULL,
			last_reviewed_at TIMESTAMPTZ NULL,
			reminder_sent_at TIMESTAMPTZ NULL
		)`,
		`ALTER TABLE review_items ADD COLUMN IF NOT EXISTS reminder_sent_at TIMESTAMPTZ NULL`,
		`CREATE UNIQUE INDEX IF NOT EXISTS review_items_entity_idx ON review_items(user_id, entity_type, entity_id)`,
		`CREATE INDEX IF NOT EXISTS review_items_due_idx ON review_items(user_id, due_at)`,
		`CREATE INDEX IF NOT EXISTS review_items_due_reminder_idx ON review_items(user_id, due_at) WHERE reminder_sent_at IS NULL`,
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS embeddings (
			id UUID PRIMARY KEY,
			entity_id UUID NOT NULL,
			entity_type TEXT NOT NULL,
			user_id UUID NULL,
			text TEXT NOT NULL,
			embedding VECTOR(%d) NOT NULL,
			model TEXT NOT NULL,
			dimensions INT NOT NULL,
			metadata JSONB NOT NULL DEFAULT '{}',
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`, dimensions),
		`CREATE UNIQUE INDEX IF NOT EXISTS embeddings_entity_idx ON embeddings(entity_type, entity_id, model)`,
		`CREATE INDEX IF NOT EXISTS embeddings_entity_type_idx ON embeddings(entity_type)`,
		`CREATE INDEX IF NOT EXISTS embeddings_user_idx ON embeddings(user_id)`,
		`CREATE INDEX IF NOT EXISTS embeddings_model_entity_type_user_idx ON embeddings(model, entity_type, user_id)`,
		`CREATE INDEX IF NOT EXISTS embeddings_metadata_level_idx ON embeddings((metadata->>'level'))`,
		`CREATE INDEX IF NOT EXISTS embeddings_metadata_topic_idx ON embeddings((metadata->>'topic'))`,
		`CREATE INDEX IF NOT EXISTS embeddings_metadata_language_idx ON embeddings((metadata->>'language'))`,
		`CREATE INDEX IF NOT EXISTS embeddings_vector_idx ON embeddings USING hnsw (embedding vector_cosine_ops)`,
		`CREATE TABLE IF NOT EXISTS embedding_jobs (
			id UUID PRIMARY KEY,
			entity_id UUID NOT NULL,
			entity_type TEXT NOT NULL,
			status TEXT NOT NULL,
			attempts INT NOT NULL DEFAULT 0,
			error TEXT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE INDEX IF NOT EXISTS embedding_jobs_status_idx ON embedding_jobs(status, updated_at)`,
	}

	for _, statement := range statements {
		if _, err := pool.Exec(ctx, statement); err != nil {
			return fmt.Errorf("migrate postgres statement %q: %w", compact(statement), err)
		}
	}
	return nil
}

func ensureEmbeddingDimensions(ctx context.Context, pool *pgxpool.Pool, dimensions int) error {
	var typmod sql.NullInt64
	if err := pool.QueryRow(ctx, `
		SELECT a.atttypmod
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = current_schema()
			AND c.relname = 'embeddings'
			AND a.attname = 'embedding'
			AND NOT a.attisdropped
		LIMIT 1
	`).Scan(&typmod); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("check embeddings dimensions: %w", err)
	}

	if !typmod.Valid || typmod.Int64 <= 0 {
		return nil
	}

	current := int(typmod.Int64)
	if current != dimensions {
		return fmt.Errorf(
			"existing embeddings table uses vector(%d), but configured EMBEDDING_DIMENSIONS=%d; embeddings are a rebuildable index, so run: DROP TABLE embeddings; then restart the bot",
			current,
			dimensions,
		)
	}
	return nil
}

func compact(statement string) string {
	return strings.Join(strings.Fields(statement), " ")
}
